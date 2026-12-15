// Package runner executes external commands with a bounded wait.
//
// Every call into an external tool goes through here, because the failure mode
// that matters most is not a bad exit code but a process that never returns.
// Vox must never hang waiting on Talon, Voice Control, Voice Access, or a
// dictation tool.
//
// Two rules this package exists to enforce:
//
//   - Every invocation carries a deadline and is killed when it expires.
//   - An exit status is a hint, not a result. Callers verify the state they
//     wanted by observing it, never by trusting that the command succeeded.
//
// The second rule is not defensive style. macOS `shortcuts run` is known to hang
// indefinitely after having already taken effect.
package runner
