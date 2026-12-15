---
type: decision
title: Confirm Command Mode by Voice Control's reply
decided: 2026-12-11
stage: archived
archived: 2026-12-12
archived_reason: Vox now sets and confirms every Voice Control mode the same way, so this became part of ADR-0034.
superseded_by: ADR-0034
reopen_trigger: Voice Control stops answering the message, misbehaves when it arrives while already in Command Mode, or a way to read its mode without the Accessibility permission appears.
---

# ADR-0023: Confirm Command Mode by Voice Control's reply

## Summary

After sending Voice Control the "set recognizer mode" message, Vox counts the
switch as done when Voice Control answers with its mode-changed message, and
as unverifiable when it doesn't.

## Problem

`vox command` puts Voice Control in Command Mode with the message from
[option 7](../../design/voice-control-options.md). Reading which mode Voice
Control is in needs the Accessibility permission, which the awake guard
doesn't otherwise need. Without a check, every `vox command` would either
claim a mode it didn't read or exit 4.

## Decision

We will send the message and listen for `com.apple.VoiceControl.RecognizerModeChanged`
within the switch's wait (ADR-0021, ADR-0022). A reply means done, exit 0; no
reply, as when Voice Control is off, means unverifiable, exit 4. Both are done
in one `osascript` JavaScript call through the runner, so no compiled helper is
needed.

## Why

- Tested on a Mac with macOS 27: the message switches Voice Control to Command
  Mode, and its mode-changed message follows within milliseconds; from
  JavaScript, sending and hearing the reply took 7 ms, about 50 ms in all.
- A reply proves Voice Control received and acted on the message; no reply
  is the honest signal that it may be off.
- `osascript` ships with macOS, so 1b adds nothing to install or build.
- Tested by ear on a Mac with macOS 27: switching mode by voice plays Voice
  Control's short sweep; switching by the message is silent; sending the
  message while already in Command Mode is silent, changes nothing visible,
  and is still answered.

## Tradeoffs

**Cons**
- The reply says the mode changed, not which mode; Vox trusts that the
  message it sent decided which.
- `vox command` sends the message every time, even when Voice Control is
  already in Command Mode, because the mode can't be read without the
  Accessibility permission. Sending it was harmless in the runs so far, but it
  is undocumented, and it might interrupt Voice Control mid-phrase, race with
  something it is doing, or briefly stop it listening.

## Assumptions

- Sending the message while Voice Control is already in Command Mode changes
  nothing it does. **Suspect this first** if Voice Control misses words, stops
  listening, or misbehaves around `vox command`; the way to test it is to send
  the message repeatedly while speaking commands.

## Revisit When

Voice Control stops answering the message, misbehaves when it arrives while
already in Command Mode, or a way to read its mode without the Accessibility
permission appears.
