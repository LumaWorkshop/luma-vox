package core_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/lumaworkshop/luma-vox/internal/core"
)

// fakeTool is a dictation tool whose readings are scripted. Each reading is
// taken in turn; the last one repeats.
type fakeTool struct {
	readings []core.Status
	startErr error
	calls    []string
}

func (f *fakeTool) Name() string { return "Tool" }

func (f *fakeTool) Start(context.Context) error {
	f.calls = append(f.calls, "start")
	return f.startErr
}

func (f *fakeTool) Stop(context.Context) error {
	f.calls = append(f.calls, "stop")
	return nil
}

func (f *fakeTool) Recording(context.Context) (core.Status, error) {
	r := f.readings[0]
	if len(f.readings) > 1 {
		f.readings = f.readings[1:]
	}
	return r, nil
}

var quick = core.Await{Timeout: 50 * time.Millisecond, Interval: time.Millisecond}

// fakeRecognizer confirms Command Mode unless told it is off.
type fakeRecognizer struct {
	off   bool
	asked int
	mode  string // the last mode set
}

func (f *fakeRecognizer) Name() string { return "Recognizer" }

func (f *fakeRecognizer) CommandMode(ctx context.Context, wait time.Duration) (bool, error) {
	return f.SetMode(ctx, "command", wait)
}

func (f *fakeRecognizer) Modes() []core.RecognizerMode {
	return []core.RecognizerMode{{Name: "command", Title: "Command Mode"}, {Name: "spelling", Title: "Spelling Mode"}}
}

func (f *fakeRecognizer) SetMode(_ context.Context, name string, _ time.Duration) (bool, error) {
	f.asked++
	f.mode = name
	return !f.off, nil
}

func TestDictate(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name      string
		readings  []core.Status
		wantCalls []string
		wantHead  string
		wantErr   error
	}{
		{"starts and sees it record", []core.Status{core.StatusOff, core.StatusOff, core.StatusOn}, []string{"start"}, "Dictating", nil},
		{"already recording does nothing", []core.Status{core.StatusOn}, nil, "Dictating", nil},
		{"never starts", []core.Status{core.StatusOff}, []string{"start"}, "", core.ErrSwitchFailed},
		{"can't tell", []core.Status{core.StatusOff, core.StatusUnknown}, []string{"start"}, "", core.ErrUnverifiable},
		{"unknown at first still starts", []core.Status{core.StatusUnknown, core.StatusOn}, []string{"start"}, "Dictating", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			tool := &fakeTool{readings: tt.readings}
			rep, err := core.Dictate(t.Context(), tool, quick)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Dictate error = %v, want %v", err, tt.wantErr)
			}
			if rep.Heading != tt.wantHead {
				t.Errorf("Dictate heading = %q, want %q", rep.Heading, tt.wantHead)
			}
			if !slices.Equal(tool.calls, tt.wantCalls) {
				t.Errorf("Dictate calls = %v, want %v", tool.calls, tt.wantCalls)
			}
		})
	}
}

func TestCommand(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name        string
		readings    []core.Status
		recOff      bool
		wantCalls   []string
		wantAsked   int
		wantDetails []string
		wantErr     error
	}{
		{"stops and sees it stop", []core.Status{core.StatusOn, core.StatusOff}, false, []string{"stop"}, 1,
			[]string{"Tool stopped", "Recognizer in Command Mode"}, nil},
		{"already stopped still sets Command Mode", []core.Status{core.StatusOff}, false, nil, 1,
			[]string{"Tool was already stopped", "Recognizer in Command Mode"}, nil},
		{"never stops leaves the recognizer alone", []core.Status{core.StatusOn}, false, []string{"stop"}, 0, nil, core.ErrSwitchFailed},
		{"recognizer doesn't answer", []core.Status{core.StatusOff}, true, nil, 1, nil, core.ErrUnverifiable},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			tool := &fakeTool{readings: tt.readings}
			rec := &fakeRecognizer{off: tt.recOff}
			rep, err := core.Command(t.Context(), tool, rec, quick, nil)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Command error = %v, want %v", err, tt.wantErr)
			}
			if !slices.Equal(tool.calls, tt.wantCalls) {
				t.Errorf("Command calls = %v, want %v", tool.calls, tt.wantCalls)
			}
			if rec.asked != tt.wantAsked {
				t.Errorf("Command asked the recognizer %d times, want %d", rec.asked, tt.wantAsked)
			}
			if !slices.Equal(rep.Details, tt.wantDetails) {
				t.Errorf("Command details = %q, want %q", rep.Details, tt.wantDetails)
			}
		})
	}
}

func TestDictateReturnsTheToolsError(t *testing.T) {
	t.Parallel()
	tool := &fakeTool{readings: []core.Status{core.StatusOff}, startErr: core.ErrNotSetUp}
	if _, err := core.Dictate(t.Context(), tool, quick); !errors.Is(err, core.ErrNotSetUp) {
		t.Errorf("Dictate error = %v, want ErrNotSetUp", err)
	}
}

func TestCommandDeliversBeforeReturningToCommands(t *testing.T) {
	t.Parallel()
	var order []string
	rec := &fakeRecognizer{}
	deliver := func(context.Context) (string, error) {
		order = append(order, fmt.Sprintf("deliver after %d asks", rec.asked))
		return "pasted 5 characters", nil
	}
	tool := &fakeTool{readings: []core.Status{core.StatusOn, core.StatusOff}}
	rep, err := core.Command(t.Context(), tool, rec, quick, deliver)
	if err != nil {
		t.Fatalf("Command error = %v", err)
	}
	if want := []string{"Tool stopped", "pasted 5 characters", "Recognizer in Command Mode"}; !slices.Equal(rep.Details, want) {
		t.Errorf("details = %q, want %q", rep.Details, want)
	}
	if want := []string{"deliver after 0 asks"}; !slices.Equal(order, want) {
		t.Errorf("order = %q, want delivery before Command Mode", order)
	}
}

func TestCommandStillReturnsToCommandsWhenDeliveringFails(t *testing.T) {
	t.Parallel()
	rec := &fakeRecognizer{}
	failure := errors.New("couldn't paste")
	tool := &fakeTool{readings: []core.Status{core.StatusOn, core.StatusOff}}
	_, err := core.Command(t.Context(), tool, rec, quick, func(context.Context) (string, error) { return "", failure })
	if !errors.Is(err, failure) {
		t.Errorf("Command error = %v, want the delivery failure", err)
	}
	if rec.asked != 1 {
		t.Errorf("recognizer asked %d times, want 1 even though delivery failed", rec.asked)
	}
}

func TestMode(t *testing.T) {
	t.Parallel()
	spelling := core.RecognizerMode{Name: "spelling", Title: "Spelling Mode"}
	tool := &fakeTool{readings: []core.Status{core.StatusOn, core.StatusOff}}
	rec := &fakeRecognizer{}
	delivered := false
	rep, err := core.Mode(t.Context(), tool, rec, quick, func(context.Context) (string, error) {
		delivered = true
		return "pasted 5 characters", nil
	}, spelling)
	if err != nil {
		t.Fatalf("Mode error = %v", err)
	}
	if !delivered || rec.mode != "spelling" {
		t.Errorf("delivered %v, mode %q; want the text delivered, then spelling", delivered, rec.mode)
	}
	if rep.Heading != "Recognizer in Spelling Mode" || rep.Details[len(rep.Details)-1] != "Recognizer in Spelling Mode" {
		t.Errorf("Mode report = %+v", rep)
	}

	rec = &fakeRecognizer{off: true}
	_, err = core.Mode(t.Context(), &fakeTool{readings: []core.Status{core.StatusOff}}, rec, quick, nil, spelling)
	if !errors.Is(err, core.ErrUnverifiable) || !strings.Contains(err.Error(), "didn't confirm Spelling Mode") {
		t.Errorf("Mode with the recognizer off: error = %v", err)
	}
}
