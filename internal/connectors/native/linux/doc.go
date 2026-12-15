// Package linux connects to a configured native voice control, if the machine
// has one.
//
// Linux has no universal native voice-control system, and Vox does not invent
// one. "Not configured" is a correct, successful answer here, not a failure.
//
// Vox will not take on a weak dependency merely to claim feature parity. Talon
// remains the primary command recognizer on Linux.
package linux
