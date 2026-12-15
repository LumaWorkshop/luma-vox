package macos

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/lumaworkshop/luma-vox/internal/core"
	"github.com/lumaworkshop/luma-vox/internal/helper"
)

// Routine is a connector routine: one way to turn Voice Control on or off
// (ADR-0041). Voice Control tries its routines in order, and checks the
// observed state after each. Switch says what it saw, for reports: Pressed,
// Already, or "" when it can't tell.
type Routine interface {
	Name() string
	Switch(ctx context.Context, on bool) (string, error)
}

// What a routine saw: it pressed the switch, or the switch already showed
// the state asked for.
const (
	Pressed = "pressed"
	Already = "already"
)

// Retrier is a routine with a second way to try, used once when its first
// try takes no effect. RetryName says how, such as "after reopening System
// Settings".
type Retrier interface {
	Retry(ctx context.Context, on bool) (string, error)
	RetryName() string
}

// ErrStopped means a routine changed nothing because its settings said to
// stop, such as when System Settings has a dialog open.
var ErrStopped = errors.New("stopped")

// stopped is an ErrStopped that reads as its reason alone.
type stopped struct{ reason string }

func (s stopped) Error() string        { return s.reason }
func (s stopped) Is(target error) bool { return target == ErrStopped }

// settingsWindowHelper is what the system-settings-window routine needs from
// vox-helper.
type settingsWindowHelper interface {
	SettingsWindowVoiceControl(ctx context.Context, on bool, o helper.WindowOptions) (string, error)
}

// SettingsWindow is the system-settings-window routine: it presses the switch
// on System Settings' Voice Control page, out of sight (ADR-0041).
type SettingsWindow struct {
	Helper  settingsWindowHelper
	Options helper.WindowOptions
}

// Name is the routine's name in settings and reports.
func (SettingsWindow) Name() string { return "system-settings-window" }

// Switch asks vox-helper to set System Settings' switch.
func (s SettingsWindow) Switch(ctx context.Context, on bool) (string, error) {
	return s.press(ctx, on, s.Options)
}

// Retry quits and reopens System Settings before pressing, so the page reads
// Voice Control's real state: its switch can show a state Voice Control isn't
// in (docs/issues/switch-out-of-step.md).
func (s SettingsWindow) Retry(ctx context.Context, on bool) (string, error) {
	o := s.Options
	o.QuitFirst = true
	return s.press(ctx, on, o)
}

// RetryName says how Retry tries again.
func (SettingsWindow) RetryName() string { return "after reopening System Settings" }

func (s SettingsWindow) press(ctx context.Context, on bool, o helper.WindowOptions) (string, error) {
	out, err := s.Helper.SettingsWindowVoiceControl(ctx, on, o)
	if err != nil {
		return "", err
	}
	if out == "stopped" {
		return "", stopped{"a dialog is open in System Settings"}
	}
	return out, nil
}

// SwitchError is a SetEnabled where no routine worked: each routine's
// failure, in the order they were tried. It is a core.ErrSwitchFailed.
type SwitchError struct {
	On       bool
	Failures []error
}

func (e *SwitchError) Error() string {
	word := "off"
	if e.On {
		word = "on"
	}
	return fmt.Sprintf("turning Voice Control %s: %v", word, errors.Join(e.Failures...))
}

// Unwrap gives errors.Is the sentinel and each failure, so a routine's
// reason, such as a missing permission, can be told apart.
func (e *SwitchError) Unwrap() []error { return append([]error{core.ErrSwitchFailed}, e.Failures...) }

// SetEnabled turns Voice Control on or off with the first of routines that
// works, as seen in CommandAndControlEnabled within wait, and returns that
// routine's name, or "" when Voice Control was already as asked. A routine
// that is a Retrier gets a second try when its first takes no effect, and
// the name then says how.
func (v *VoiceControl) SetEnabled(ctx context.Context, on bool, wait time.Duration, routines []Routine) (string, error) {
	if now, err := v.enabled(ctx); err == nil && now != nil && *now == on {
		return "", nil
	}
	if len(routines) == 0 {
		return "", fmt.Errorf("no routine can switch Voice Control here: %w", core.ErrNotSetUp)
	}
	fail := &SwitchError{On: on}
	for _, r := range routines {
		saw, err := r.Switch(ctx, on)
		if err != nil {
			fail.Failures = append(fail.Failures, fmt.Errorf("%s: %w", r.Name(), err))
			continue
		}
		if v.waitEnabled(ctx, on, wait) {
			return r.Name(), nil
		}
		fail.Failures = append(fail.Failures, noEffect(r.Name(), saw, on, wait))
		retrier, ok := r.(Retrier)
		if !ok {
			continue
		}
		name := r.Name() + ", " + retrier.RetryName()
		if saw, err = retrier.Retry(ctx, on); err != nil {
			fail.Failures = append(fail.Failures, fmt.Errorf("%s: %w", name, err))
			continue
		}
		if v.waitEnabled(ctx, on, wait) {
			return name, nil
		}
		fail.Failures = append(fail.Failures, noEffect(name, saw, on, wait))
	}
	return "", fail
}

// noEffect is the failure of a routine that ran but didn't switch Voice
// Control, saying what it saw.
func noEffect(name, saw string, on bool, wait time.Duration) error {
	word, other := "off", "on"
	if on {
		word, other = "on", "off"
	}
	switch saw {
	case Pressed:
		return fmt.Errorf("%s: pressed, but Voice Control wasn't %s within %s", name, word, wait)
	case Already:
		return fmt.Errorf("%s: the switch showed %s, but Voice Control was %s", name, word, other)
	}
	return fmt.Errorf("%s: Voice Control wasn't %s within %s", name, word, wait)
}

// enabled reads whether Voice Control is on, or nil when its setting doesn't
// say.
func (v *VoiceControl) enabled(ctx context.Context) (*bool, error) {
	got, err := v.flag(ctx, enabledDomain, enabledKey)
	if err != nil {
		return nil, err
	}
	var b bool
	switch got {
	case "1":
		b = true
	case "0":
	default:
		return nil, nil
	}
	return &b, nil
}

// waitEnabled reports whether Voice Control reads on (or off) within wait.
func (v *VoiceControl) waitEnabled(ctx context.Context, on bool, wait time.Duration) bool {
	end := time.Now().Add(wait)
	for {
		if now, err := v.enabled(ctx); err == nil && now != nil && *now == on {
			return true
		}
		if time.Now().After(end) {
			return false
		}
		select {
		case <-ctx.Done():
			return false
		case <-time.After(100 * time.Millisecond):
		}
	}
}
