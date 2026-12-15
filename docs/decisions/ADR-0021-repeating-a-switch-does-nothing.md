---
type: decision
title: Make repeating a switch harmless, and read Superwhisper's state from its recordings
decided: 2026-12-11
stage: provisional
reopen_trigger: Superwhisper changes how it writes its recordings, or a dictation tool offers a supported way to report whether it is recording.
---

# ADR-0021: Make repeating a switch harmless, and read Superwhisper's state from its recordings

## Summary

Saying `<trigger> dictate` while dictating, or `<trigger> command` while in commands,
changes nothing; where Vox can't read the result, it says so.

`<trigger>` is the trigger word: a setting, "luma" by default (ADR-0004).

## Problem

Phrases are misheard and repeated, so every switch must be safe to run twice
(ADR-0004). Superwhisper has no supported way to report whether it is
recording, so Vox needs another way to check whether a switch is needed, and
whether it worked.  

## Decision

We will make every switch safe to repeat by asking for the end state rather
than toggling: Superwhisper's start and stop links do nothing when it is
already recording or already stopped (ADR-0007).

Vox reads whether Superwhisper is recording from its newest recording, in
`<appFolderDirectory>/superwhisper/recordings/`: recording while that
recording's `meta.json` has `duration` 0 and its `output.ogg` changed in the
last few seconds; stopped once `duration` is above 0. A switch reads first,
does nothing if the state is already right, and after acting waits to see the
new state: 2 seconds by default, set with `VOX_SWITCH_TIMEOUT`, and listed in
each switch's help. Anything Vox can't read, such as a `duration` of 0 with
audio that stopped growing, is `unknown`: a switch then exits 4, and
`vox status` says `unknown`, never what Vox last asked for (ADR-0009).

## Why

- Asking for an end state can't flip the wrong way, so repeating it is safe
  even when Vox doesn't know the current state.
- Reporting what was asked for as if it were observed would break R15.
- Tested on a Mac with Superwhisper 3.7.0: the recording folder appears the
  moment recording starts; during recording `duration` is 0 and the audio
  grows even in silence; at stop `duration` is set. It needs no permission
  and works with Superwhisper's recording window hidden.

## Tradeoffs

**Cons**
- The recording folder is Superwhisper's internal layout, not a documented
  interface, so an update could change it. Vox then reads `unknown`, never a
  wrong answer.

## Revisit When

Superwhisper changes how it writes its recordings, or a dictation tool offers
a supported way to report whether it is recording.
