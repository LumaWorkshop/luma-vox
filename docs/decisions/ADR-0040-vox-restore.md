---
type: decision
title: Put a backup back with vox restore
decided: 2026-12-12
stage: draft
reopen_trigger: Backups hold settings from more than one tool, and people need to restore one tool's without the others'.
---

# ADR-0040: Put a backup back with vox restore

## Summary

`vox restore` lists Vox's backups. `vox restore <backup>`, or
`vox restore --latest`, puts one back exactly as it was saved, after checking
it and backing up the current state first.

## Problem

Backups (ADR-0038) are only useful if putting one back is easy and safe. By
hand, it takes the right `defaults import` and a message to make Voice
Control reload, and nothing checks that the file is intact, or still fits the
machine. `vox uninstall` (ADR-0037) removes only Vox's own entries, which
doesn't help someone who wants their settings exactly as they were before a
change.

## Decision

- **`vox restore`** lists the backups, newest first: each one's name, when and
  why it was made (`setup`, `uninstall` or `restore`), and what it holds.
- **`vox restore <backup>`** puts the named backup back, and **`--latest`**
  picks the newest. Restoring:
  1. **checks the backup:** each file's SHA-256 must match `backup.json`, or
     it refuses. It refuses a backup made on another platform, and warns when
     the operating system's or a tool's version differs from now;
  2. **backs up the current state first,** with the reason `restore`, so a
     restore can itself be undone;
  3. **puts each file back** with the tool's own means, such as
     `defaults import` for Voice Control's commands, then tells the tool to
     reload, such as sending "settings changed";
  4. **reports in ADR-0036's style:** `[backed up]` for the current state and
     `[restored]` for each file. If Voice Control's commands changed, it says
     to close and reopen the Commands window.
- **`--dry-run`** shows what would be restored, and changes nothing.
- **A restore puts everything in the backup back as it was,** including
  anything the person changed since. `vox uninstall` stays the way to remove
  only Vox's own.

## Why

- One command, checked, is safer than a hand-typed `defaults import`.
- Backing up before restoring means no step is one-way.
- Refusing a damaged or foreign backup keeps a restore from making things
  worse.

## Alternatives

- **`vox backup restore`, with `vox backup list`:** groups the backup
  commands, but adds a level for two actions, and "list" is just `vox restore`
  with no argument.
- **Printing the restore command for people to run:** nothing to build, but
  nothing checks the backup, and Voice Control still has to be told to reload.

## Revisit When

Backups hold settings from more than one tool, and people need to restore one
tool's without the others'.
