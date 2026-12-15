// Package macos adapts Apple Voice Control.
//
// Verified constraints (see docs/design/hands-free-learnings.md):
//
//   - State is readable from com.apple.Accessibility CommandAndControlEnabled.
//   - That key is reported state, not a control. Writing it does nothing.
//   - Enabling and disabling require Shortcuts.app, which runs Apple's entitled
//     extension on our behalf. This is why `vox init` exists and why it needs a
//     human click once per machine.
//   - `shortcuts run` can hang, sometimes after already succeeding. Bound it,
//     discard its exit status, and confirm by reading state back.
//   - Command Mode is set by posting the distributed notification
//     com.apple.VoiceControl.SetRecognizerMode.NoDictation, which needs no
//     permission. Voice Control answers with RecognizerModeChanged, which
//     confirms it acted but not which mode it is in (ADR-0034).
//
// Under investigation: whether Voice Control's sleep state and its dictation
// behaviour can be driven through the speech recognition preference domain
// rather than the entitled Mach service.
package macos
