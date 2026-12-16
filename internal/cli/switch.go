package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/lumaworkshop/luma-vox/internal/backup"
	"github.com/lumaworkshop/luma-vox/internal/connectors/dictation/superwhisper"
	"github.com/lumaworkshop/luma-vox/internal/connectors/native/macos"
	"github.com/lumaworkshop/luma-vox/internal/core"
	"github.com/lumaworkshop/luma-vox/internal/helper"
	"github.com/lumaworkshop/luma-vox/internal/logging"
	"github.com/lumaworkshop/luma-vox/internal/paste"
	"github.com/lumaworkshop/luma-vox/internal/platform"
	"github.com/lumaworkshop/luma-vox/internal/runner"
	"github.com/lumaworkshop/luma-vox/internal/settings"
	"github.com/lumaworkshop/luma-vox/internal/state"
	"github.com/lumaworkshop/luma-vox/internal/trim"
)

// How long a switch waits to see its result, as a flag and a variable
// (ADR-0022). Both are also read from the settings file (ADR-0030).
const (
	switchTimeoutFlag = "switch-timeout"
	switchTimeoutVar  = "VOX_SWITCH_TIMEOUT"
)

// deps is what commands need from the world, so tests can supply fakes.
type deps struct {
	dictation   core.DictationTool
	recognizer  core.CommandRecognizer
	stateDir    func() (string, error)
	await       core.Await
	getenv      func(string) string
	installer   func() (installer, error)
	home        string      // shortened to ~ in what Vox prints
	interactive func() bool // whether a person started vox at a terminal
	stdin       io.Reader
	stdout      io.Writer

	// helper runs vox-helper, or is nil where there is none (ADR-0028).
	helper helperClient

	// openLink opens a vox:// link for the Vox app, for permission
	// handoffs (ADR-0049); nil where there is no Vox app.
	openLink func(ctx context.Context, link string) error

	// enabler turns the command recognizer on and off, and
	// dictationProcess starts and quits the dictation tool's app; nil where
	// Vox can't.
	enabler          enabler
	dictationProcess dictationProcess

	// suspender suspends and resumes the command recognizer's own
	// commands, or is nil where Vox can't (ADR-0044).
	suspender suspender

	// shortcuts runs Vox's Apple Shortcuts, for the shortcuts routine, and
	// says which are installed; nil where there are none (ADR-0043).
	shortcuts shortcutsTool

	// pasteTool is the dictation tool's support for Vox pasting, or nil.
	pasteTool paste.Tool

	// configDir is the settings directory, holding the settings file
	// (ADR-0030), or nil for none.
	configDir func() (string, error)

	// commandState and dictationApp read state for vox status, or are nil
	// where they can't; appPath is where the Vox app is installed.
	commandState commandState
	dictationApp dictationApp
	appPath      func() string

	// phrases reads the command recognizer's custom commands, and probeLink
	// asks the Vox app to run vox://doctor and returns what it logged; both
	// for vox doctor, nil where they can't.
	phrases phraseReader

	// color reports whether output may be coloured: standard output is a
	// terminal, NO_COLOR isn't set and TERM isn't dumb (ADR-0013).
	color     func() bool
	probeLink func(context.Context) (linkAnswer, error)

	// colorErr is color for standard error, where setup reports.
	colorErr func() bool

	// restorer puts backed-up settings back, and backupInfo says what a
	// backup records about this machine; nil where Vox can't restore.
	restorer   restorer
	backupInfo func(context.Context) backup.Info

	// voxPath is where this vox is installed, for vox uninstall's hint.
	voxPath func() (string, error)

	// record is this run's log line, filled in as the run goes (ADR-0025).
	record *logging.Run
}

// shortcutsTool is what commands need from the Shortcuts app.
type shortcutsTool interface {
	Installed(ctx context.Context, names ...string) (map[string]bool, error)
	Run(ctx context.Context, name string) error
}

// helperClient is what commands need from vox-helper.
type helperClient interface {
	SaveClipboard(ctx context.Context, file string) (int, error)
	SetText(ctx context.Context, file string) (int, error)
	RestoreClipboard(ctx context.Context, file string, count int) (bool, error)
	Paste(ctx context.Context) error
	Accessibility(ctx context.Context, prompt bool) (bool, error)
	SettingsWindowVoiceControl(ctx context.Context, on bool, o helper.WindowOptions) (string, error)
}

// colorAllowed reports whether colour may be used on f (ADR-0013).
func colorAllowed(f *os.File) bool {
	if _, set := os.LookupEnv("NO_COLOR"); set || os.Getenv("TERM") == "dumb" {
		return false
	}
	info, err := f.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

// stdinIsTerminal reports whether vox was started from a terminal.
func stdinIsTerminal() bool {
	info, err := os.Stdin.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

// helperTimeout is how long vox-helper may run: long enough for the
// system-settings-window routine to start System Settings and wait out each
// of its steps.
const helperTimeout = 30 * time.Second

// macRunner runs macOS's own tools. Voice Control's Command Mode script
// bounds its own wait, so the deadline only needs to pass the longest wait
// anyone would set.
var macRunner = runner.Runner{Timeout: time.Minute}

// shortcutsRunner runs the shortcuts tool, whose run can hang; 15 seconds is
// far longer than a Shortcut that switches Voice Control takes.
var shortcutsRunner = runner.Runner{Timeout: 15 * time.Second}

func realDeps() deps {
	home, _ := os.UserHomeDir()
	var h helperClient
	if dirs, err := state.DefaultDirs(); err == nil && platform.Current() == platform.MacOS {
		h = helper.Helper{Run: runner.Runner{Timeout: helperTimeout}, Path: filepath.Join(dirs.Data, "bin", "vox-helper")}
	}
	sw := superwhisper.New(runner.Runner{})
	vc := macos.New(macRunner)
	d := deps{
		dictation:        sw,
		pasteTool:        sw,
		dictationApp:     sw,
		recognizer:       vc,
		commandState:     vc,
		enabler:          vc,
		dictationProcess: sw,
		shortcuts:        macos.NewShortcuts(shortcutsRunner),
		suspender:        vc,
		appPath:          func() string { return filepath.Join(home, "Applications", "Vox.app") },
		phrases:          vc,
		color:            func() bool { return colorAllowed(os.Stdout) },
		colorErr:         func() bool { return colorAllowed(os.Stderr) },
		probeLink: func(ctx context.Context) (linkAnswer, error) {
			dirs, err := state.DefaultDirs()
			if err != nil {
				return linkAnswer{}, err
			}
			open := func(ctx context.Context) error {
				res, err := macRunner.Run(ctx, "open", "-g", "vox://doctor")
				if err == nil && res.ExitCode != 0 {
					err = fmt.Errorf("open exited %d: %s", res.ExitCode, strings.TrimSpace(string(res.Stderr)))
				}
				return err
			}
			return probeVoxApp(ctx, open, dirs.State, 5*time.Second)
		},
		stateDir: func() (string, error) {
			dirs, err := state.DefaultDirs()
			return dirs.State, err
		},
		await:       core.DefaultAwait,
		getenv:      os.Getenv,
		installer:   realInstaller,
		home:        home,
		interactive: stdinIsTerminal,
		stdin:       os.Stdin,
		helper:      h,
		openLink: func(ctx context.Context, link string) error {
			if h == nil {
				return errors.New("no Vox app on this platform")
			}
			res, err := macRunner.Run(ctx, "open", "-g", link)
			if err == nil && res.ExitCode != 0 {
				err = fmt.Errorf("open exited %d: %s", res.ExitCode, strings.TrimSpace(string(res.Stderr)))
			}
			return err
		},
		voxPath: func() (string, error) {
			exe, err := os.Executable()
			if err != nil {
				return "", err
			}
			return filepath.EvalSymlinks(exe)
		},
		configDir: func() (string, error) {
			dirs, err := state.DefaultDirs()
			return dirs.Config, err
		},
	}
	if platform.Current() == platform.MacOS {
		d.restorer, d.backupInfo = vc, macBackupInfo
	} else {
		d.phrases, d.probeLink, d.enabler, d.dictationProcess, d.shortcuts, d.suspender = nil, nil, nil, nil, nil, nil
	}
	return d
}

// parseMs reads a setting given in whole milliseconds, the unit every Vox
// timing setting uses (ADR-0022). It must be a positive whole number.
func parseMs(v string) (int, bool) {
	ms, err := strconv.Atoi(v)
	return ms, err == nil && ms > 0
}

// setting is a setting's value from its variable, or else the settings file
// (ADR-0022, ADR-0030), and where it came from, for messages; "" if neither
// sets it. Flags, which win over both, are checked by the caller.
func setting(d deps, variable string) (value, source string, err error) {
	if v := d.getenv(variable); v != "" {
		return v, variable, nil
	}
	if d.configDir == nil {
		return "", "", nil
	}
	dir, err := d.configDir()
	if err != nil {
		return "", "", err
	}
	f, err := settings.Read(dir)
	if err != nil {
		return "", "", &refusal{
			message: message{heading: "Vox's settings file can't be read", detail: []string{err.Error()}},
			code:    exitCouldNotRun,
		}
	}
	if v, ok := f.Lookup(variable); ok {
		return v, f.Source(variable), nil
	}
	return "", "", nil
}

// onOff is an on-or-off setting from its variable or the settings file, or
// def if neither sets it, refused if it is anything else.
func onOff(d deps, variable string, def bool) (bool, error) {
	v, source, err := setting(d, variable)
	if err != nil {
		return false, err
	}
	switch v {
	case "":
		return def, nil
	case "on":
		return true, nil
	case "off":
		return false, nil
	}
	return false, &refusal{
		message: message{
			heading: source + " isn't on or off",
			detail:  []string{fmt.Sprintf("got %q", v)},
			prose:   fmt.Sprintf("Set it to on or off, or unset it for %s.", map[bool]string{true: "on", false: "off"}[def]),
		},
		code: exitCouldNotRun,
	}
}

// awaitFor is d.await with its timeout taken, in order, from the flag, the
// variable, or the default (ADR-0022). flag is "" when the flag wasn't given.
func awaitFor(d deps, flag string) (core.Await, error) {
	a := d.await
	source, v := "--"+switchTimeoutFlag, flag
	if v == "" {
		var err error
		if v, source, err = setting(d, switchTimeoutVar); err != nil {
			return a, err
		}
	}
	if v == "" {
		return a, nil
	}
	ms, ok := parseMs(v)
	if !ok {
		return a, &refusal{
			message: message{
				heading: source + " isn't a number of milliseconds",
				detail:  []string{fmt.Sprintf("got %q", v)},
				prose:   "Set it to a whole number of milliseconds, such as 3000, or unset it for the default.",
			},
			code: exitCouldNotRun,
		}
	}
	a.Timeout = core.Milliseconds(ms)
	return a, nil
}

// switchFunc is one switch, given the deps and how long to wait.
type switchFunc func(context.Context, deps, core.Await) (core.Report, error)

// dictate turns dictation on. When Vox pastes (ADR-0026), it first saves the
// clipboard and puts the dictation tool in Vox's mode, unless dictation is
// already on.
func dictate(ctx context.Context, d deps, a core.Await) (core.Report, error) {
	if err := whileSuspended(d, "dictation didn't start"); err != nil {
		return core.Report{}, err
	}
	p, err := pasterFor(d)
	if err != nil {
		return core.Report{}, err
	}
	if p != nil {
		if st, err := d.dictation.Recording(ctx); err != nil || st != core.StatusOn {
			if err := p.Begin(ctx); err != nil {
				return core.Report{}, err
			}
		}
	}
	return core.Dictate(ctx, d.dictation, a)
}

// command turns dictation off and returns to commands; when Vox pastes, it
// pastes the trimmed transcript before Command Mode.
func command(ctx context.Context, d deps, a core.Await) (core.Report, error) {
	deliver, err := deliverFor(d)
	if err != nil {
		return core.Report{}, err
	}
	return core.Command(ctx, d.dictation, d.recognizer, a, deliver)
}

// deliverFor is how text is delivered when dictation stops: pasted, when Vox
// pastes, or left to the dictation tool (nil).
func deliverFor(d deps) (core.Deliver, error) {
	p, err := pasterFor(d)
	if err != nil || p == nil {
		return nil, err
	}
	return p.Finish, nil
}

// pasteVar turns Vox's pasting on or off, and pasteRestoreVar sets how long
// after pasting the clipboard is put back, or off (ADR-0022, ADR-0026). The
// settings file (ADR-0030) can set both too.
const (
	pasteVar        = "VOX_PASTE"
	pasteRestoreVar = "VOX_PASTE_RESTORE"
)

// pasteTrailingSpaceVar turns the space after pasted text on or off
// (ADR-0031).
const pasteTrailingSpaceVar = "VOX_PASTE_TRAILING_SPACE"

// logPhrasesVar turns logging the end of each dictation on or off: the phrase
// removed, or the last three words when a phrase ended dictation and nothing
// was (ADR-0033). defaultLogPhrases is whether it is on unless set otherwise.
const (
	logPhrasesVar     = "VOX_LOG_PHRASES"
	defaultLogPhrases = true
)

// logTrimmed returns what records trimming in the run's log line, or nil
// when phrases aren't logged.
func logTrimmed(d deps, endedByPhrase bool) (func(trim.Result), error) {
	on, err := onOff(d, logPhrasesVar, defaultLogPhrases)
	if err != nil || !on || d.record == nil {
		return nil, err
	}
	return func(res trim.Result) {
		switch {
		case res.Removed != "":
			d.record.Removed, d.record.RemovedBy, d.record.Tail = res.Removed, strings.Join(res.By, ","), res.Tail
		case endedByPhrase:
			d.record.Kept = res.Tail
		}
	}, nil
}

// pasterFor is the paster for this run, or nil when Vox doesn't paste: turned
// off, or no helper or dictation-tool support on this platform.
func pasterFor(d deps) (*paste.Paster, error) {
	on, err := onOff(d, pasteVar, true)
	if err != nil || !on {
		return nil, err
	}
	if d.helper == nil || d.pasteTool == nil {
		return nil, nil
	}
	trigger, err := triggerFor(d, "")
	if err != nil {
		return nil, err
	}
	aliases, err := aliasesFor(d, nil)
	if err != nil {
		return nil, err
	}
	dir, err := d.stateDir()
	if err != nil {
		return nil, err
	}
	// A run started by a link was started by a spoken phrase, so the
	// transcript is known to end with one.
	endedByPhrase := d.record != nil && d.record.Source == "link"
	rule, err := ruleFor(d, append([]string{trigger}, aliases...), endedByPhrase)
	if err != nil {
		return nil, err
	}
	space, err := onOff(d, pasteTrailingSpaceVar, paste.DefaultTrailingSpace)
	if err != nil {
		return nil, err
	}
	trimmed, err := logTrimmed(d, endedByPhrase)
	if err != nil {
		return nil, err
	}
	restoreMs := paste.DefaultPasteRestoreDelayMs
	v, source, err := setting(d, pasteRestoreVar)
	if err != nil {
		return nil, err
	}
	switch v {
	case "":
	case "off":
		restoreMs = 0
	default:
		ms, ok := parseMs(v)
		if !ok {
			return nil, &refusal{
				message: message{
					heading: source + " isn't a number of milliseconds or off",
					detail:  []string{fmt.Sprintf("got %q", v)},
					prose:   "Set it to a whole number of milliseconds, such as 300, or off to leave the pasted text on the clipboard.",
				},
				code: exitCouldNotRun,
			}
		}
		restoreMs = ms
	}
	restore := core.Milliseconds(restoreMs)
	return &paste.Paster{
		RestoreDelay:  restore,
		Dir:           dir,
		Tool:          d.pasteTool,
		Clipboard:     d.helper,
		ModeKey:       superwhisper.ModeKey,
		Trim:          rule,
		TrailingSpace: space,
		Trimmed:       trimmed,
	}, nil
}

// verboseFlagHelp is --verbose's help row.
var verboseFlagHelp = [2]string{"-v, --verbose", "Say every step, not only the outcome"}

// runSwitch runs one switch while holding the lock, and reports how it ended:
// only its heading when it worked, and every step too with verbose. A switch
// that fails returns an error, whose message always has its details.
func runSwitch(ctx context.Context, stderr io.Writer, d deps, timeout string, verbose bool, sw switchFunc) error {
	a, err := awaitFor(d, timeout)
	if err != nil {
		return err
	}
	dir, err := d.stateDir()
	if err != nil {
		return err
	}
	lock, err := state.Acquire(dir)
	if err != nil {
		return err
	}
	defer func() { _ = lock.Release() }()

	rep, err := sw(ctx, d, a)
	if err != nil {
		return err
	}
	m := message{heading: rep.Heading}
	if verbose {
		m.detail = rep.Details
	} else if rep.Summary != "" {
		m.heading = rep.Summary
	}
	m.render(stderr)
	if d.record != nil {
		d.record.Outcome, d.record.Details = rep.Heading, rep.Details
	}
	return nil
}

// The system-settings-window routine's settings (ADR-0041), each with the
// values it takes, the first being its default.
var windowSettings = []struct {
	variable string
	param    string // its name in a permission handoff's link (ADR-0049)
	values   []string
	set      func(*helper.WindowOptions, string)
	get      func(helper.WindowOptions) string
}{
	{"VOX_SYSTEM_SETTINGS_WINDOW_ON_START", "on-start", []string{"hide", "show"},
		func(o *helper.WindowOptions, v string) { o.OnStart = v },
		func(o helper.WindowOptions) string { return o.OnStart }},
	{"VOX_SYSTEM_SETTINGS_WINDOW_ON_DIALOG", "on-dialog", []string{"quit", "stop"},
		func(o *helper.WindowOptions, v string) { o.OnDialog = v },
		func(o helper.WindowOptions) string { return o.OnDialog }},
	{"VOX_SYSTEM_SETTINGS_WINDOW_ON_DONE", "on-done", []string{"hide", "show", "close", "restore"},
		func(o *helper.WindowOptions, v string) { o.OnDone = v },
		func(o helper.WindowOptions) string { return o.OnDone }},
}

// windowOptions reads the system-settings-window routine's settings, refusing
// any value it doesn't take. Unset ones are left empty, for the default.
func windowOptions(d deps) (helper.WindowOptions, error) {
	var o helper.WindowOptions
	for _, ws := range windowSettings {
		v, source, err := setting(d, ws.variable)
		if err != nil {
			return o, err
		}
		if v == "" {
			continue
		}
		if !slices.Contains(ws.values, v) {
			return o, &refusal{
				message: message{
					heading: source + " isn't " + strings.Join(ws.values, ", "),
					detail:  []string{fmt.Sprintf("got %q", v)},
					prose:   fmt.Sprintf("Set it to one of those, or unset it for %s.", ws.values[0]),
				},
				code: exitCouldNotRun,
			}
		}
		ws.set(&o, v)
	}
	return o, nil
}
