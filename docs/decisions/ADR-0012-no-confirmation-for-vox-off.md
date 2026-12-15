---
type: decision
title: Turn Vox off without asking for confirmation
decided: 2026-12-11
stage: provisional
reopen_trigger: People are stranded by an accidental vox off often enough to matter.
---

# ADR-0012: Turn Vox off without asking for confirmation

## Summary

`vox off` acts at once, with no prompt and no `--force`, and says how to get
back.

`<trigger>` is the trigger word: a setting, "luma" by default (ADR-0004).

## Problem

`vox off` is the one switch with no voice path back (R12). clig.dev says to
confirm before doing something dangerous; the style guide says to refuse
rather than prompt, since a prompt breaks scripts.

## Decision

We will not ask for confirmation. `vox off` turns everything off and reports,
with a notification and a sound, how to start again with `vox on`.

## Why

- Spoken as `<trigger> shutdown`, it runs where nobody can answer a prompt, so a
  prompt would make the spoken phrase useless.
- Running a command called `off` is itself consent; clig.dev treats an
  explicitly named action as not needing a prompt.
- Being stranded is recoverable: `vox on` typed, or run by an agent.
- The spoken phrase is long and unusual, so it is rarely said by accident
  (ADR-0003).

## Tradeoffs

**Cons**
- An accidental `<trigger> shutdown` leaves nothing listening until someone types
  or asks an agent.

## Revisit When

People are stranded by an accidental vox off often enough to matter.
