package macos

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/lumaworkshop/luma-vox/internal/core"
	"github.com/lumaworkshop/luma-vox/internal/helper"
	"github.com/lumaworkshop/luma-vox/internal/runner"
	"github.com/lumaworkshop/luma-vox/internal/runner/runnertest"
)

const enabledRead = "defaults read com.apple.Accessibility CommandAndControlEnabled"

// fakeRoutine records its calls and returns err.
type fakeRoutine struct {
	name  string
	err   error
	calls []bool
}

func (f *fakeRoutine) Name() string { return f.name }

func (f *fakeRoutine) Switch(_ context.Context, on bool) (string, error) {
	f.calls = append(f.calls, on)
	return "", f.err
}

// fakeRetrier is a fakeRoutine that saw first on its first try, and then
// on its second.
type fakeRetrier struct {
	fakeRoutine
	first, then string
	retries     int
}

func (f *fakeRetrier) Switch(ctx context.Context, on bool) (string, error) {
	_, err := f.fakeRoutine.Switch(ctx, on)
	return f.first, err
}

func (f *fakeRetrier) Retry(context.Context, bool) (string, error) {
	f.retries++
	return f.then, nil
}

func (f *fakeRetrier) RetryName() string { return "again" }

func TestSetEnabledRetries(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		readings []string
		want     string
		failures []string
	}{
		{"second try works", []string{"0", "0", "1"}, "window, again", nil},
		{"neither works", []string{"0", "0", "0"}, "", []string{
			"window: pressed, but Voice Control wasn't on within 0s",
			"window, again: the switch showed on, but Voice Control was off",
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			fake := &runnertest.Fake{}
			for _, r := range tt.readings {
				fake.OnOutput(enabledRead, r+"\n")
			}
			r := &fakeRetrier{fakeRoutine: fakeRoutine{name: "window"}, first: Pressed, then: Already}
			got, err := New(fake).SetEnabled(t.Context(), true, 0, []Routine{r})
			if got != tt.want || r.retries != 1 {
				t.Errorf("SetEnabled = %q after %d retries, want %q after 1", got, r.retries, tt.want)
			}
			var fail *SwitchError
			if tt.failures == nil {
				if err != nil {
					t.Fatalf("SetEnabled error = %v", err)
				}
				return
			}
			if !errors.As(err, &fail) {
				t.Fatalf("SetEnabled error = %v, want a SwitchError", err)
			}
			var msgs []string
			for _, f := range fail.Failures {
				msgs = append(msgs, f.Error())
			}
			if !slices.Equal(msgs, tt.failures) {
				t.Errorf("failures = %q, want %q", msgs, tt.failures)
			}
		})
	}
}

func TestSetEnabled(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		readings []string // what CommandAndControlEnabled reads, in turn
		errs     []error  // each routine's error
		want     string
		wantErr  error
		calls    []int // how many times each routine ran
	}{
		{"already on does nothing", []string{"1"}, []error{nil}, "", nil, []int{0}},
		{"first routine works", []string{"0", "1"}, []error{nil, nil}, "first", nil, []int{1, 0}},
		{"first fails, second works", []string{"0", "1"}, []error{errors.New("broken"), nil}, "second", nil, []int{1, 1}},
		{"first takes no effect, second works", []string{"0", "0", "1"}, []error{nil, nil}, "second", nil, []int{1, 1}},
		{"none works", []string{"0"}, []error{errors.New("broken"), ErrStopped}, "", core.ErrSwitchFailed, []int{1, 1}},
		{"no routines", []string{"0"}, nil, "", core.ErrNotSetUp, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			fake := &runnertest.Fake{}
			for _, r := range tt.readings {
				fake.OnOutput(enabledRead, r+"\n")
			}
			var routines []Routine
			var fakes []*fakeRoutine
			for i, err := range tt.errs {
				f := &fakeRoutine{name: []string{"first", "second"}[i], err: err}
				fakes = append(fakes, f)
				routines = append(routines, f)
			}
			// With no wait, each check after a routine reads exactly once.
			got, err := New(fake).SetEnabled(t.Context(), true, 0, routines)
			if !errors.Is(err, tt.wantErr) || (err != nil) != (tt.wantErr != nil) {
				t.Fatalf("SetEnabled error = %v, want %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("SetEnabled = %q, want %q", got, tt.want)
			}
			for i, f := range fakes {
				if len(f.calls) != tt.calls[i] {
					t.Errorf("routine %s ran %d times, want %d", f.name, len(f.calls), tt.calls[i])
				}
			}
		})
	}
}

// fakeHelper answers the system-settings-window routine.
type fakeHelper struct {
	out  string
	err  error
	on   bool
	opts helper.WindowOptions
}

func (f *fakeHelper) SettingsWindowVoiceControl(_ context.Context, on bool, o helper.WindowOptions) (string, error) {
	f.on, f.opts = on, o
	return f.out, f.err
}

func TestSettingsWindow(t *testing.T) {
	t.Parallel()
	opts := helper.WindowOptions{OnDialog: "stop"}
	for out, wantErr := range map[string]error{Pressed: nil, Already: nil, "stopped": ErrStopped} {
		h := &fakeHelper{out: out}
		saw, err := SettingsWindow{Helper: h, Options: opts}.Switch(t.Context(), true)
		if !errors.Is(err, wantErr) || (err != nil) != (wantErr != nil) {
			t.Errorf("Switch with %q error = %v, want %v", out, err, wantErr)
		}
		if err == nil && saw != out {
			t.Errorf("Switch with %q saw %q", out, saw)
		}
		if !h.on || h.opts != opts {
			t.Errorf("helper asked for on=%v with %+v, want on with %+v", h.on, h.opts, opts)
		}
	}
	h := &fakeHelper{out: Pressed}
	if _, err := (SettingsWindow{Helper: h, Options: opts}).Retry(t.Context(), true); err != nil || !h.opts.QuitFirst || h.opts.OnDialog != "stop" {
		t.Errorf("Retry asked with %+v, %v; want quit-first, keeping the options", h.opts, err)
	}
	h = &fakeHelper{err: helper.ErrNotAllowed}
	if _, err := (SettingsWindow{Helper: h}).Switch(t.Context(), false); !errors.Is(err, helper.ErrNotAllowed) {
		t.Errorf("Switch without permission error = %v, want ErrNotAllowed", err)
	}
}

func TestSetEnabledReportsEachRoutinesFailure(t *testing.T) {
	t.Parallel()
	fake := &runnertest.Fake{}
	fake.OnOutput(enabledRead, "1\n")
	routines := []Routine{
		&fakeRoutine{name: "first", err: helper.ErrNotAllowed},
		&fakeRoutine{name: "second", err: ErrStopped},
	}
	_, err := New(fake).SetEnabled(t.Context(), false, 0, routines)
	var fail *SwitchError
	if !errors.As(err, &fail) || len(fail.Failures) != 2 || fail.On {
		t.Fatalf("SetEnabled error = %v, want a SwitchError for off with two failures", err)
	}
	for _, want := range []error{core.ErrSwitchFailed, helper.ErrNotAllowed, ErrStopped} {
		if !errors.Is(err, want) {
			t.Errorf("SetEnabled error isn't %v", want)
		}
	}
}

func TestCommandsChangedPutsAnOnVoiceControlInCommandMode(t *testing.T) {
	t.Parallel()
	setMode := strings.Join([]string{"osascript", "-l", "JavaScript", "-e", setModeScript, "NoDictation", "1.5"}, " ")
	for _, on := range []string{"1", "0"} {
		fake := &runnertest.Fake{}
		fake.Fallback = func(line string) (runner.Result, error) {
			if strings.HasPrefix(line, "osascript -l JavaScript -e ObjC.import('Foundation');\n$.NSDistributedNotificationCenter") {
				return runner.Result{}, nil // the reload message
			}
			return runner.Result{}, errors.New("unexpected " + line)
		}
		fake.OnOutput(enabledRead, on+"\n")
		fake.OnOutput(setMode, "changed\n")
		v := &VoiceControl{run: fake, settle: time.Millisecond}
		if err := v.CommandsChanged(t.Context()); err != nil {
			t.Fatalf("CommandsChanged with Voice Control %s: %v", on, err)
		}
		if asked := slices.Contains(fake.Calls(), setMode); asked != (on == "1") {
			t.Errorf("with Voice Control %s, asked for Command Mode = %v", on, asked)
		}
	}
}

func TestListenForStart(t *testing.T) {
	t.Parallel()
	line := strings.Join([]string{"osascript", "-l", "JavaScript", "-e", waitModeChangedScript, "2"}, " ")
	for out, want := range map[string]bool{"changed\n": true, "no-reply\n": false} {
		fake := &runnertest.Fake{}
		fake.OnOutput(line, out)
		if got := New(fake).ListenForStart(t.Context(), 2*time.Second)(); got != want {
			t.Errorf("ListenForStart with %q = %v, want %v", out, got, want)
		}
	}
}
