---
type: decision
title: Use one set of exit codes, where 2 means could not run
decided: 2026-12-11
stage: provisional
reopen_trigger: Two outcomes that need different handling share a code, or a new outcome has no code.
---

# ADR-0017: Use one set of exit codes, where 2 means could not run

## Summary

Every `vox` command draws its exit codes from one list of seven, each meaning
one thing everywhere.

## Problem

Voice commands, scripts and agents decide what to do next from the exit code.
The command-line guidelines Vox follows (ADR-0019) ask for one list per
tool, recorded, with each command stating which codes it can return, and 2
kept for could-not-run.

## Decision

We will use:

| Code | Meaning |
|---|---|
| 0 | Done, or nothing needed doing |
| 1 | Failed: the switch didn't take, and the old state was kept |
| 2 | Could not run: a usage mistake, or something unexpected |
| 3 | Not set up: something `vox setup` installs is missing |
| 4 | Unverifiable: Vox acted but can't read whether it worked |
| 5 | Busy: another switch is in progress |
| 6 | Refused: the switch would leave no voice path back |

One function maps failures to codes, tested as a set. Each command's help
lists the codes it can return. A new outcome adds a code; a code is never
reused for a different meaning.

## Why

- Each code calls for a different response: 5 means try again shortly, 3
  means run `vox setup`, 1 means something is broken, 4 means look before
  retrying. A caller can act on the code alone.
- 0 for a re-run that changes nothing means wrappers never treat a settled
  state as a problem.
- Keeping 2 for could-not-run separates a broken invocation from a working
  tool that refused or failed.

## Revisit When

Two outcomes that need different handling share a code, or a new outcome has
no code.
