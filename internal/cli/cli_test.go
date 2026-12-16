package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/lumaworkshop/luma-vox/internal/backup"
	"github.com/lumaworkshop/luma-vox/internal/connectors/native/macos"
	"github.com/lumaworkshop/luma-vox/internal/core"
	"github.com/lumaworkshop/luma-vox/internal/helper"
	"github.com/lumaworkshop/luma-vox/internal/setup"
	"github.com/lumaworkshop/luma-vox/internal/state"
)

// fakeDictation is a dictation tool that is always off unless told otherwise,
// and starts and stops as asked.
type fakeDictation struct {
	status   core.Status
	startErr error
	stuck    bool // Start and Stop don't change what Recording reads
}

func (f *fakeDictation) Name() string { return "Tool" }

func (f *fakeDictation) Start(context.Context) error {
	if f.startErr != nil {
		return f.startErr
	}
	if !f.stuck {
		f.status = core.StatusOn
	}
	return nil
}

func (f *fakeDictation) Stop(context.Context) error {
	if !f.stuck {
		f.status = core.StatusOff
	}
	return nil
}

func (f *fakeDictation) Recording(context.Context) (core.Status, error) {
	if f.status == "" {
		return core.StatusOff, nil
	}
	return f.status, nil
}

// fakeRecognizer confirms Command Mode unless it is off.
type fakeRecognizer struct{ off bool }

func (f *fakeRecognizer) Name() string { return "Recognizer" }

func (f *fakeRecognizer) CommandMode(ctx context.Context, wait time.Duration) (bool, error) {
	return f.SetMode(ctx, "command", wait)
}

func (f *fakeRecognizer) Modes() []core.RecognizerMode {
	return []core.RecognizerMode{
		{Name: "command", Title: "Command Mode", Description: "Only commands"},
		{Name: "spelling", Title: "Spelling Mode", Description: "Letter by letter"},
	}
}

func (f *fakeRecognizer) SetMode(context.Context, string, time.Duration) (bool, error) {
	return !f.off, nil
}

// testDeps uses tool, or an idle fake, a recognizer that answers, and a
// private state directory.
func testDeps(t *testing.T, tool core.DictationTool) deps {
	t.Helper()
	if tool == nil {
		tool = &fakeDictation{}
	}
	dir := t.TempDir()
	return deps{
		dictation:   tool,
		recognizer:  &fakeRecognizer{},
		stateDir:    func() (string, error) { return dir, nil },
		await:       core.Await{Timeout: 50 * time.Millisecond, Interval: time.Millisecond},
		getenv:      func(string) string { return "" },
		installer:   func() (installer, error) { return &fakeInstaller{}, nil },
		interactive: func() bool { return true },
		home:        "/Users/you",
	}
}

// vox runs vox with args against fakes and returns what it printed and its
// exit code.
func vox(t *testing.T, args ...string) (stdout, stderr string, code int) {
	t.Helper()
	return voxWith(t, testDeps(t, nil), args...)
}

func voxWith(t *testing.T, d deps, args ...string) (stdout, stderr string, code int) {
	t.Helper()
	var out, errOut bytes.Buffer
	code = run(t.Context(), args, &out, &errOut, "test", d)
	return out.String(), errOut.String(), code
}

func TestHelp(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		args []string
		want []string // lines stdout must contain
	}{
		{"bare vox", nil, []string{"USAGE", "CORE COMMANDS", "GETTING STARTED", "LEARN MORE"}},
		{"help flag", []string{"--help"}, []string{"CORE COMMANDS"}},
		{"short help flag", []string{"-h"}, []string{"CORE COMMANDS"}},
		{"help command", []string{"help"}, []string{"CORE COMMANDS"}},
		{"command help flag", []string{"dictate", "--help"}, []string{"USAGE\n  vox dictate\n", "EXIT CODES"}},
		{"help for a command", []string{"help", "off"}, []string{"USAGE\n  vox off\n", `"luma shutdown"`}},
		{"help after other args", []string{"use", "dictate", "-h"}, []string{"USAGE\n  vox use <role>\n", "ROLES"}},
		{"version", []string{"--version"}, []string{"vox test"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			stdout, stderr, code := vox(t, tt.args...)
			if code != exitDone {
				t.Errorf("vox %v exited %d, want %d", tt.args, code, exitDone)
			}
			if stderr != "" {
				t.Errorf("vox %v wrote to stderr: %q", tt.args, stderr)
			}
			for _, w := range tt.want {
				if !strings.Contains(stdout, w) {
					t.Errorf("vox %v stdout = %q, want it to contain %q", tt.args, stdout, w)
				}
			}
		})
	}
}

func TestTopHelpListsEveryCommand(t *testing.T) {
	t.Parallel()
	stdout, _, _ := vox(t)
	for _, s := range specs {
		if !strings.Contains(stdout, "\n  "+s.usage()+" ") {
			t.Errorf("top-level help doesn't list %q", s.usage())
		}
	}
}

func TestRefusals(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		args    []string
		heading string
		detail  string
	}{
		{"unknown command", []string{"dictat"}, "Unknown command dictat", "did you mean dictate"},
		{"unknown command for help", []string{"help", "dictat"}, "Unknown command dictat", "did you mean dictate"},
		{"unknown flag", []string{"dictate", "--foo"}, "Unknown flag --foo", ""},
		{"unknown short flag", []string{"-v"}, "Unknown flag -v", ""},
		{"stray argument", []string{"dictate", "now"}, "vox dictate takes no arguments", "got now"},
		{"use without a role", []string{"use"}, "Name the role to use", "one of command, dictate"},
		{"use with an unknown role", []string{"use", "siri"}, "Unknown role siri", ""},
		{"not built", []string{"sleep"}, "vox sleep isn't built yet", "planned for phase 10"},
		{"not built, with a role", []string{"use", "dictate"}, "vox use isn't built yet", "planned for phase 8"},
		{"not built, with any arguments", []string{"role", "command", "talon"}, "vox role isn't built yet", "planned for phase 8"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			stdout, stderr, code := vox(t, tt.args...)
			if code != exitCouldNotRun {
				t.Errorf("vox %v exited %d, want %d", tt.args, code, exitCouldNotRun)
			}
			if stdout != "" {
				t.Errorf("vox %v wrote to stdout: %q", tt.args, stdout)
			}
			if got := strings.SplitN(stderr, "\n", 2)[0]; got != tt.heading {
				t.Errorf("vox %v heading = %q, want %q", tt.args, got, tt.heading)
			}
			if tt.detail != "" && !strings.Contains(stderr, tt.detail) {
				t.Errorf("vox %v stderr = %q, want it to contain %q", tt.args, stderr, tt.detail)
			}
		})
	}
}

// everyOutput runs every invocation a person is likely to try and returns what
// each printed, so the shape checks below cover every message, not a sample.
func everyOutput(t *testing.T) map[string]string {
	t.Helper()
	invocations := [][]string{nil, {"help"}, {"dictat"}, {"-v"}, {"use"}, {"use", "siri"}}
	for _, s := range specs {
		invocations = append(invocations,
			[]string{s.name, "--help"},
			[]string{s.name, "--nope"},
		)
		if len(s.tools) == 0 {
			invocations = append(invocations, []string{s.name}, []string{s.name, "extra"})
		}
	}
	outputs := map[string]string{}
	for _, args := range invocations {
		stdout, stderr, _ := vox(t, args...)
		outputs[strings.Join(append([]string{"vox"}, args...), " ")] = stdout + stderr
	}
	return outputs
}

func TestMessagesNeverUseBackticks(t *testing.T) {
	t.Parallel()
	for inv, out := range everyOutput(t) {
		if strings.Contains(out, "`") {
			t.Errorf("%s printed a backtick: %q", inv, out)
		}
	}
}

func TestOfferedCommandsRun(t *testing.T) {
	t.Parallel()
	for inv, out := range everyOutput(t) {
		lines := strings.Split(out, "\n")
		for i, line := range lines {
			if !strings.HasSuffix(line, ":") || i+1 >= len(lines) {
				continue
			}
			offered := strings.TrimSpace(lines[i+1])
			if !strings.HasPrefix(offered, "vox ") || strings.Contains(offered, "<") {
				continue
			}
			if _, stderr, code := vox(t, strings.Fields(offered)[1:]...); code != exitDone {
				t.Errorf("%s offered %q, which exited %d: %q", inv, offered, code, stderr)
			}
		}
	}
}

func TestEveryCommandStatesItsExitCodes(t *testing.T) {
	t.Parallel()
	for _, s := range specs {
		stdout, _, _ := vox(t, s.name, "--help")
		if !strings.Contains(stdout, "\nEXIT CODES\n  "+exitLine(s.exitCodes())+"\n") {
			t.Errorf("vox %s --help doesn't state its exit codes: %q", s.name, stdout)
		}
	}
}

func TestDictateAndCommand(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		tool     *fakeDictation
		args     []string
		wantCode int
		want     string // stderr
	}{
		{"dictate", &fakeDictation{}, []string{"dictate"}, exitDone, "Dictating\n"},
		{"dictate verbose", &fakeDictation{}, []string{"dictate", "--verbose"}, exitDone, "Dictating\n  Tool recording\n"},
		{"dictate again", &fakeDictation{status: core.StatusOn}, []string{"dictate", "-v"}, exitDone, "Dictating\n  Tool was already recording\n"},
		{"command", &fakeDictation{status: core.StatusOn}, []string{"command"}, exitDone, "Back to commands\n"},
		{"command verbose", &fakeDictation{status: core.StatusOn}, []string{"command", "--verbose"}, exitDone, "Back to commands\n  Tool stopped\n  Recognizer in Command Mode\n"},
		{"command again", &fakeDictation{}, []string{"command", "-v"}, exitDone, "Back to commands\n  Tool was already stopped\n  Recognizer in Command Mode\n"},
		{
			"tool missing",
			&fakeDictation{startErr: &core.ExplainedError{What: "Tool isn't installed", Next: "Install it.", Err: core.ErrNotSetUp}},
			[]string{"dictate"}, exitNotSetUp, "Tool isn't installed\n\nInstall it.\n",
		},
		{"state unreadable", &fakeDictation{status: core.StatusUnknown, stuck: true}, []string{"command"}, exitUnverifiable, "Tool asked to stop recording\n  whether it did can't be read\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			stdout, stderr, code := voxWith(t, testDeps(t, tt.tool), tt.args...)
			if code != tt.wantCode {
				t.Errorf("vox %v exited %d, want %d", tt.args, code, tt.wantCode)
			}
			if stdout != "" {
				t.Errorf("vox %v wrote to stdout: %q", tt.args, stdout)
			}
			if stderr != tt.want {
				t.Errorf("vox %v stderr = %q, want %q", tt.args, stderr, tt.want)
			}
		})
	}
}

func TestCommandWhenTheRecognizerDoesNotAnswer(t *testing.T) {
	t.Parallel()
	d := testDeps(t, &fakeDictation{status: core.StatusOn})
	d.recognizer = &fakeRecognizer{off: true}
	_, stderr, code := voxWith(t, d, "command")
	if code != exitUnverifiable {
		t.Errorf("vox command exited %d, want %d", code, exitUnverifiable)
	}
	want := "Recognizer didn't confirm Command Mode\n  Tool stopped, but Recognizer didn't answer; it may be off\n"
	if stderr != want {
		t.Errorf("vox command stderr = %q, want %q", stderr, want)
	}
}

func TestSwitchWhileAnotherRunsIsBusy(t *testing.T) {
	t.Parallel()
	d := testDeps(t, nil)
	dir, _ := d.stateDir()
	held, err := state.Acquire(dir)
	if err != nil {
		t.Fatalf("Acquire error = %v", err)
	}
	defer func() { _ = held.Release() }()

	_, stderr, code := voxWith(t, d, "dictate")
	if code != exitBusy {
		t.Errorf("vox dictate exited %d, want %d", code, exitBusy)
	}
	if want := "Another switch is in progress\n\nTry again in a moment.\n"; stderr != want {
		t.Errorf("vox dictate stderr = %q, want %q", stderr, want)
	}
}

func TestSwitchTimeoutSetting(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		value    string
		wantCode int
		wantHead string
	}{
		{"unset", "", exitDone, "Dictating"},
		{"valid", "3000", exitDone, "Dictating"},
		{"not a duration", "soon", exitCouldNotRun, "VOX_SWITCH_TIMEOUT isn't a number of milliseconds"},
		{"zero", "0", exitCouldNotRun, "VOX_SWITCH_TIMEOUT isn't a number of milliseconds"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			d := testDeps(t, nil)
			d.getenv = func(k string) string {
				if k == switchTimeoutVar {
					return tt.value
				}
				return ""
			}
			_, stderr, code := voxWith(t, d, "dictate")
			if code != tt.wantCode {
				t.Errorf("vox dictate with %s=%q exited %d, want %d", switchTimeoutVar, tt.value, code, tt.wantCode)
			}
			if got := strings.SplitN(stderr, "\n", 2)[0]; got != tt.wantHead {
				t.Errorf("vox dictate with %s=%q heading = %q, want %q", switchTimeoutVar, tt.value, got, tt.wantHead)
			}
		})
	}
}

func TestSwitchHelpSaysHowToTuneTheWait(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"dictate", "command"} {
		stdout, _, _ := vox(t, name, "--help")
		if !strings.Contains(stdout, "--switch-timeout or VOX_SWITCH_TIMEOUT, in ms") {
			t.Errorf("vox %s --help doesn't mention VOX_SWITCH_TIMEOUT: %q", name, stdout)
		}
	}
}

// The flag wins over the variable, which wins over the default (ADR-0022), and
// a bad value is refused naming where it came from.
func TestSwitchTimeoutPrecedence(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		args     []string
		env      string
		wantHead string
	}{
		{"flag alone", []string{"dictate", "--switch-timeout", "3000"}, "", "Dictating"},
		{"bad flag", []string{"dictate", "--switch-timeout", "soon"}, "", "--switch-timeout isn't a number of milliseconds"},
		{"good flag beats bad variable", []string{"dictate", "--switch-timeout", "3000"}, "soon", "Dictating"},
		{"bad flag beats good variable", []string{"command", "--switch-timeout", "soon"}, "3000", "--switch-timeout isn't a number of milliseconds"},
		{"bad variable without flag", []string{"command"}, "soon", "VOX_SWITCH_TIMEOUT isn't a number of milliseconds"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			d := testDeps(t, nil)
			d.getenv = func(k string) string {
				if k == switchTimeoutVar {
					return tt.env
				}
				return ""
			}
			_, stderr, _ := voxWith(t, d, tt.args...)
			if got := strings.SplitN(stderr, "\n", 2)[0]; got != tt.wantHead {
				t.Errorf("vox %v with %s=%q heading = %q, want %q", tt.args, switchTimeoutVar, tt.env, got, tt.wantHead)
			}
		})
	}
}

// Help rows put every description in the same column, however long the
// left-hand entry, with at least two spaces between them.
func TestRowKeepsDescriptionsInOneColumn(t *testing.T) {
	t.Parallel()
	for _, left := range []string{"on", "use <tool>", "--switch-timeout <ms>", strings.Repeat("x", column)} {
		var b bytes.Buffer
		row(&b, left, "Describe it")
		line := strings.TrimSuffix(b.String(), "\n")
		desc := strings.Index(line, "Describe it")
		if len(left)+4 <= column && desc != column {
			t.Errorf("row(%q) puts the description at %d, want %d: %q", left, desc, column, line)
		}
		if !strings.Contains(line, left+"  ") {
			t.Errorf("row(%q) leaves fewer than two spaces: %q", left, line)
		}
	}
}

// fakeInstaller records how it was asked to install, and reports creating the
// app.
type fakeInstaller struct {
	trigger string
	dryRun  bool
}

func (f *fakeInstaller) Install(_ context.Context, req setup.Request) (setup.Report, error) {
	f.trigger, f.dryRun = req.Trigger, req.DryRun
	return setup.Report{
		Changes:       []setup.Change{{Verb: "created", Path: "/Users/you/Applications/Vox.app"}},
		Commands:      setup.Commands(req.Trigger, req.Aliases...),
		DryRun:        req.DryRun,
		ManualPhrases: true,
	}, nil
}

func TestSetup(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name        string
		args        []string
		env         string
		wantCode    int
		wantTrigger string
		wantDryRun  bool
		want        []string // lines stderr must contain
	}{
		{"default", []string{"setup"}, "", exitDone, "luma", false,
			[]string{"Vox is set up\n\n  [added]  ~/Applications/Vox.app\n", "  luma dictate", "vox://dictate", "  luma command"}},
		{"dry run", []string{"setup", "-n"}, "", exitDone, "luma", true,
			[]string{"Vox would be set up\n\n  [would add]  ~/Applications/Vox.app\n"}},
		{"trigger flag", []string{"setup", "--trigger", "zebra"}, "", exitDone, "zebra", false, []string{"  zebra dictate"}},
		{"trigger variable", []string{"setup"}, "otter", exitDone, "otter", false, []string{"  otter command"}},
		{"flag beats variable", []string{"setup", "--trigger", "zebra"}, "otter", exitDone, "zebra", false, nil},
		{"bad trigger", []string{"setup", "--trigger", "Vox Now"}, "", exitCouldNotRun, "", false,
			[]string{"--trigger isn't a trigger word"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			inst := &fakeInstaller{}
			d := testDeps(t, nil)
			d.installer = func() (installer, error) { return inst, nil }
			d.getenv = func(k string) string {
				if k == triggerVar {
					return tt.env
				}
				return ""
			}
			stdout, stderr, code := voxWith(t, d, tt.args...)
			if code != tt.wantCode {
				t.Errorf("vox %v exited %d, want %d: %q", tt.args, code, tt.wantCode, stderr)
			}
			if stdout != "" {
				t.Errorf("vox %v wrote to stdout: %q", tt.args, stdout)
			}
			if inst.trigger != tt.wantTrigger || inst.dryRun != tt.wantDryRun {
				t.Errorf("vox %v installed with trigger %q, dry run %v; want %q, %v", tt.args, inst.trigger, inst.dryRun, tt.wantTrigger, tt.wantDryRun)
			}
			for _, w := range tt.want {
				if !strings.Contains(stderr, w) {
					t.Errorf("vox %v stderr = %q, want it to contain %q", tt.args, stderr, w)
				}
			}
		})
	}
}

func TestSetupWhereNoInstallerIsBuilt(t *testing.T) {
	t.Parallel()
	d := testDeps(t, nil)
	d.installer = func() (installer, error) { return nil, nil }
	_, stderr, code := voxWith(t, d, "setup")
	if code != exitDone {
		t.Errorf("vox setup exited %d, want %d", code, exitDone)
	}
	if !strings.Contains(stderr, "vox setup isn't available on") {
		t.Errorf("vox setup stderr = %q, want it to say setup isn't available", stderr)
	}
}

func TestLink(t *testing.T) {
	t.Parallel()
	tests := []struct {
		link     string
		wantCode int
		wantHead string
	}{
		{"vox://dictate", exitDone, "Dictating"},
		{"vox://command", exitDone, "Back to commands"},
		{"vox://off", exitCouldNotRun, "Not a link Vox runs"},
		{"vox://dictate/now", exitCouldNotRun, "Not a link Vox runs"},
		{"http://dictate", exitCouldNotRun, "Not a link Vox runs"},
		{"vox://setup", exitCouldNotRun, "Not a link Vox runs"},
		{"vox://check", exitDone, "Vox can read Tool"},
	}
	for _, tt := range tests {
		t.Run(tt.link, func(t *testing.T) {
			t.Parallel()
			_, stderr, code := vox(t, "link", tt.link)
			if code != tt.wantCode {
				t.Errorf("vox link %s exited %d, want %d", tt.link, code, tt.wantCode)
			}
			if got := strings.SplitN(stderr, "\n", 2)[0]; got != tt.wantHead {
				t.Errorf("vox link %s heading = %q, want %q", tt.link, got, tt.wantHead)
			}
		})
	}
}

func TestLinkIsHiddenFromHelp(t *testing.T) {
	t.Parallel()
	stdout, _, _ := vox(t)
	if strings.Contains(stdout, "link") {
		t.Errorf("top-level help mentions link: %q", stdout)
	}
}

// logLines runs vox with d and args, and returns the lines it wrote to the log.
func logLines(t *testing.T, d deps, args ...string) []string {
	t.Helper()
	voxWith(t, d, args...)
	dir, _ := d.stateDir()
	data, err := os.ReadFile(filepath.Join(dir, "activity.log")) //nolint:gosec // G304: a test's temporary folder.
	if err != nil {
		t.Fatalf("no log after vox %v: %v", args, err)
	}
	return strings.Split(strings.TrimSpace(string(data)), "\n")
}

func TestEveryRunIsLogged(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name        string
		tool        *fakeDictation
		interactive bool
		args        []string
		want        []string
	}{
		{"a phrase through the Vox app", &fakeDictation{status: core.StatusOn}, false, []string{"link", "vox://command"},
			[]string{`cmd="vox link vox://command"`, "source=link", "exit=0", `outcome="Back to commands"`,
				`details="Tool stopped; Recognizer in Command Mode"`}},
		{"a person at a terminal", &fakeDictation{}, true, []string{"dictate"},
			[]string{`cmd="vox dictate"`, "source=terminal", "exit=0", `outcome=Dictating`, `details="Tool recording"`}},
		{"another program", &fakeDictation{}, false, []string{"dictate"}, []string{"source=program"}},
		{"a failure", &fakeDictation{status: core.StatusUnknown, stuck: true}, true, []string{"command"},
			[]string{"exit=4", `outcome="Tool asked to stop recording"`, `details="whether it did can't be read"`}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			d := testDeps(t, tt.tool)
			d.interactive = func() bool { return tt.interactive }
			lines := logLines(t, d, tt.args...)
			if len(lines) != 1 {
				t.Fatalf("log has %d lines, want 1: %q", len(lines), lines)
			}
			for _, w := range tt.want {
				if !strings.Contains(lines[0], w) {
					t.Errorf("log line = %q, want it to contain %q", lines[0], w)
				}
			}
		})
	}
}

func TestOverIsAnAliasForCommand(t *testing.T) {
	t.Parallel()
	for _, args := range [][]string{{"over"}, {"link", "vox://over"}} {
		_, stderr, code := voxWith(t, testDeps(t, &fakeDictation{status: core.StatusOn}), args...)
		if code != exitDone || !strings.HasPrefix(stderr, "Back to commands\n") {
			t.Errorf("vox %v exited %d with %q, want it to return to commands", args, code, stderr)
		}
	}
	stdout, _, _ := vox(t, "help", "over")
	if !strings.Contains(stdout, "USAGE\n  vox command\n") || !strings.Contains(stdout, `Also run as vox over, and spoken as "luma over".`) {
		t.Errorf("vox help over = %q, want command's help naming the alias", stdout)
	}
}

func TestTrimCommand(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		args []string
		env  string
		in   string
		want string
	}{
		{"default trigger", []string{"trim"}, "", "How are you? Luma over.\n", "How are you?\n"},
		{"trigger flag", []string{"trim", "--trigger", "octopus"}, "", "Done. Octopus command.", "Done."},
		{"trigger variable", []string{"trim"}, "octopus", "Done. Octopus over.", "Done."},
		{"nothing to trim", []string{"trim"}, "", "The game is over.", "The game is over."},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			d := testDeps(t, nil)
			d.interactive = func() bool { return false }
			d.stdin = strings.NewReader(tt.in)
			d.getenv = func(k string) string {
				if k == triggerVar {
					return tt.env
				}
				return ""
			}
			stdout, stderr, code := voxWith(t, d, tt.args...)
			if code != exitDone || stderr != "" {
				t.Errorf("vox %v exited %d with stderr %q", tt.args, code, stderr)
			}
			if stdout != tt.want {
				t.Errorf("vox %v stdout = %q, want %q", tt.args, stdout, tt.want)
			}
		})
	}
}

func TestTrimAtATerminalSaysHowToUseIt(t *testing.T) {
	t.Parallel()
	_, stderr, code := vox(t, "trim")
	if code != exitCouldNotRun || !strings.HasPrefix(stderr, "vox trim reads text on standard input\n") {
		t.Errorf("vox trim at a terminal exited %d with %q", code, stderr)
	}
}

func TestTrimNeverLogsText(t *testing.T) {
	t.Parallel()
	d := testDeps(t, nil)
	d.interactive = func() bool { return false }
	d.stdin = strings.NewReader("A private sentence. Luma over.")
	lines := logLines(t, d, "trim")
	if strings.Contains(lines[0], "private") || !strings.Contains(lines[0], `details="removed 11 characters"`) {
		t.Errorf("log line = %q, want no text and the characters removed", lines[0])
	}
}

func TestTriggerAliases(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		args     []string
		env      string
		in       string
		wantOut  string
		wantErr  string
		wantCode int
	}{
		{"trim with an alias flag", []string{"trim", "--trigger-alias", "looma"}, "", "Done. Looma over.", "Done.", "", exitDone},
		{"trim with aliases in the variable", []string{"trim"}, "looma, zubo", "Done. Zubo over.", "Done.", "", exitDone},
		{"trim without the alias", []string{"trim"}, "", "Done. Looma over.", "Done. Looma over.", "", exitDone},
		{"flag beats variable", []string{"trim", "--trigger-alias", "looma"}, "zubo", "Done. Zubo over.", "Done. Zubo over.", "", exitDone},
		{"bad alias", []string{"trim", "--trigger-alias", "Loo Ma"}, "", "x", "", "--trigger-alias isn't a list of trigger words", exitCouldNotRun},
		{"setup prints alias phrases", []string{"setup", "--trigger-alias", "looma"}, "", "", "", "  PHRASE          OPENS            OPTIONAL ALIASES\n  luma dictate    vox://dictate    looma dictate\n", exitDone},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			d := testDeps(t, nil)
			d.interactive = func() bool { return false }
			d.stdin = strings.NewReader(tt.in)
			d.getenv = func(k string) string {
				if k == triggerAliasVar {
					return tt.env
				}
				return ""
			}
			stdout, stderr, code := voxWith(t, d, tt.args...)
			if code != tt.wantCode {
				t.Errorf("vox %v exited %d, want %d: %q", tt.args, code, tt.wantCode, stderr)
			}
			if stdout != tt.wantOut {
				t.Errorf("vox %v stdout = %q, want %q", tt.args, stdout, tt.wantOut)
			}
			if tt.wantErr != "" && !strings.Contains(stderr, tt.wantErr) {
				t.Errorf("vox %v stderr = %q, want it to contain %q", tt.args, stderr, tt.wantErr)
			}
		})
	}
}

func TestPasteSetting(t *testing.T) {
	t.Parallel()
	d := testDeps(t, nil)
	d.getenv = func(k string) string {
		if k == pasteVar {
			return "maybe"
		}
		return ""
	}
	_, stderr, code := voxWith(t, d, "dictate")
	if code != exitCouldNotRun || !strings.HasPrefix(stderr, "VOX_PASTE isn't on or off\n") {
		t.Errorf("vox dictate with VOX_PASTE=maybe exited %d: %q", code, stderr)
	}
}

func TestPasteRestoreSetting(t *testing.T) {
	t.Parallel()
	d := testDeps(t, nil)
	d.helper = fakeHelper{}
	d.pasteTool = fakePasteTool{}
	d.getenv = func(k string) string {
		if k == pasteRestoreVar {
			return "soon"
		}
		return ""
	}
	_, stderr, code := voxWith(t, d, "dictate")
	if code != exitCouldNotRun || !strings.HasPrefix(stderr, "VOX_PASTE_RESTORE isn't a number of milliseconds or off\n") {
		t.Errorf("vox dictate with VOX_PASTE_RESTORE=soon exited %d: %q", code, stderr)
	}
}

type fakeHelper struct{}

func (fakeHelper) SaveClipboard(context.Context, string) (int, error)          { return 1, nil }
func (fakeHelper) SetText(context.Context, string) (int, error)                { return 2, nil }
func (fakeHelper) RestoreClipboard(context.Context, string, int) (bool, error) { return true, nil }
func (fakeHelper) Paste(context.Context) error                                 { return nil }
func (fakeHelper) Accessibility(context.Context, bool) (bool, error)           { return true, nil }
func (fakeHelper) SettingsWindowVoiceControl(context.Context, bool, helper.WindowOptions) (string, error) {
	return "pressed", nil
}

type fakePasteTool struct{ transcript string }

func (fakePasteTool) ActiveMode(context.Context) (string, error) { return "default", nil }
func (fakePasteTool) SwitchMode(context.Context, string) error   { return nil }
func (f fakePasteTool) Transcript(context.Context, time.Time) (string, error) {
	return f.transcript, nil
}

func TestPhrasesAreLogged(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name, transcript, logPhrases, want, notWant string
	}{
		{"removed", "This is test number three. Boomer over.", "",
			`removed="Boomer over." by=misheard-ending tail="three. Boomer over."`, "kept="},
		{"kept", "Welcome to the jungle Boomer over.", "", `kept="jungle Boomer over."`, "removed="},
		{"turned off", "This is test number three. Boomer over.", "off", "", "Boomer"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			d := testDeps(t, &fakeDictation{})
			d.helper = fakeHelper{}
			d.pasteTool = fakePasteTool{transcript: tt.transcript}
			d.getenv = func(k string) string {
				if k == logPhrasesVar {
					return tt.logPhrases
				}
				return ""
			}
			voxWith(t, d, "link", "vox://dictate")
			lines := logLines(t, d, "link", "vox://over")
			last := lines[len(lines)-1]
			if !strings.Contains(last, tt.want) || strings.Contains(last, tt.notWant) {
				t.Errorf("log line = %q, want it to contain %q and not %q", last, tt.want, tt.notWant)
			}
			for _, line := range lines[:len(lines)-1] {
				if strings.Contains(line, "Boomer") {
					t.Errorf("the run that started dictation logged text: %q", line)
				}
			}
		})
	}
}

// withConfig gives d a settings directory holding text as its settings file.
func withConfig(t *testing.T, d deps, text string) deps {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "config.toml"), []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	d.configDir = func() (string, error) { return dir, nil }
	return d
}

func TestSettingsFile(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		file    string
		env     map[string]string
		args    []string
		in      string
		wantOut string
		wantErr string
	}{
		{"alias from the file", `trigger_aliases = ["uma"]`, nil, []string{"trim"}, "Done. Uma over.", "Done.", ""},
		{"variable beats the file", `trigger_aliases = ["uma"]`, map[string]string{"VOX_TRIGGER_ALIASES": "zubo"}, []string{"trim"}, "Done. Uma over.", "Done. Uma over.", ""},
		{"flag beats the file", `trigger = "octopus"`, nil, []string{"trim", "--trigger", "luma"}, "Done. Luma over.", "Done.", ""},
		{"bad value names the file", `trigger = "Luma Vox"`, nil, []string{"trim"}, "x", "", "trigger in "},
		{"unknown setting", `trigger_alias = ["uma"]`, nil, []string{"trim"}, "x", "", "unknown setting trigger_alias"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			d := withConfig(t, testDeps(t, nil), tt.file)
			d.interactive = func() bool { return false }
			d.stdin = strings.NewReader(tt.in)
			d.getenv = func(k string) string { return tt.env[k] }
			stdout, stderr, _ := voxWith(t, d, tt.args...)
			if stdout != tt.wantOut {
				t.Errorf("vox %v stdout = %q, want %q (stderr %q)", tt.args, stdout, tt.wantOut, stderr)
			}
			if tt.wantErr != "" && !strings.Contains(stderr, tt.wantErr) {
				t.Errorf("vox %v stderr = %q, want it to mention %q", tt.args, stderr, tt.wantErr)
			}
		})
	}
}

func TestSetupWritesTheStarterSettingsFile(t *testing.T) {
	t.Parallel()
	d := testDeps(t, nil)
	dir := t.TempDir()
	d.configDir = func() (string, error) { return dir, nil }
	_, stderr, code := voxWith(t, d, "setup")
	if code != exitDone || !strings.Contains(stderr, "[added]  "+filepath.Join(dir, "config.toml")) {
		t.Errorf("vox setup exited %d: %q", code, stderr)
	}
	if _, stderr, _ = voxWith(t, d, "setup"); !strings.Contains(stderr, "[unchanged]  "+filepath.Join(dir, "config.toml")) {
		t.Errorf("second vox setup: %q, want the settings file unchanged", stderr)
	}
}

func TestTrimSmartFlag(t *testing.T) {
	t.Parallel()
	for args, want := range map[string]string{"trim": "Three. Boomer over.", "trim --ended-by-phrase": "Three."} {
		d := testDeps(t, nil)
		d.interactive = func() bool { return false }
		d.stdin = strings.NewReader("Three. Boomer over.")
		if stdout, _, _ := voxWith(t, d, strings.Fields(args)...); stdout != want {
			t.Errorf("vox %s = %q, want %q", args, stdout, want)
		}
	}
}

func TestTrimLevers(t *testing.T) {
	t.Parallel()
	const in = "Three. Luna over. Boomer over."
	tests := []struct {
		env  map[string]string
		file string
		want string
	}{
		{nil, "", "Three."},
		{map[string]string{"VOX_SMART_TRIM": "off"}, "", "Three. Luna over. Boomer over."},
		{nil, "smart_trim = false", "Three. Luna over. Boomer over."},
		{map[string]string{"VOX_SMART_TRIM": "off", "VOX_TRIM_MISHEARD_ENDING": "on"}, "", "Three. Luna over."},
		{nil, "trim_near_misses = false", "Three. Luna over."},
		{map[string]string{"VOX_SMART_TRIM": "maybe"}, "", ""},
	}
	for _, tt := range tests {
		d := withConfig(t, testDeps(t, nil), tt.file)
		d.interactive = func() bool { return false }
		d.stdin = strings.NewReader(in)
		d.getenv = func(k string) string { return tt.env[k] }
		stdout, stderr, _ := voxWith(t, d, "trim", "--ended-by-phrase")
		if stdout != tt.want {
			t.Errorf("env %v, file %q: vox trim = %q, want %q (stderr %q)", tt.env, tt.file, stdout, tt.want, stderr)
		}
	}
}

type fakeCommandState struct{ status core.Status }

func (f fakeCommandState) Status(context.Context) (core.Status, error) { return f.status, nil }

type fakeDictationApp struct{ running bool }

func (f fakeDictationApp) Running(context.Context) (bool, error) { return f.running, nil }

func TestStatus(t *testing.T) {
	t.Parallel()
	app := filepath.Join(t.TempDir(), "Vox.app")
	if err := os.Mkdir(app, 0o700); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name      string
		command   core.Status
		running   bool
		appPath   string
		want      []string
		wantNotes []string
	}{
		{"all on", core.StatusOn, true, app,
			[]string{"vox\n  status     on\n", "commands     Recognizer\n  status     on\n  mode       unknown\n", "  app        on\n", "background\n  status     on\n"},
			[]string{"Recognizer's mode can't be read"}},
		{"asleep", core.StatusAsleep, true, app, []string{"vox\n  status     asleep\n"}, []string{"Recognizer is asleep\n  say \"wake up\""}},
		{"recognizer off", core.StatusOff, true, app, []string{"vox\n  status     partly on\n"}, []string{"Recognizer is off"}},
		{"app not running", core.StatusOn, false, app, []string{"vox\n  status     partly on\n", "  app        off\n"}, []string{"Tool isn't running", "  open -a Tool"}},
		{"asleep, app not running", core.StatusAsleep, false, app, []string{"vox\n  status     partly on\n"}, []string{"Recognizer is asleep", "Tool isn't running"}},
		{"everything off", core.StatusOff, false, app, []string{"vox\n  status     off\n"}, []string{"Recognizer is off", "Tool isn't running"}},
		{"no Vox app", core.StatusOn, true, filepath.Join(app, "missing"), []string{"vox\n  status     setup incomplete\n", "background\n  status     off\n"}, []string{"The Vox app isn't installed", "  vox setup"}},
		{"no Vox app, everything off", core.StatusOff, false, filepath.Join(app, "missing"), []string{"vox\n  status     setup incomplete\n"}, []string{"The Vox app isn't installed"}},
		{"unreadable", core.StatusUnknown, true, app, []string{"vox\n  status     unknown\n"}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			d := testDeps(t, nil)
			d.commandState = fakeCommandState{tt.command}
			d.dictationApp = fakeDictationApp{tt.running}
			d.appPath = func() string { return tt.appPath }
			stdout, stderr, code := voxWith(t, d, "status")
			if code != exitDone || stderr != "" {
				t.Errorf("vox status exited %d with stderr %q", code, stderr)
			}
			for _, w := range append(tt.want, tt.wantNotes...) {
				if !strings.Contains(stdout, w) {
					t.Errorf("vox status printed:\n%s\nwant it to contain %q", stdout, w)
				}
			}
		})
	}
}

func TestStatusJSON(t *testing.T) {
	t.Parallel()
	d := testDeps(t, &fakeDictation{status: core.StatusOn})
	d.commandState = fakeCommandState{core.StatusAsleep}
	d.dictationApp = fakeDictationApp{true}
	d.appPath = func() string { return t.TempDir() }
	stdout, _, code := voxWith(t, d, "status", "--json")
	var got struct {
		Vox     struct{ Status string }
		Command struct {
			Tool, Name, Status, Mode string
		}
		Dictation struct {
			Tool, Status, App string
		} `json:"dictate"`
		Background struct{ Status string }
		Messages   []struct{ Level, Code string }
	}
	if err := json.Unmarshal([]byte(stdout), &got); err != nil || code != exitDone {
		t.Fatalf("vox status --json exited %d, printed %q: %v", code, stdout, err)
	}
	if got.Vox.Status != "asleep" || got.Command.Status != "asleep" || got.Command.Mode != "unknown" ||
		got.Dictation.Status != "on" || got.Dictation.App != "on" || got.Background.Status != "on" {
		t.Errorf("vox status --json = %+v", got)
	}
	codes := []string{}
	for _, m := range got.Messages {
		codes = append(codes, m.Level+":"+m.Code)
	}
	if strings.Join(codes, " ") != "note:command-mode-unreadable note:command-asleep" {
		t.Errorf("messages = %v", codes)
	}
}

func TestStatusJSONSpellsStatesWithHyphens(t *testing.T) {
	t.Parallel()
	app := t.TempDir()
	for running, want := range map[bool]string{false: "partly-on", true: "on"} {
		d := testDeps(t, nil)
		d.commandState = fakeCommandState{core.StatusOn}
		d.dictationApp = fakeDictationApp{running}
		d.appPath = func() string { return app }
		stdout, _, _ := voxWith(t, d, "status", "--json")
		var got struct{ Vox struct{ Status string } }
		if err := json.Unmarshal([]byte(stdout), &got); err != nil || got.Vox.Status != want {
			t.Errorf("app running %v: vox status --json gave Vox %q, want %q (%v)", running, got.Vox.Status, want, err)
		}
	}
}

func TestMode(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		args     []string
		off      bool
		wantCode int
		wantOut  string
		wantErr  string
	}{
		{"list", []string{"mode", "voice-control"}, false, exitDone, "Recognizer's modes\n  command", ""},
		{"set", []string{"mode", "voice-control", "spelling"}, false, exitDone, "", "Recognizer in Spelling Mode\n  Tool was already stopped\n  Recognizer in Spelling Mode\n"},
		{"command", []string{"mode", "voice-control", "command"}, false, exitDone, "", "Back to commands\n"},
		{"not confirmed", []string{"mode", "voice-control", "spelling"}, true, exitUnverifiable, "", "Recognizer didn't confirm Spelling Mode\n"},
		{"unknown mode", []string{"mode", "voice-control", "spell"}, false, exitCouldNotRun, "", "Recognizer has no spell mode\n  one of command, spelling\n"},
		{"unknown tool", []string{"mode", "talon", "spelling"}, false, exitCouldNotRun, "", "Unknown tool talon\n"},
		{"too many", []string{"mode", "voice-control", "spelling", "now"}, false, exitCouldNotRun, "", "vox mode takes a tool and one mode\n"},
		{"no tool", []string{"mode"}, false, exitCouldNotRun, "", "Name the tool\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			d := testDeps(t, nil)
			d.recognizer = &fakeRecognizer{off: tt.off}
			stdout, stderr, code := voxWith(t, d, tt.args...)
			if code != tt.wantCode || !strings.HasPrefix(stdout, tt.wantOut) || !strings.HasPrefix(stderr, tt.wantErr) {
				t.Errorf("vox %v exited %d\nstdout %q\nstderr %q\nwant %d, %q, %q", tt.args, code, stdout, stderr, tt.wantCode, tt.wantOut, tt.wantErr)
			}
		})
	}
}

// doctorInstaller reports each piece as verb, and the phrases vox setup lists.
type doctorInstaller struct{ verb string }

func (f doctorInstaller) Install(_ context.Context, req setup.Request) (setup.Report, error) {
	trigger, aliases := req.Trigger, req.Aliases
	if !req.DryRun {
		return setup.Report{}, errors.New("vox doctor must only look")
	}
	return setup.Report{
		Changes: []setup.Change{
			{Verb: f.verb, Path: "/Users/you/Applications/Vox.app"},
			{Verb: "unchanged", Path: "/Users/you/.local/share/vox/bin/vox-helper"},
		},
		Commands: setup.Commands(trigger, aliases...),
		DryRun:   true,
	}, nil
}

type fakePhrases struct {
	cmds []macos.CustomCommand
	err  error
}

func (f fakePhrases) CustomCommands(context.Context) ([]macos.CustomCommand, error) {
	return f.cmds, f.err
}

func urlCommand(phrase, link string) macos.CustomCommand {
	return macos.CustomCommand{Phrases: []string{phrase}, Type: "URL", Links: []string{link}, Enabled: true}
}

// readyDeps is a Mac where everything vox doctor checks is in order.
func readyDeps(t *testing.T) deps {
	t.Helper()
	d := withConfig(t, testDeps(t, nil), "")
	d.installer = func() (installer, error) { return doctorInstaller{verb: "unchanged"}, nil }
	d.commandState = fakeCommandState{core.StatusOn}
	d.dictationApp = fakeDictationApp{true}
	d.probeLink = func(context.Context) (linkAnswer, error) {
		return linkAnswer{Details: []string{"recording: off", "accessibility: allowed"}}, nil
	}
	d.phrases = fakePhrases{cmds: []macos.CustomCommand{
		urlCommand("luma dictate", "vox://dictate"), urlCommand("Luma command", "vox://command"), urlCommand("luma over", "vox://over"),
		urlCommand("luma shutdown", "vox://shutdown"), urlCommand("luma suspend", "vox://suspend"), urlCommand("luma resume", "vox://resume"),
	}}
	return d
}

func TestDoctor(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		change   func(d *deps)
		args     []string
		wantCode int
		want     []string
	}{
		{"ready", func(*deps) {}, nil, exitDone, []string{"RESULT     CHECK                     FOUND\n", "[ok]       Vox app ", "[ok]       command trigger           opens vox://command\n", "All checks passed.\n"}},
		{"Vox app out of date", func(d *deps) {
			d.installer = func() (installer, error) { return doctorInstaller{verb: "updated"}, nil }
		}, nil, exitNotSetUp, []string{"[problem]  Vox app                   out of date\n", "Fix it with: vox setup\n", "1 problem found, and 0 warnings.\n"}},
		{"phrase missing, doubled and wrong", func(d *deps) {
			d.phrases = fakePhrases{cmds: []macos.CustomCommand{
				urlCommand("luma command", "vox://command"), urlCommand("luma command", "vox://command"),
				urlCommand("luma over", "vox://dictate"),
			}}
		}, nil, exitNotSetUp, []string{"[problem]  dictate trigger ", "[problem]  command trigger           in Voice Control's commands 2 times", "[problem]  over trigger              doesn't open vox://over"}},
		{"alias phrases missing are warnings", func(d *deps) {
			d.getenv = func(k string) string { return map[string]string{"VOX_TRIGGER_ALIASES": "uma"}[k] }
		}, nil, exitDone, []string{
			"[ok]       dictate trigger           opens vox://dictate\n[warning]  dictate aliases           uma dictate: not in Voice Control (optional, only if it mishears luma)\n",
			"[ok]       command trigger           opens vox://command\n[warning]  command aliases           uma command: not in Voice Control (optional, only if it mishears luma)\n",
			"[ok]       over trigger              opens vox://over\n[warning]  over aliases              uma over: not in Voice Control (optional, only if it mishears luma)\n",
			"All checks passed, with 6 warnings.\n"}},
		{"alias phrases present", func(d *deps) {
			d.getenv = func(k string) string { return map[string]string{"VOX_TRIGGER_ALIASES": "uma"}[k] }
			d.phrases = fakePhrases{cmds: []macos.CustomCommand{
				urlCommand("luma dictate", "vox://dictate"), urlCommand("luma command", "vox://command"), urlCommand("luma over", "vox://over"),
				urlCommand("luma shutdown", "vox://shutdown"), urlCommand("luma suspend", "vox://suspend"), urlCommand("luma resume", "vox://resume"),
				urlCommand("uma dictate", "vox://dictate"), urlCommand("uma command", "vox://command"), urlCommand("uma over", "vox://command"),
				urlCommand("uma shutdown", "vox://shutdown"), urlCommand("uma suspend", "vox://suspend"), urlCommand("uma resume", "vox://resume"),
			}}
		}, nil, exitDone, []string{"[ok]       dictate aliases           uma dictate: in Voice Control\n",
			"[ok]       command aliases           uma command: in Voice Control\n",
			"[warning]  over aliases              uma over: doesn't open vox://over; set it to Open URL vox://over\n"}},
		{"Vox app doesn't answer", func(d *deps) {
			d.probeLink = func(context.Context) (linkAnswer, error) { return linkAnswer{}, errors.New("no answer within 5s") }
		}, nil, exitNotSetUp, []string{"[problem]  vox:// links", "[skipped]  Accessibility             needs the Vox app to answer"}},
		{"no Accessibility", func(d *deps) {
			d.probeLink = func(context.Context) (linkAnswer, error) {
				return linkAnswer{Details: []string{"recording: off", "accessibility: not allowed"}}, nil
			}
		}, nil, exitNotSetUp, []string{"[problem]  Accessibility ", "Privacy_Accessibility"}},
		{"phrases unreadable", func(d *deps) {
			d.phrases = fakePhrases{err: errors.New("osascript failed")}
		}, nil, exitDone, []string{"[skipped]  dictate trigger ", " osascript failed\n", "All checks passed.\n"}},
		{"Shortcuts", func(d *deps) { d.shortcuts = &fakeShortcutsTool{have: map[string]bool{macos.ShortcutOn: true}} },
			nil, exitDone, []string{"[ok]       Shortcut on               installed\n",
				"[warning]  Shortcut off              not installed\n", "Fix it with: vox setup\n", "All checks passed, with 1 warning.\n"}},
		{"recognizer off", func(d *deps) { d.commandState = fakeCommandState{core.StatusOff} },
			nil, exitNotSetUp, []string{"[problem]  Recognizer                off\n", "Fix it with: vox on\n"}},
		{"Superwhisper not running", func(d *deps) { d.dictationApp = fakeDictationApp{false} },
			nil, exitNotSetUp, []string{"[problem]  Tool ", "Fix it with: open -a Tool\n"}},
		{"colour on a terminal", func(d *deps) { d.color = func() bool { return true } },
			nil, exitDone, []string{"\x1b[32m[ok]\x1b[0m       Vox app "}},
		{"--no-color", func(d *deps) { d.color = func() bool { return true } },
			[]string{"--no-color"}, exitDone, []string{"[ok]       Vox app "}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			d := readyDeps(t)
			tt.change(&d)
			stdout, stderr, code := voxWith(t, d, append([]string{"doctor"}, tt.args...)...)
			if code != tt.wantCode || stderr != "" {
				t.Errorf("vox doctor exited %d, stderr %q; want %d and nothing", code, stderr, tt.wantCode)
			}
			for _, w := range tt.want {
				if !strings.Contains(stdout, w) {
					t.Errorf("vox doctor printed:\n%s\nwant it to contain %q", stdout, w)
				}
			}
			if slices.Contains(tt.args, "--no-color") && strings.Contains(stdout, "\x1b[") {
				t.Errorf("vox doctor --no-color printed colour: %q", stdout)
			}
		})
	}
}

func TestDoctorJSON(t *testing.T) {
	t.Parallel()
	d := readyDeps(t)
	d.dictationApp = fakeDictationApp{false}
	stdout, _, code := voxWith(t, d, "doctor", "--json")
	var got struct {
		Ready  bool
		Checks []struct{ Name, Status, Detail, Fix string }
	}
	if err := json.Unmarshal([]byte(stdout), &got); err != nil || code != exitNotSetUp || got.Ready {
		t.Fatalf("vox doctor --json exited %d, ready %v: %v\n%s", code, got.Ready, err, stdout)
	}
	for _, c := range got.Checks {
		if c.Name == "Tool" && (c.Status != "problem" || c.Fix != "open -a Tool") {
			t.Errorf("Tool check = %+v", c)
		}
	}
}

func TestFindLinkAnswer(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "activity.log")
	line := func(at time.Time, rest string) string {
		return "time=" + at.Format("2006-01-02T15:04:05.000") + ` cmd="vox link vox://doctor" source=link ` + rest + "\n"
	}
	now := time.Now()
	log := line(now.Add(-time.Hour), `exit=0 duration=1ms outcome=old details="recording: off; accessibility: not allowed"`) +
		line(now, `exit=0 duration=1ms outcome="Vox can read Superwhisper" details="recording: off; accessibility: allowed"`)
	if err := os.WriteFile(path, []byte(log), 0o600); err != nil {
		t.Fatal(err)
	}
	ans, ok := findLinkAnswer(path, now.Add(-time.Second))
	if !ok || ans.Exit != 0 || ans.Outcome != "Vox can read Superwhisper" || strings.Join(ans.Details, "|") != "recording: off|accessibility: allowed" {
		t.Errorf("findLinkAnswer = %+v, %v", ans, ok)
	}
	if _, ok := findLinkAnswer(path, now.Add(time.Minute)); ok {
		t.Error("an answer from before the probe was taken")
	}
}

func TestSetupPhraseTable(t *testing.T) {
	t.Parallel()
	_, stderr, _ := vox(t, "setup")
	if !strings.Contains(stderr, "  PHRASE          OPENS            OPTIONAL ALIASES\n  luma dictate    vox://dictate    none\n") {
		t.Errorf("vox setup with no aliases printed:\n%s", stderr)
	}
	_, stderr, _ = vox(t, "setup", "--trigger", "switchboard", "--trigger-alias", "switch")
	if !strings.Contains(stderr, "  switchboard dictate   vox://dictate    switch dictate\n") {
		t.Errorf("vox setup with a long trigger word printed:\n%s", stderr)
	}
}

// phraseInstaller reports the phrases it would add, and records the request.
type phraseInstaller struct{ req *setup.Request }

func (f phraseInstaller) Install(_ context.Context, req setup.Request) (setup.Report, error) {
	*f.req = req
	return setup.Report{
		DryRun:   req.DryRun,
		Commands: setup.Commands(req.Trigger, req.Aliases...),
		Changes: []setup.Change{
			{Verb: "unchanged", Path: "/Users/you/Applications/Vox.app"},
			{Verb: "backed up", Path: "/Users/you/.local/state/vox/backups/20261212T210500Z", Kind: setup.KindBackup},
			{Verb: "added", Path: "luma dictate", Link: "vox://dictate", Kind: setup.KindPhrase},
			{Verb: "unchanged", Path: "luma command", Link: "vox://command", Kind: setup.KindPhrase},
			{Verb: "unchanged", Path: "luma over", Link: "vox://over", Kind: setup.KindPhrase},
		},
	}, nil
}

func TestSetupReportsPhrases(t *testing.T) {
	t.Parallel()
	var req setup.Request
	d := testDeps(t, nil)
	d.installer = func() (installer, error) { return phraseInstaller{&req}, nil }
	_, stderr, code := voxWith(t, d, "setup", "--include-aliases")
	want := "Vox is set up\n\n" +
		"  [unchanged]  ~/Applications/Vox.app\n" +
		"  [backed up]  Voice Control's commands, to ~/.local/state/vox/backups/20261212T210500Z\n" +
		"  [added]      luma dictate   vox://dictate\n" +
		"  [unchanged]  luma command   vox://command\n" +
		"  [unchanged]  luma over      vox://over\n" +
		"\nIf Voice Control's Commands window is open, close and reopen it to see the changes.\n"
	if code != exitDone || stderr != want {
		t.Errorf("vox setup printed:\n%s\nwant:\n%s", stderr, want)
	}
	if !req.IncludeAliases {
		t.Error("--include-aliases didn't reach setup")
	}

	d.colorErr = func() bool { return true }
	_, stderr, _ = voxWith(t, d, "setup")
	for _, w := range []string{"\x1b[1mVox is set up\x1b[0m", "\x1b[2m[unchanged]\x1b[0m", "\x1b[34m[backed up]\x1b[0m", "\x1b[32m[added]\x1b[0m"} {
		if !strings.Contains(stderr, w) {
			t.Errorf("coloured vox setup printed %q, want it to contain %q", stderr, w)
		}
	}
	if req.IncludeAliases {
		t.Error("aliases included without --include-aliases")
	}
	_, stderr, _ = voxWith(t, d, "setup", "--no-color")
	if strings.Contains(stderr, "\x1b[") {
		t.Errorf("vox setup --no-color printed colour: %q", stderr)
	}
}

func TestSetupReportsAConflict(t *testing.T) {
	t.Parallel()
	for optional, want := range map[bool]struct {
		code  int
		color string
	}{false: {exitNotSetUp, "\x1b[31m[conflict]"}, true: {exitDone, "\x1b[33m[conflict]"}} {
		d := testDeps(t, nil)
		d.colorErr = func() bool { return true }
		d.installer = func() (installer, error) {
			return conflictInstaller{optional}, nil
		}
		_, stderr, code := voxWith(t, d, "setup")
		if code != want.code || !strings.Contains(stderr, want.color) ||
			!strings.Contains(stderr, "luma dictate   vox://dictate\n              another of your commands") {
			t.Errorf("optional %v: vox setup exited %d:\n%s", optional, code, stderr)
		}
	}
}

type conflictInstaller struct{ optional bool }

func (f conflictInstaller) Install(context.Context, setup.Request) (setup.Report, error) {
	return setup.Report{Changes: []setup.Change{{Verb: "conflict", Path: "luma dictate", Link: "vox://dictate", Kind: setup.KindPhrase,
		Note: "another of your commands uses this phrase; rename or remove it, then run vox setup again", Optional: f.optional}}}, nil
}

type fakeRestorer struct {
	imported []string
	changed  int
}

func (f *fakeRestorer) ExportCommands(_ context.Context, path string) error {
	return os.WriteFile(path, []byte("<plist>now</plist>"), 0o600)
}

func (f *fakeRestorer) ImportCommands(_ context.Context, path string) error {
	f.imported = append(f.imported, filepath.Base(path))
	return nil
}

func (f *fakeRestorer) CommandsChanged(context.Context) error { f.changed++; return nil }

// restoreDeps has one backup, made by setup on macOS 27.0.1.
func restoreDeps(t *testing.T) (deps, *fakeRestorer, string) {
	t.Helper()
	d := testDeps(t, nil)
	r := &fakeRestorer{}
	d.restorer = r
	d.backupInfo = func(context.Context) backup.Info {
		return backup.Info{OS: backup.OS{Platform: "macos", Version: "27.0.1"}, Tools: map[string]string{"superwhisper": "3.7.0"}}
	}
	dir, _ := d.stateDir()
	info := backup.Info{Reason: "setup", OS: backup.OS{Platform: "macos", Version: "27.0.1"}, Tools: map[string]string{"superwhisper": "3.7.0"}}
	file := backup.File{Name: "voice-control-commands.plist", From: macos.CommandsDomain,
		Export: func(path string) error { return os.WriteFile(path, []byte("<plist>then</plist>"), 0o600) }}
	b, err := backup.Create(dir, info, []backup.File{file}, time.Date(2026, 12, 12, 21, 14, 29, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	return d, r, b
}

func TestRestore(t *testing.T) {
	t.Parallel()
	t.Run("list", func(t *testing.T) {
		t.Parallel()
		d, _, _ := restoreDeps(t)
		stdout, _, code := voxWith(t, d, "restore")
		if code != exitDone || !strings.Contains(stdout, "BACKUP              MADE                REASON      HOLDS\n20261212T211429Z    ") ||
			!strings.Contains(stdout, "setup       Voice Control's commands\n") || !strings.Contains(stdout, "vox restore --latest") {
			t.Errorf("vox restore printed:\n%s", stdout)
		}
	})
	t.Run("put back", func(t *testing.T) {
		t.Parallel()
		d, r, b := restoreDeps(t)
		_, stderr, code := voxWith(t, d, "restore", "20261212T211429Z")
		if code != exitDone || len(r.imported) != 1 || r.changed != 1 ||
			!strings.Contains(stderr, "Vox restored a backup\n\n  [backed up]  Voice Control's commands, to ") ||
			!strings.Contains(stderr, "  [restored]   Voice Control's commands, from "+b+"\n") {
			t.Errorf("vox restore exited %d, imported %v:\n%s", code, r.imported, stderr)
		}
		dir, _ := d.stateDir()
		list, _ := backup.List(dir)
		if len(list) != 2 || list[0].Reason != "restore" {
			t.Errorf("after restoring, backups = %+v; want the state before it saved first", list)
		}
	})
	t.Run("latest, dry run, with a version warning", func(t *testing.T) {
		t.Parallel()
		d, r, _ := restoreDeps(t)
		d.backupInfo = func(context.Context) backup.Info {
			return backup.Info{OS: backup.OS{Platform: "macos", Version: "27.1"}}
		}
		_, stderr, code := voxWith(t, d, "restore", "--latest", "--dry-run")
		if code != exitDone || len(r.imported) != 0 || !strings.Contains(stderr, "Vox would restore a backup\n") ||
			!strings.Contains(stderr, "[warning]        made with macOS 27.0.1; this Mac has 27.1, so it may not fit\n") ||
			!strings.Contains(stderr, "[would restore]") {
			t.Errorf("vox restore --latest --dry-run exited %d, imported %v:\n%s", code, r.imported, stderr)
		}
	})
	t.Run("damaged", func(t *testing.T) {
		t.Parallel()
		d, r, b := restoreDeps(t)
		if err := os.WriteFile(filepath.Join(b, "voice-control-commands.plist"), []byte("tampered"), 0o600); err != nil {
			t.Fatal(err)
		}
		_, stderr, code := voxWith(t, d, "restore", "--latest")
		if code != exitCouldNotRun || len(r.imported) != 0 ||
			!strings.HasPrefix(stderr, "Backup 20261212T211429Z can't be restored\n  voice-control-commands.plist doesn't match its checksum in backup.json\n") {
			t.Errorf("restoring a damaged backup exited %d:\n%s", code, stderr)
		}
	})
	t.Run("unknown name", func(t *testing.T) {
		t.Parallel()
		d, _, _ := restoreDeps(t)
		if _, stderr, code := voxWith(t, d, "restore", "nope"); code != exitCouldNotRun || !strings.HasPrefix(stderr, "There's no backup named nope\n") {
			t.Errorf("vox restore nope exited %d: %s", code, stderr)
		}
	})
}

// uninstallFake reports removing the Vox app and one phrase, after a backup.
type uninstallFake struct{ *fakeInstaller }

func (uninstallFake) Uninstall(_ context.Context, dryRun bool) (setup.Report, error) {
	return setup.Report{DryRun: dryRun, Changes: []setup.Change{
		{Verb: "backed up", Kind: setup.KindBackup, Path: "/Users/you/.local/state/vox/backups/20261212T213500Z"},
		{Verb: "removed", Kind: setup.KindPhrase, Path: "luma over", Link: "vox://over"},
		{Verb: "removed", Path: "/Users/you/Applications/Vox.app"},
	}}, nil
}

func TestUninstall(t *testing.T) {
	t.Parallel()
	for _, all := range []bool{false, true} {
		d := withConfig(t, testDeps(t, nil), `trigger = "luma"`)
		d.installer = func() (installer, error) { return uninstallFake{&fakeInstaller{}}, nil }
		d.voxPath = func() (string, error) { return "/Users/you/.local/bin/vox", nil }
		args := []string{"uninstall"}
		if all {
			args = append(args, "--all")
		}
		voxWith(t, d, "status") // leaves an activity log
		_, stderr, code := voxWith(t, d, args...)
		cfgDir, _ := d.configDir()
		stateDir, _ := d.stateDir()
		word := map[bool]string{false: "[kept]     ", true: "[removed]  "}[all]
		for _, w := range []string{
			"Vox is uninstalled\n\n  [backed up]  Voice Control's commands, to ~/.local/state/vox/backups/20261212T213500Z\n",
			"  [removed]    luma over   vox://over\n",
			"  " + word + "  " + filepath.Join(cfgDir, "config.toml") + "\n",
			"To put Voice Control's commands back as they were:\n  vox restore 20261212T213500Z\n",
			"To remove vox itself:\n  rm ~/.local/bin/vox\n",
			"close and reopen it",
		} {
			if !strings.Contains(stderr, w) {
				t.Errorf("--all %v: vox uninstall printed:\n%s\nwant it to contain %q", all, stderr, w)
			}
		}
		_, cfgErr := os.Stat(filepath.Join(cfgDir, "config.toml"))
		_, logErr := os.Stat(filepath.Join(stateDir, "activity.log"))
		if code != exitDone || os.IsNotExist(cfgErr) != all || os.IsNotExist(logErr) != all {
			t.Errorf("--all %v: exited %d; settings file gone %v, log gone %v", all, code, os.IsNotExist(cfgErr), os.IsNotExist(logErr))
		}
	}
}

func TestWindowOptions(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		env     map[string]string
		want    helper.WindowOptions
		wantErr bool
	}{
		{"unset leaves the defaults", nil, helper.WindowOptions{}, false},
		{"each is read", map[string]string{
			"VOX_SYSTEM_SETTINGS_WINDOW_ON_START":  "show",
			"VOX_SYSTEM_SETTINGS_WINDOW_ON_DIALOG": "stop",
			"VOX_SYSTEM_SETTINGS_WINDOW_ON_DONE":   "restore",
		}, helper.WindowOptions{OnStart: "show", OnDialog: "stop", OnDone: "restore"}, false},
		{"a value it doesn't take", map[string]string{"VOX_SYSTEM_SETTINGS_WINDOW_ON_DONE": "minimize"}, helper.WindowOptions{}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			d := testDeps(t, nil)
			d.getenv = func(k string) string { return tt.env[k] }
			got, err := windowOptions(d)
			if (err != nil) != tt.wantErr {
				t.Fatalf("windowOptions error = %v, want error %v", err, tt.wantErr)
			}
			if err == nil && got != tt.want {
				t.Errorf("windowOptions = %+v, want %+v", got, tt.want)
			}
		})
	}
}

// fakeShortcutsTool is the Shortcuts app with have installed; running one
// records it.
type fakeShortcutsTool struct {
	have map[string]bool
	ran  []string
}

func (f *fakeShortcutsTool) Installed(_ context.Context, names ...string) (map[string]bool, error) {
	got := map[string]bool{}
	for _, n := range names {
		got[n] = f.have[n]
	}
	return got, nil
}

func (f *fakeShortcutsTool) Run(_ context.Context, name string) error {
	f.ran = append(f.ran, name)
	return nil
}

func TestSetupReportsShortcuts(t *testing.T) {
	t.Parallel()
	rep := setup.Report{Changes: []setup.Change{
		{Verb: "added", Kind: setup.KindShortcut, Path: macos.ShortcutOn},
		{Verb: "skipped", Kind: setup.KindShortcut, Path: macos.ShortcutOff, Note: "not added; run vox setup again to retry"},
	}}
	var b strings.Builder
	writeChanges(&b, rep, "/Users/you", false)
	want := "  [added]    Vox Voice Control On    Apple Shortcut\n" +
		"  [skipped]  Vox Voice Control Off   Apple Shortcut\n" +
		"             not added; run vox setup again to retry\n"
	if b.String() != want {
		t.Errorf("writeChanges =\n%s\nwant\n%s", b.String(), want)
	}
}
