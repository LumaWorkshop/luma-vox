---
type: decision
title: Do native platform work in vox-helper, under Vox.app's permissions
decided: 2026-12-12
stage: provisional
reopen_trigger: macOS won't attribute vox-helper's permissions to Vox.app, or Go can do the native work without a helper.
---

# ADR-0028: Do native platform work in vox-helper, under Vox.app's permissions

## Summary

What Vox needs from macOS that Go can't do on its own (the clipboard, pressing
keys, Voice Control's messages and menu) is done by one small program,
`vox-helper`, which `vox` runs, and which macOS counts as Vox.app when a phrase
starts it.

## Problem

To paste dictation, Vox needs to save and restore everything on the clipboard
(text, images, files) and to press ⌘V; to control Voice Control, it also needs
to hear Voice Control's messages and press its menu. All need native macOS
APIs, and pressing keys needs the Accessibility permission. Granting
permissions to several apps, or re-granting them when an app is rebuilt,
defeats Vox working without effort.

## Decision

We will build one helper program, `vox-helper`, a plain executable rather than
an app, installed by `vox setup` at `~/.local/share/vox/bin/vox-helper`
(ADR-0014), outside Vox.app so changing it never re-signs Vox.app (ADR-0020).
`vox` runs it for native jobs. When a phrase runs `vox` through Vox.app, macOS
attributes the helper's permission requests to Vox.app, so Vox.app is the one
app a person grants permissions to (Accessibility, Documents). Run from a
terminal, the terminal's permissions apply instead.

Each platform gets its own build under the same name (`vox-helper.exe` on
Windows), behind the platform interface of ADR-0008; a platform where Go can
do the work directly needs less of it, or none. The helper's help says what it
covers.

## Why

- One program for every native job is one thing to build, sign, install and
  keep up to date.
- Seen in 1c: `vox` run through Vox.app had macOS ask Vox.app, not the
  terminal, for Documents access ([results](../design/voice-control-options.md#results)).
- A name for its role, not its first job or its platform, fits later jobs and
  later platforms.

## Alternatives

- **vox-clipboard:** accurate only for the first job.
- **vox-macos, vox-macos-helper, vox-macos-bridge:** put the platform in a name
  every platform's build shares.
- **A second background app, Vox Helper.app:** the fallback if macOS wants
  Accessibility granted to the helper itself.

## Assumptions

- macOS attributes the helper's Accessibility use to Vox.app, as it did for
  Documents. Tested with a throwaway app: the prompt named the app, not the
  helper ([results](../design/clean-text-options.md#results)).

## Revisit When

macOS won't attribute vox-helper's permissions to Vox.app, or Go can do the
native work without a helper.
