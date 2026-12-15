---
type: decision
title: Support every dictation guard, chosen per user
decided: 2026-12-11
stage: provisional
reopen_trigger: The trials show one way is better in every respect, or a way proves unworkable.
---

# ADR-0006: Support every dictation guard, chosen per user

## Summary

While dictating, the command recognizer can be asleep, awake, or switched off,
or Talon can be used; all are supported and chosen per user.

## Problem

While dictation is on, the command recognizer must not act on dictated words
(R4), and something must still hear the phrase that ends dictation. Every
option found has a cost (see
[voice-control-options.md](../design/voice-control-options.md)):

1. **Asleep** through Voice Control's menu bar menu: needs the Accessibility
   permission, and the menu flashes.
2. **Awake** in Command Mode: may act on dictated command words.
3. **Switched off** (name pending) with Shortcuts: something else must hear the stop phrase.
4. **Talon**, asleep but listening for chosen phrases: a second command
   recognizer to install.

## Decision

We will support all four as the dictation guard setting (asleep, awake,
switched off, with Talon using asleep), try each in its own phase, and choose
the default only after comparing them.

## Why

- No option is free, and which cost matters depends on the person: some won't
  grant the Accessibility permission, some won't install Talon.
- Maximum flexibility is one of the project's aims.
- Comparing them on the same round trips gives evidence for the default
  rather than a guess.

## Tradeoffs

**Cons**
- Four paths to build and test instead of one.

## Revisit When

The trials show one way is better in every respect, or a way proves
unworkable.
