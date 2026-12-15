---
type: decision
title: Make everything a command first
decided: 2026-12-11
stage: provisional
reopen_trigger: A feature that only makes sense through another interface becomes common.
---

# ADR-0002: Make everything a command first

## Summary

Everything Vox does is a `vox` command (within reason), so people, scripts 
and agents drive it the same way; other means are used only where the operating 
system leaves no choice.

## Problem

Vox is driven by voice, by people typing, and by agents acting for someone.
If some features only exist behind a voice phrase or a settings screen, an
agent can't use them and a script can't test them.

## Decision

We will make every action and every reading of state a `vox` command:
non-interactive, safe to repeat, with the shared exit codes and `--json`.
Where macOS allows only a person to act (granting the Accessibility
permission, approving an imported Shortcut, installing Talon), Vox prints the
exact steps and `vox doctor` checks the result.

## Why

- Spoken phrases run `vox` commands anyway, so voice gets everything the
  command line has (R9).
- An agent asked to "turn Vox on" can only do it if `vox on` exists.
- Commands can be tested and scripted; a settings screen can't.

## Tradeoffs

**Cons**
- Each feature needs a command designed to the project's command-line
  guidelines, which is more work than a hidden setting.

## Revisit When

A feature that only makes sense through another interface becomes common.
