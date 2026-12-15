package cli

import (
	"errors"

	"github.com/lumaworkshop/luma-vox/internal/core"
	"github.com/lumaworkshop/luma-vox/internal/state"
)

// Exit codes, one set for every command (ADR-0017). A code means the same thing
// wherever it appears; a new outcome adds a code and never reuses one.
const (
	exitDone         = 0 // done, or nothing needed doing
	exitFailed       = 1 // the switch didn't take; the old state was kept
	exitCouldNotRun  = 2 // a usage mistake, or something unexpected
	exitNotSetUp     = 3 // something vox setup installs is missing
	exitUnverifiable = 4 // Vox acted but can't read whether it worked
	exitBusy         = 5 // another switch is in progress
	exitRefused      = 6 // the switch would leave no voice path back
)

// exitLabels names each code the way help prints it.
var exitLabels = map[int]string{
	exitDone:         "done",
	exitFailed:       "failed",
	exitCouldNotRun:  "could not run",
	exitNotSetUp:     "not set up",
	exitUnverifiable: "unverifiable",
	exitBusy:         "busy",
	exitRefused:      "refused",
}

// exitCode is the one place a failure becomes an exit code. Anything it
// doesn't recognise could not run.
func exitCode(err error) int {
	var r *refusal
	switch {
	case err == nil:
		return exitDone
	case errors.As(err, &r):
		return r.code
	case errors.Is(err, core.ErrSwitchFailed):
		return exitFailed
	case errors.Is(err, core.ErrNotSetUp):
		return exitNotSetUp
	case errors.Is(err, core.ErrUnverifiable):
		return exitUnverifiable
	case errors.Is(err, state.ErrBusy):
		return exitBusy
	case errors.Is(err, core.ErrNoVoicePathBack):
		return exitRefused
	default:
		return exitCouldNotRun
	}
}
