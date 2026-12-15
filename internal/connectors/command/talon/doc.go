// Package talon connects to Talon, a command recognizer.
//
// Talon is cross-platform and gets one conceptual implementation, not three.
// OS differences belong in the control mechanism, not in separate connectors.
//
// Control is deterministic: a supported API, a small Vox-specific Talon
// extension, or local IPC. Vox never simulates speech and never types a wake
// phrase into anything.
//
// The companion extension lives in this repository under extensions/talon/ and is
// deliberately tiny. It exposes control to Vox; it does not implement any part
// of Vox's state machine.
//
// Status: unimplemented. Nothing here has been verified against a running Talon.
package talon
