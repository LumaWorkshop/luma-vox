package cli

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/lumaworkshop/luma-vox/internal/connectors/native/macos"
	"github.com/lumaworkshop/luma-vox/internal/core"
	"github.com/lumaworkshop/luma-vox/internal/helper"
)

// fakeEnabler is a command recognizer that is on or off, switched by the
// first routine unless failures say otherwise.
type fakeEnabler struct {
	on       bool
	failures []error // when set, every switch fails with these
	asked    []bool
}

func (f *fakeEnabler) ListenForStart(context.Context, time.Duration) func() bool {
	return func() bool { return true }
}

func (f *fakeEnabler) SetEnabled(_ context.Context, on bool, _ time.Duration, rs []macos.Routine) (string, error) {
	f.asked = append(f.asked, on)
	if f.on == on {
		return "", nil
	}
	if f.failures != nil {
		return "", &macos.SwitchError{On: on, Failures: f.failures}
	}
	f.on = on
	return rs[0].Name(), nil
}

// fakeProcess is a dictation tool's app that starts and quits when asked.
type fakeProcess struct{ running bool }

func (f *fakeProcess) Running(context.Context) (bool, error) { return f.running, nil }
func (f *fakeProcess) Launch(context.Context) error          { f.running = true; return nil }
func (f *fakeProcess) Quit(context.Context) error            { f.running = false; return nil }

func TestOnAndOff(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		enabler  *fakeEnabler
		app      *fakeProcess
		args     []string
		wantCode int
		want     string // stderr
	}{
		{"on", &fakeEnabler{}, &fakeProcess{}, []string{"on"}, exitDone, "Vox on\n"},
		{
			"on verbose", &fakeEnabler{}, &fakeProcess{}, []string{"on", "-v"}, exitDone,
			"Vox on\n  Tool started\n  Recognizer turned on, with system-settings-window\n  Recognizer in Command Mode\n",
		},
		{
			"on again", &fakeEnabler{on: true}, &fakeProcess{running: true}, []string{"on", "--verbose"}, exitDone,
			"Vox on\n  Tool was already running\n  Recognizer was already on\n  Recognizer in Command Mode\n",
		},
		{"off", &fakeEnabler{on: true}, &fakeProcess{running: true}, []string{"off"}, exitDone, "Vox off; turn it back on with: vox on\n"},
		{
			"off verbose", &fakeEnabler{on: true}, &fakeProcess{running: true}, []string{"off", "-v"}, exitDone,
			"Vox off\n  Tool quit\n  Recognizer turned off, with system-settings-window\n  Nothing is listening; turn Vox back on with: vox on\n",
		},
		{
			"off fails", &fakeEnabler{on: true, failures: []error{macos.ErrStopped}}, &fakeProcess{running: true}, []string{"off"}, exitFailed,
			"Recognizer wasn't turned off\n  stopped\n  Tool quit\n  Recognizer is still on\n",
		},
		{
			"on without permission", &fakeEnabler{failures: []error{helper.ErrNotAllowed}}, &fakeProcess{running: true}, []string{"on"}, exitNotSetUp,
			"Recognizer wasn't turned on\n  not allowed\n  Tool was already running\n  Recognizer is still off\n\nCheck Vox's permissions with:\n  vox doctor\n",
		},
		{
			"on, the Vox app not answering", &fakeEnabler{failures: []error{fmt.Errorf("system-settings-window: %w", noAnswerError{35 * time.Second})}},
			&fakeProcess{running: true}, []string{"on"}, exitNotSetUp,
			"Recognizer wasn't turned on\n  system-settings-window: the Vox app didn't answer within 35s\n  Tool was already running\n  Recognizer is still off\n\nCheck that it's installed with:\n  vox doctor\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			d := testDeps(t, nil)
			d.helper = fakeHelper{}
			d.enabler, d.dictationProcess = tt.enabler, tt.app
			_, stderr, code := voxWith(t, d, tt.args...)
			if code != tt.wantCode {
				t.Errorf("vox %v exited %d, want %d", tt.args, code, tt.wantCode)
			}
			if stderr != tt.want {
				t.Errorf("vox %v stderr = %q, want %q", tt.args, stderr, tt.want)
			}
		})
	}
}

func TestOffStopsDictationFirst(t *testing.T) {
	t.Parallel()
	d := testDeps(t, &fakeDictation{status: core.StatusOn})
	d.helper = fakeHelper{}
	app := &fakeProcess{running: true}
	d.enabler, d.dictationProcess = &fakeEnabler{on: true}, app
	_, stderr, code := voxWith(t, d, "off", "-v")
	want := "Vox off\n  Tool stopped\n  Recognizer in Command Mode\n  Tool quit\n" +
		"  Recognizer turned off, with system-settings-window\n  Nothing is listening; turn Vox back on with: vox on\n"
	if code != exitDone || stderr != want {
		t.Errorf("vox off while dictating = %d, %q; want %d, %q", code, stderr, exitDone, want)
	}
}

func TestOnWhenTheRecognizerNeverConfirmsCommandMode(t *testing.T) {
	t.Parallel()
	d := testDeps(t, nil)
	d.helper = fakeHelper{}
	d.recognizer = &fakeRecognizer{off: true}
	d.enabler, d.dictationProcess = &fakeEnabler{}, &fakeProcess{}
	if _, _, code := voxWith(t, d, "on"); code != exitUnverifiable {
		t.Errorf("vox on exited %d, want %d", code, exitUnverifiable)
	}
}

func TestOffLinkRunsOff(t *testing.T) {
	t.Parallel()
	d := testDeps(t, nil)
	d.helper = fakeHelper{}
	d.enabler, d.dictationProcess = &fakeEnabler{on: true}, &fakeProcess{running: true}
	_, stderr, code := voxWith(t, d, "link", "vox://off")
	if code != exitDone || stderr != "Vox off; turn it back on with: vox on\n" {
		t.Errorf("vox link vox://off = %d, %q; want vox off", code, stderr)
	}
}

func TestRoutineFlag(t *testing.T) {
	t.Parallel()
	d := testDeps(t, nil)
	d.helper = fakeHelper{}
	sc := &fakeShortcutsTool{}
	d.shortcuts = sc
	d.enabler, d.dictationProcess = &fakeEnabler{on: true}, &fakeProcess{running: true}
	_, stderr, code := voxWith(t, d, "off", "--routine", "shortcuts", "-v")
	if code != exitDone || !strings.Contains(stderr, "Recognizer turned off, with shortcuts\n") {
		t.Errorf("vox off --routine shortcuts = %d, %q; want it switched with shortcuts", code, stderr)
	}
	if _, stderr, code := voxWith(t, d, "on", "--routine", "telepathy"); code != exitCouldNotRun || !strings.Contains(stderr, "--routine isn't system-settings-window or shortcuts") {
		t.Errorf("vox on --routine telepathy = %d, %q; want it refused", code, stderr)
	}
}

func TestOnSaysWhenTheRecognizerIsAsleep(t *testing.T) {
	t.Parallel()
	d := testDeps(t, nil)
	d.helper = fakeHelper{}
	d.enabler, d.dictationProcess = &fakeEnabler{on: true}, &fakeProcess{running: true}
	d.commandState = fakeCommandState{core.StatusAsleep}
	if _, stderr, code := voxWith(t, d, "on"); code != exitDone || stderr != "Vox on, but Recognizer is asleep; say \"Wake up\" to wake it\n" {
		t.Errorf("vox on while asleep = %d, %q", code, stderr)
	}
}
