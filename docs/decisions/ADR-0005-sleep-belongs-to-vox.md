---
type: decision
title: Make sleep a state of Vox, and wake to commands
decided: 2026-12-11
stage: provisional
reopen_trigger: People regularly want to resume dictation straight after waking.
---

# ADR-0005: Make sleep a state of Vox, and wake to commands

## Summary

`<trigger> sleep` makes everything ignore speech; waking always returns to
commands, never to dictation.

`<trigger>` is the trigger word: a setting, "luma" by default (ADR-0004).

## Problem

People need to pause Vox for a call or a conversation without shutting it
down. Dictation tools have no sleep of their own, and resuming dictation on
waking could type whatever is said next.

## Decision

We will make sleep a state of Vox as a whole. `vox sleep` stops dictation if
it is on, keeping what was dictated, then puts the command recognizer to
sleep listening only for its wake phrase. Waking returns to commands with the
chosen command recognizer. `<trigger> sleep` is not `<trigger> pause`.

## Why

- A dictation tool is only on or off, so "asleep" only makes sense for Vox and
  for the command recognizer.
- Sleep usually follows an interruption; returning to dictation would type the
  end of that conversation. Dictation is one phrase away.
- Keeping the dictated text means an accidental `<trigger> sleep` loses nothing.
- Voice Control and Talon both say sleep and wake, so the words match the
  tools.

## Tradeoffs

**Cons**
- Voice Control asleep only hears its own "Wake up", not `<trigger> wake`, so the
  wake phrase differs by recognizer.

## Revisit When

People regularly want to resume dictation straight after waking.
