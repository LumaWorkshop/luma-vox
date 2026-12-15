// Package core holds Vox's operating-system-independent model: Vox modes,
// connector state, capabilities, the transition engine, configuration, and recovery.
//
// Core does not know how macOS, Windows, or Linux works. It never runs a
// command, reads a preference, or touches a file belonging to an external tool.
// It sequences primitive operations that connectors expose, verifies the result,
// and rolls back when verification fails.
//
// The import rule is one-directional:
//
//	core        imports  platform
//	connectors  imports  core, platform, runner
//	cli         imports  core, platform, connectors
//	core        imports  no connector, ever
//
// Everything in this package must be testable with fake connectors on a machine
// that has no voice software installed at all.
package core
