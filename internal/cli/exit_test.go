package cli

import (
	"errors"
	"fmt"
	"testing"

	"github.com/lumaworkshop/luma-vox/internal/core"
	"github.com/lumaworkshop/luma-vox/internal/runner"
	"github.com/lumaworkshop/luma-vox/internal/state"
)

func TestExitCodes(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		err  error
		want int
	}{
		{"no error", nil, exitDone},
		{"switch failed", core.ErrSwitchFailed, exitFailed},
		{"not set up", core.ErrNotSetUp, exitNotSetUp},
		{"unverifiable", core.ErrUnverifiable, exitUnverifiable},
		{"busy", state.ErrBusy, exitBusy},
		{"no voice path back", core.ErrNoVoicePathBack, exitRefused},
		{"refusal keeps its code", &refusal{code: exitRefused}, exitRefused},
		{"wrapped", fmt.Errorf("starting Talon: %w", core.ErrSwitchFailed), exitFailed},
		{"wrapped twice", fmt.Errorf("vox use: %w", fmt.Errorf("talon: %w", state.ErrBusy)), exitBusy},
		{"unrecognised", errors.New("disk on fire"), exitCouldNotRun},
		{"timeout alone is unrecognised", runner.ErrTimeout, exitCouldNotRun},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := exitCode(tt.err); got != tt.want {
				t.Errorf("exitCode(%v) = %d, want %d", tt.err, got, tt.want)
			}
		})
	}
}

// Every code has a label for help, and every failure maps to a different code,
// so a caller can always tell two outcomes apart by the code alone.
func TestExitCodesAreDistinctAndLabelled(t *testing.T) {
	t.Parallel()
	failures := []error{
		core.ErrSwitchFailed, core.ErrNotSetUp, core.ErrUnverifiable,
		state.ErrBusy, core.ErrNoVoicePathBack, errors.New("unrecognised"),
	}
	seen := map[int]error{exitDone: nil}
	for _, err := range failures {
		code := exitCode(err)
		if prev, ok := seen[code]; ok {
			t.Errorf("%v and %v share exit code %d", err, prev, code)
		}
		seen[code] = err
	}
	for code := range seen {
		if exitLabels[code] == "" {
			t.Errorf("exit code %d has no label", code)
		}
	}
	if len(seen) != len(exitLabels) {
		t.Errorf("%d codes reachable, %d labelled; every labelled code needs a failure that reaches it", len(seen), len(exitLabels))
	}
}
