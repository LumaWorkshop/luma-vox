// Package cli parses arguments and renders output. It holds no orchestration
// logic of its own.
//
// The command set is a stability contract: these verbs must mean the same thing
// on every supported operating system, even where their implementation differs
// completely. Adding a platform must never change what a verb means.
package cli
