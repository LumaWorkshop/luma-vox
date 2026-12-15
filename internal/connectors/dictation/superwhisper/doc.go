// Package superwhisper adapts Superwhisper as a dictation tool.
//
// Superwhisper is one implementation of the dictation role, never a core
// concept. Nothing outside this package may assume it is the dictation tool in use.
//
// Verified constraints (see docs/design/hands-free-learnings.md):
//
//   - A menu-bar app. Control is the URL scheme plus preferences. Open the
//     record/start and record/stop URLs with `open -g`: without it Superwhisper
//     takes focus and the paste at stop fails. Its CLI opens them without -g.
//   - Whether it is recording is read from its newest recording folder, under
//     <appFolderDirectory>/superwhisper/recordings/: meta.json has duration 0
//     and output.ogg keeps growing while recording; duration is set at stop.
//     Undocumented, so anything unexpected reads as unknown (ADR-0021).
//   - Mode display names and mode keys are unrelated strings. Resolve by name.
//   - superwhisper://mode?key= does not decode its query value, so keys
//     containing spaces fail silently and need the quit/write/relaunch fallback.
//   - A running Superwhisper rewrites its own defaults on quit, so preference
//     writes must happen while it is stopped.
package superwhisper
