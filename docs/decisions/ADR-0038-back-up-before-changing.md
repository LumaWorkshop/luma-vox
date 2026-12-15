---
type: decision
title: Back up another program's settings before changing them
decided: 2026-12-12
stage: provisional
reopen_trigger: Backups grow large or numerous enough that pruning is needed, or a restore finds the recorded versions aren't enough to tell whether a backup fits.
---

# ADR-0038: Back up another program's settings before changing them

## Summary

Before Vox changes settings that belong to another program, such as Voice
Control's custom commands, it saves them in a backup folder of its own,
`~/.local/state/vox/backups/<time>/`, with a `backup.json` that records what
was saved and the versions that matter.

## Problem

`vox setup` and `vox uninstall` write settings that belong to other programs
(ADR-0016, ADR-0037). If a write goes wrong, or the person wants their
settings back exactly, they need a copy from before the change, and enough
about it to know whether it still fits: which program it came from, and which
versions of Vox, the operating system and the tools were in use.

## Decision

- **When:** before every change to another program's settings, and only for
  the settings about to change. A `--dry-run` backs up nothing.
- **Where:** a new folder in the state directory (ADR-0014): `backups/<time>/`,
  named for the UTC time to the second without colons, such as
  `20261212T153045Z`, so the folders sort in time order. Vox creates it so
  that the attempt fails if the folder already exists, and in that case adds
  `-2`, `-3` and so on, so two runs in the same second never share a folder.
- **What:** each saved file, as the program's own format exports it, such as
  `voice-control-commands.plist` from `defaults export`, and a `backup.json`
  holding:
  - `schema_version`: the version of `backup.json`'s format, starting at 1;
  - `created`: the time, in UTC;
  - `reason`: what made the backup, `setup` or `uninstall`;
  - `vox`: its version and the commit it was built from;
  - `os`: the platform (`macos`, `windows` or `linux`), and its version and
    build, so a backup made on any platform reads the same way;
  - `tools`: each tool's version that bears on the saved settings, such as
    Superwhisper's;
  - `files`: each file's name, the settings it came from, and its SHA-256.
- **Kept:** every backup stays until the person removes it. Vox never deletes
  one, and `vox uninstall`, even with `--all`, says where they are and leaves
  them, since they're the way back. Each report that makes a backup names its
  folder (ADR-0016).

For example:

```json
{
  "schema_version": 1,
  "created": "2026-12-12T15:30:45Z",
  "reason": "setup",
  "vox": { "version": "0.1.0", "commit": "e42e21e" },
  "os": { "platform": "macos", "version": "27.0.1", "build": "27A123" },
  "tools": { "superwhisper": "3.7.0" },
  "files": [
    {
      "name": "voice-control-commands.plist",
      "from": "com.apple.speech.recognition.AppleSpeechRecognition.CustomCommands",
      "sha256": "…"
    }
  ]
}
```

## Why

- A backup made just before a change is the surest way back from it.
- A folder per backup keeps each one's files and metadata together. The time
  order makes the latest easy to find, and the suffix handles the rare
  collision while keeping names readable.
- The versions say whether a backup still fits: a backup from one macOS may
  not restore cleanly on another. The checksum shows whether a file was
  changed since.
- `schema_version` lets a later Vox read older backups.

## Alternatives

- **A UUID in each folder name:** never collides, but hard to read and to
  sort.
- **TOML for `backup.json`:** easier to edit by hand, but this file is written
  and read by Vox, and JSON needs no library.
- **One backup, overwritten each time:** simpler, but it loses the state from
  before earlier changes.

## Revisit When

Backups grow large or numerous enough that pruning is needed, or a restore
finds the recorded versions aren't enough to tell whether a backup fits.
