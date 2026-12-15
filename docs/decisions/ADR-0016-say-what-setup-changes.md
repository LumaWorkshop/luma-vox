---
type: decision
title: Say exactly what setup changes, and make it undoable
decided: 2026-12-11
stage: provisional
reopen_trigger: Voice Control or another voice system offers a supported way to install commands.
---

# ADR-0016: Say exactly what setup changes, and make it undoable

## Summary

`vox setup` lists every change it makes to other programs and where it put the
backup, `--dry-run` previews the changes, running it again is safe, and setup
can be undone.

## Problem

`vox setup` changes settings that belong to other programs: Voice Control's
custom commands, Talon's user folder, macOS login items. clig.dev says to get
consent and say exactly what is being done when changing another program's
configuration, and to make a tool easy to uninstall.

## Decision

We will make `vox setup`:

- back up anything it changes before changing it;
- list each change and the backup's location;
- preview everything with `--dry-run`, changing nothing;
- be safe to run again: when everything is already in place, it changes
  nothing and lists each item as `unchanged`. Anything Vox manages that has
  drifted, such as an edited Vox Superwhisper mode, is put back. Anything the
  person owns, such as the settings file, is never overwritten. A second run
  never duplicates what the first added;
- be undoable, removing what it added and restoring the backup (built when
  setup installs Voice Control's custom commands).

Running `vox setup` is the consent; it never prompts.

**Amended by ADR-0037:** setup is undone with `vox uninstall`, which removes
only what Vox added; restoring a whole backup is a separate step, whose command
it prints.

## Why

- Writing another program's settings risks breaking things the person set up
  themselves; a backup and a list make that recoverable and visible.
- `--dry-run` lets someone, or an agent, see the changes before agreeing.
- People and agents run setup again after an update, or when unsure whether
  it ran; that must be safe, and must say plainly that nothing changed.
- An undo is the honest counterpart to an automatic setup.

## Tradeoffs

**Cons**
- More to build than a setup that only adds.

## Revisit When

Voice Control or another voice system offers a supported way to install
commands.
