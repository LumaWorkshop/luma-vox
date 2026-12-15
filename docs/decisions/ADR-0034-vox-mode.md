---
type: decision
title: Put a voice system in one of its modes with vox mode <tool> <mode>
decided: 2026-12-12
stage: provisional
reopen_trigger: A tool's modes need settings of their own, several tools need switching together, Voice Control stops answering its mode message or misbehaves when it arrives, or a way to read Voice Control's mode without the Accessibility permission appears.
---

# ADR-0034: Put a voice system in one of its modes with vox mode <tool> <mode>

## Summary

`vox mode <tool> <mode>` puts a voice system in one of its own modes, such as
`vox mode voice-control spelling`; leaving out the mode lists them.

## Problem

Voice Control has modes besides Command Mode, such as Spelling Mode and Swift
Mode, which people may want for dictation. Other tools have modes of their
own: Superwhisper's modes, and later Talon's. `vox dictate` already means
dictating with the dictation tool, so a command for Voice Control's
Dictation Mode has to say which tool it means.

## Decision

We will add `vox mode <tool> [<mode>]`. The tool comes first, named for the
tool (`voice-control`), so each tool's modes can differ; the mode is that
tool's own name for it, in lowercase (`command`, `dictation`, `spelling`,
`number`, `swift`). With no mode, it lists the tool's modes and says whether
the current one can be read.

Setting a mode is a switch: it takes the lock and `--switch-timeout`, and
waits for the tool to confirm.

Voice Control's mode can't be read without the Accessibility permission, so
its reply confirms the switch. Vox sends the "set recognizer mode" message
and listens for `com.apple.VoiceControl.RecognizerModeChanged` within the
switch's wait (ADR-0021, ADR-0022), both in one `osascript` JavaScript call:
a reply means done, exit 0; no reply, as when Voice Control is off, means
unverifiable, exit 4. This takes in ADR-0023, which decided the same for
Command Mode alone.

Before a mode that types, dictation is
stopped and its text pasted, as `vox command` does, so only one voice system
types at a time. `vox mode voice-control command` is the same as
`vox command`.

## Why

- Naming the tool says whose mode it is, and leaves room for Superwhisper's
  and Talon's.
- "Mode" is the word both Voice Control and Superwhisper use, so people
  recognize it; no verb named the goal as well (`switch`, `set`, `use` and
  others were weighed).
- One command both lists and sets, so it needs no second command.
- A reply proves Voice Control received and acted on the message; no reply
  is the honest signal that it may be off. It arrives within milliseconds,
  for every mode tried
  ([results](../design/voice-control-options.md#results)), and `osascript`
  ships with macOS, so confirming adds nothing to install or build.

## Alternatives

- **`vox mode set <tool> <mode>`:** a verb, but one more word, and the list
  needs its own verb.
- **`vox set-mode <tool> <mode>`:** a hyphenated command, and listing needs
  another command.
- **A `--tool` flag:** shorter, but the target is easy to leave out.

## Tradeoffs

**Cons**
- The reply says the mode changed, not which mode; Vox trusts that the
  message it sent decided which.
- Vox sends the message every time, even when Voice Control is already in
  that mode, since the mode can't be read. Sending it has been harmless so
  far, but it is undocumented, and might interrupt Voice Control mid-phrase,
  race with something it is doing, or briefly stop it listening.

## Assumptions

- Sending the message while Voice Control is already in that mode changes
  nothing it does. **Suspect this first** if Voice Control misses words, stops
  listening, or misbehaves around `vox command` or `vox mode`; the way to
  test it is to send the message repeatedly while speaking commands.

## Revisit When

A tool's modes need settings of their own; several tools need switching
together; Voice Control stops answering the message or misbehaves when it
arrives while already in that mode; or a way to read Voice Control's mode
without the Accessibility permission appears.
