package core

import "errors"

// The ways a switch can end without doing what was asked. Each needs a
// different response from whoever asked, so each has its own exit code
// (ADR-0017). Wrap them with context; callers test with errors.Is.
var (
	// ErrSwitchFailed means the switch didn't take, and the old state was
	// kept.
	ErrSwitchFailed = errors.New("switch failed")

	// ErrNotSetUp means something vox setup installs is missing.
	ErrNotSetUp = errors.New("not set up")

	// ErrUnverifiable means Vox acted but can't read whether it worked.
	ErrUnverifiable = errors.New("unverifiable")

	// ErrNoVoicePathBack means the switch was refused because it would leave
	// nothing listening for speech.
	ErrNoVoicePathBack = errors.New("no voice path back")
)
