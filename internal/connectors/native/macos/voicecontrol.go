package macos

import (
	"bytes"
	"context"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/lumaworkshop/luma-vox/internal/core"
	"github.com/lumaworkshop/luma-vox/internal/runner"
)

// commandRunner is what the connector needs from the runner.
type commandRunner interface {
	Run(ctx context.Context, name string, args ...string) (runner.Result, error)
}

// setModeScript sends Voice Control a "set recognizer mode" message and waits
// for its mode-changed reply, printing "changed" or "no-reply". It takes the
// mode (such as NoDictation, which is Command Mode) and the seconds to wait.
// Distributed notifications need no permission (ADR-0034).
const setModeScript = `ObjC.import('Foundation');
function run(argv) {
  var got = false;
  var c = $.NSDistributedNotificationCenter.defaultCenter;
  var obs = c.addObserverForNameObjectQueueUsingBlock(
    'com.apple.VoiceControl.RecognizerModeChanged', $(), $(), function () { got = true; });
  c.postNotificationNameObjectUserInfoDeliverImmediately(
    'com.apple.VoiceControl.SetRecognizerMode.' + argv[0], $(), $(), true);
  var end = Date.now() + parseFloat(argv[1]) * 1000;
  while (!got && Date.now() < end) {
    $.NSRunLoop.currentRunLoop.runModeBeforeDate(
      $.NSDefaultRunLoopMode, $.NSDate.dateWithTimeIntervalSinceNow(0.05));
  }
  c.removeObserver(obs);
  return got ? 'changed' : 'no-reply';
}`

// VoiceControl drives Apple Voice Control.
type VoiceControl struct {
	run commandRunner

	// settle is how long a reload takes to settle, or zero for
	// reloadSettle.
	settle time.Duration
}

// New returns a Voice Control connector that runs commands with r. The script
// bounds its own wait, so r's deadline should allow for the longest wait a
// switch may be given.
func New(r commandRunner) *VoiceControl {
	return &VoiceControl{run: r}
}

// Name is Voice Control's name for people.
func (v *VoiceControl) Name() string { return "Voice Control" }

// mode is one of Voice Control's recognizer modes, with the name of the
// message that sets it.
type mode struct {
	core.RecognizerMode
	message string
}

// modes are Voice Control's recognizer modes
// (docs/design/voice-control-options.md).
var modes = []mode{
	{core.RecognizerMode{Name: "command", Title: "Command Mode", Description: "Only commands are acted on; nothing is typed"}, "NoDictation"},
	{core.RecognizerMode{Name: "dictation", Title: "Dictation Mode", Description: "What you say is typed, and commands still work"}, "NormalDictation"},
	{core.RecognizerMode{Name: "spelling", Title: "Spelling Mode", Description: "Types letter by letter, from letters or the phonetic alphabet"}, "SpellingDictation"},
	{core.RecognizerMode{Name: "number", Title: "Number Mode", Description: "Types digits rather than words"}, "NumberDictation"},
	{core.RecognizerMode{Name: "swift", Title: "Swift Mode", Description: "Types spoken code as Swift"}, "SwiftCodeDictation"},
}

// Modes are Voice Control's recognizer modes.
func (v *VoiceControl) Modes() []core.RecognizerMode {
	out := make([]core.RecognizerMode, len(modes))
	for i, m := range modes {
		out[i] = m.RecognizerMode
	}
	return out
}

// CommandMode puts Voice Control in Command Mode and reports whether it
// answered within wait. It doesn't answer when it is off.
func (v *VoiceControl) CommandMode(ctx context.Context, wait time.Duration) (bool, error) {
	return v.SetMode(ctx, "command", wait)
}

// waitModeChangedScript waits for Voice Control to announce a mode change,
// printing "changed" or "no-reply". It takes the seconds to wait.
const waitModeChangedScript = `ObjC.import('Foundation');
function run(argv) {
  var got = false;
  var c = $.NSDistributedNotificationCenter.defaultCenter;
  var obs = c.addObserverForNameObjectQueueUsingBlock(
    'com.apple.VoiceControl.RecognizerModeChanged', $(), $(), function () { got = true; });
  var end = Date.now() + parseFloat(argv[0]) * 1000;
  while (!got && Date.now() < end) {
    $.NSRunLoop.currentRunLoop.runModeBeforeDate(
      $.NSDefaultRunLoopMode, $.NSDate.dateWithTimeIntervalSinceNow(0.05));
  }
  c.removeObserver(obs);
  return got ? 'changed' : 'no-reply';
}`

// ListenForStart starts listening for Voice Control's announcement that it
// has started, which it makes as a mode change. Call it before turning Voice
// Control on; the function it returns waits for the announcement, up to wait
// from now, and reports whether it came. Until then, Voice Control drops a
// request for Command Mode, and its announcement would pass for the reply.
func (v *VoiceControl) ListenForStart(ctx context.Context, wait time.Duration) func() bool {
	secs := strconv.FormatFloat(wait.Seconds(), 'f', -1, 64)
	got := make(chan bool, 1)
	go func() {
		res, err := v.run.Run(ctx, "osascript", "-l", "JavaScript", "-e", waitModeChangedScript, secs)
		got <- err == nil && strings.TrimSpace(string(res.Stdout)) == "changed"
	}()
	return func() bool { return <-got }
}

// SetMode puts Voice Control in the mode named name and reports whether it
// answered within wait.
func (v *VoiceControl) SetMode(ctx context.Context, name string, wait time.Duration) (bool, error) {
	i := slices.IndexFunc(modes, func(m mode) bool { return m.Name == name })
	if i < 0 {
		return false, fmt.Errorf("no Voice Control mode named %q", name)
	}
	m := modes[i]
	secs := strconv.FormatFloat(wait.Seconds(), 'f', -1, 64)
	res, err := v.run.Run(ctx, "osascript", "-l", "JavaScript", "-e", setModeScript, m.message, secs)
	if err != nil {
		return false, fmt.Errorf("sending Voice Control the %s message: %w", m.Title, err)
	}
	switch out := strings.TrimSpace(string(res.Stdout)); out {
	case "changed":
		return true, nil
	case "no-reply":
		return false, nil
	default:
		return false, fmt.Errorf("sending Voice Control the %s message: osascript exited %d: %s",
			m.Title, res.ExitCode, strings.TrimSpace(string(res.Stderr)+" "+out))
	}
}

// Voice Control's preferences that say whether it is on and whether it is
// asleep: 1 or 0 (docs/design/state-sources.md).
const (
	enabledDomain = "com.apple.Accessibility"
	enabledKey    = "CommandAndControlEnabled"
	sleepDomain   = "com.apple.speech.recognition.AppleSpeechRecognition.prefs"
	sleepKey      = "CACPersistentSleepState"
)

// Status reads whether Voice Control is on, asleep or off from its
// preferences, or StatusUnknown where they don't say.
func (v *VoiceControl) Status(ctx context.Context) (core.Status, error) {
	enabled, err := v.flag(ctx, enabledDomain, enabledKey)
	if err != nil {
		return core.StatusUnknown, err
	}
	switch enabled {
	case "0":
		return core.StatusOff, nil
	case "1":
	default:
		return core.StatusUnknown, nil
	}
	asleep, err := v.flag(ctx, sleepDomain, sleepKey)
	if err != nil {
		return core.StatusUnknown, err
	}
	switch asleep {
	case "0":
		return core.StatusOn, nil
	case "1":
		return core.StatusAsleep, nil
	}
	return core.StatusUnknown, nil
}

// flag reads a preference, or "" if it isn't set.
func (v *VoiceControl) flag(ctx context.Context, domain, key string) (string, error) {
	res, err := v.run.Run(ctx, "defaults", "read", domain, key)
	if err != nil {
		return "", fmt.Errorf("reading Voice Control's settings: %w", err)
	}
	if res.ExitCode != 0 {
		return "", nil // not set
	}
	return strings.TrimSpace(string(res.Stdout)), nil
}

// CustomCommand is one of Voice Control's custom commands, as Vox checks it.
type CustomCommand struct {
	Key     string   `json:"key"`     // its key in the preference domain
	Phrases []string `json:"phrases"` // its phrases in US English
	Type    string   `json:"type"`    // what it does, such as URL
	Links   []string `json:"links"`   // the links it opens, for a URL command
	Scope   string   `json:"scope"`   // where it applies, such as SystemWideScope
	Enabled bool     `json:"enabled"`
}

// CommandsDomain is the preference domain holding Voice Control's custom
// commands (docs/design/voice-control-options.md, option 9).
const CommandsDomain = "com.apple.speech.recognition.AppleSpeechRecognition.CustomCommands"

// SystemWideScope is the scope of a custom command that works in any app.
const SystemWideScope = "com.apple.speech.SystemWideScope"

// commandsChanged is the message System Settings sends when the commands
// change, which makes Voice Control reload them.
const commandsChanged = "DictationIMNotificationClientCommandSettingsChanged"

// customCommandsScript prints Voice Control's custom commands as JSON. They
// are an ordinary preference domain, readable without any permission
// (docs/design/voice-control-options.md, option 9).
const customCommandsScript = `ObjC.import('Foundation');
function run() {
  var d = $.NSUserDefaults.alloc.initWithSuiteName('com.apple.speech.recognition.AppleSpeechRecognition.CustomCommands');
  var all = ObjC.deepUnwrap(d.dictionaryRepresentation) || {};
  var out = [];
  for (var k in all) {
    var v = all[k];
    if (k.indexOf('Custom.') !== 0 || !v || typeof v !== 'object') continue;
    out.push({key: k, phrases: (v.CustomCommands || {}).en_US || [], type: v.CustomType || '',
      links: v.CustomURLStringList || [], scope: v.CustomScope || '', enabled: !!v.Enabled});
  }
  return JSON.stringify(out);
}`

// CustomCommands reads Voice Control's custom commands.
func (v *VoiceControl) CustomCommands(ctx context.Context) ([]CustomCommand, error) {
	res, err := v.run.Run(ctx, "osascript", "-l", "JavaScript", "-e", customCommandsScript)
	if err != nil {
		return nil, fmt.Errorf("reading Voice Control's custom commands: %w", err)
	}
	if res.ExitCode != 0 {
		return nil, fmt.Errorf("reading Voice Control's custom commands: osascript exited %d: %s",
			res.ExitCode, strings.TrimSpace(string(res.Stderr)))
	}
	var cmds []CustomCommand
	if err := json.Unmarshal(res.Stdout, &cmds); err != nil {
		return nil, fmt.Errorf("reading Voice Control's custom commands: %w", err)
	}
	return cmds, nil
}

// ExportCommands saves Voice Control's custom commands, as a property list,
// to path.
func (v *VoiceControl) ExportCommands(ctx context.Context, path string) error {
	return v.defaults(ctx, "export", CommandsDomain, path)
}

// WriteCommand writes the custom command key: phrase, in any app, opening
// link. It replaces whatever key held.
func (v *VoiceControl) WriteCommand(ctx context.Context, key, phrase, link string, now time.Time) error {
	esc := func(s string) string {
		var b strings.Builder
		_ = xml.EscapeText(&b, []byte(s))
		return b.String()
	}
	value := "<dict>" +
		"<key>CustomCommands</key><dict><key>en_US</key><array><string>" + esc(phrase) + "</string></array></dict>" +
		"<key>CustomFileNameList</key><array><string></string></array>" +
		"<key>CustomModifyDate</key><date>" + now.UTC().Format("2006-01-02T15:04:05Z") + "</date>" +
		"<key>CustomScope</key><string>" + SystemWideScope + "</string>" +
		"<key>CustomType</key><string>URL</string>" +
		"<key>CustomURLStringList</key><array><string>" + esc(link) + "</string></array>" +
		"<key>Enabled</key><true/>" +
		"</dict>"
	return v.defaults(ctx, "write", CommandsDomain, key, value)
}

// DeleteCommand removes the custom command key.
func (v *VoiceControl) DeleteCommand(ctx context.Context, key string) error {
	return v.defaults(ctx, "delete", CommandsDomain, key)
}

// reloadSettle is, by default, how long Voice Control takes to reload its commands, during
// which it announces a mode change of its own that a request's reply could be
// mistaken for.
var reloadSettle = time.Second

// CommandsChanged tells Voice Control its custom commands changed, so it
// reloads them, as System Settings does. If Voice Control is on, it then puts
// it in Command Mode, once the reload has settled, so a reload never leaves it
// dictating.
func (v *VoiceControl) CommandsChanged(ctx context.Context) error {
	if err := v.reload(ctx); err != nil {
		return err
	}
	if now, err := v.enabled(ctx); err == nil && now != nil && *now {
		settle := v.settle
		if settle == 0 {
			settle = reloadSettle
		}
		time.Sleep(settle)
		_, _ = v.CommandMode(ctx, 1500*time.Millisecond)
	}
	return nil
}

// reload sends the message that makes Voice Control reload its commands.
func (v *VoiceControl) reload(ctx context.Context) error {
	script := `ObjC.import('Foundation');
$.NSDistributedNotificationCenter.defaultCenter.postNotificationNameObjectUserInfoDeliverImmediately('` + commandsChanged + `', $(), $(), true);`
	res, err := v.run.Run(ctx, "osascript", "-l", "JavaScript", "-e", script)
	if err == nil && res.ExitCode != 0 {
		err = fmt.Errorf("osascript exited %d: %s", res.ExitCode, strings.TrimSpace(string(res.Stderr)))
	}
	if err != nil {
		return fmt.Errorf("telling Voice Control its commands changed: %w", err)
	}
	return nil
}

// NewCommandKey is a key for a new custom command, made as System Settings
// makes them: Custom. and the time in seconds since 2001, here plus n
// microseconds so keys made together differ.
func NewCommandKey(now time.Time, n int) string {
	const since2001 = 978307200
	secs := float64(now.UnixMicro()+int64(n))/1e6 - since2001
	return fmt.Sprintf("Custom.%.6f", secs)
}

func (v *VoiceControl) defaults(ctx context.Context, args ...string) error {
	res, err := v.run.Run(ctx, "defaults", args...)
	if err == nil && res.ExitCode != 0 {
		err = fmt.Errorf("defaults %s exited %d: %s", args[0], res.ExitCode, strings.TrimSpace(string(res.Stderr)))
	}
	if err != nil {
		return fmt.Errorf("changing Voice Control's custom commands: %w", err)
	}
	return nil
}

// ImportCommands replaces Voice Control's commands with those saved at path,
// as ExportCommands saves them, exactly: defaults import only merges, so
// entries made since the save are deleted after it. Importing first means a
// failure part way never leaves fewer commands than there were.
func (v *VoiceControl) ImportCommands(ctx context.Context, path string) error {
	saved, err := v.plistKeys(ctx, "plutil", "-convert", "xml1", "-o", "-", path)
	if err != nil {
		return fmt.Errorf("reading the saved commands: %w", err)
	}
	now, err := v.plistKeys(ctx, "defaults", "export", CommandsDomain, "-")
	if err != nil {
		return fmt.Errorf("reading Voice Control's commands: %w", err)
	}
	if err := v.defaults(ctx, "import", CommandsDomain, path); err != nil {
		return err
	}
	for _, key := range now {
		if !slices.Contains(saved, key) {
			if err := v.defaults(ctx, "delete", CommandsDomain, key); err != nil {
				return err
			}
		}
	}
	return nil
}

// plistKeys runs a command that prints an XML property list holding a
// dictionary, and returns the dictionary's keys.
func (v *VoiceControl) plistKeys(ctx context.Context, name string, args ...string) ([]string, error) {
	res, err := v.run.Run(ctx, name, args...)
	if err == nil && res.ExitCode != 0 {
		err = fmt.Errorf("%s exited %d: %s", name, res.ExitCode, strings.TrimSpace(string(res.Stderr)))
	}
	if err != nil {
		return nil, err
	}
	return topLevelKeys(res.Stdout)
}

// topLevelKeys returns the keys of the dictionary at the top of an XML
// property list, not those of dictionaries inside it.
func topLevelKeys(data []byte) ([]string, error) {
	dec := xml.NewDecoder(bytes.NewReader(data))
	var keys []string
	depth := 0 // of dict elements
	inKey := false
	for {
		tok, err := dec.Token()
		if errors.Is(err, io.EOF) {
			if depth != 0 {
				return nil, errors.New("the property list ends part way")
			}
			return keys, nil
		}
		if err != nil {
			return nil, fmt.Errorf("reading the property list: %w", err)
		}
		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "dict":
				depth++
			case "key":
				inKey = depth == 1
				if inKey {
					keys = append(keys, "")
				}
			}
		case xml.EndElement:
			switch t.Name.Local {
			case "dict":
				depth--
			case "key":
				inKey = false
			}
		case xml.CharData:
			if inKey {
				keys[len(keys)-1] += string(t)
			}
		}
	}
}
