---
type: decision
title: Vox's state is on, asleep, suspended, partly on, off or setup incomplete
decided: 2026-12-16
stage: draft
reopen_trigger: Vox gains a part that listens, other than the command recognizer and the dictation tool, or a state people can't place in this list.
---

# ADR-0047: Vox's state is on, asleep, suspended, partly on, off or setup incomplete

## Summary

`vox status` sums up its parts in one word: **on** when everything is running,
**off** when nothing is, **partly on** in between, and **setup incomplete**
when the Vox app is missing.

## Decision

Read in this order; the first that applies is Vox's state:

| State | When | Fix |
|---|---|---|
| setup incomplete | The Vox app isn't installed, so phrases can't reach Vox | `vox setup` |
| unknown | A part's state can't be read | as the message says |
| off | Nothing running: the command recognizer off and the dictation tool's app not running | `vox on` |
| partly on | Some parts running and some not, such as the dictation tool quit while the command recognizer is on | `vox on`, or `vox off` |
| asleep | Everything running; the command recognizer listening only for its wake phrase | say "Wake up" |
| suspended | Everything running; the command recognizer's own commands off, Vox's phrases on (ADR-0044) | `vox resume` |
| on | Everything running | |

In `--json`, the two-word states are written `partly-on` and `setup-incomplete`.

## Why

- Off means nothing is listening, and nothing can start listening by accident
  (ADR-0003). Calling Vox off while Voice Control still listens says the
  opposite of what is true.
- Partly on can be deliberate, such as quitting the dictation tool, or not,
  such as a restart leaving Voice Control off, so its name says what it is,
  not that something is wrong.
- A missing Vox app comes first: until it is fixed, no phrase works, and
  `vox on` can't fix it.

## Alternatives

- Off when any part is off: what Vox did before. Wrong whenever one part still
  listens.
- Other names for partly on: partial, mixed, limbo, degraded, disrupted,
  inconsistent, unresolved. They read awkwardly as "Vox is ___", or suggest a
  fault or an unknown.
- Other names for setup incomplete: not set up, incomplete, unprepared,
  broken. "Incomplete" alone could be mistaken for partly on; "broken" is
  wrong before setup has ever run.

## Revisit When

Vox gains a part that listens, other than the command recognizer and the
dictation tool, or a state people can't place in this list.
