---
type: decision
title: Remove what vox setup installed with vox uninstall
decided: 2026-12-12
stage: provisional
reopen_trigger: Vox installs something that can't be removed without undoing the person's own changes.
---

# ADR-0037: Remove what vox setup installed with vox uninstall

## Summary

`vox uninstall` removes everything `vox setup` added. It backs up Voice
Control's commands first, keeps the person's settings file and activity log
unless asked, and says how to remove `vox` itself.

## Problem

ADR-0016 promised that setup can be undone, but not how. A flag that reverses
its own command, `vox setup --undo`, is easy to miss. `vox undo` is
ambiguous: it could mean the last switch, or the last dictation. And
restoring a whole backup would also throw away anything the person changed in
Voice Control since setup.

## Decision

- **`vox uninstall` removes what setup added:** Vox's custom commands in Voice
  Control (those opening `vox://` links), Vox's Superwhisper modes,
  `vox-helper`, and the Vox app.
- **If Superwhisper is in Vox's mode,** it switches it back to the Default
  mode before removing it, so Superwhisper isn't left pointing at a mode
  that's gone.
- **It resets the Vox app's permissions**
  (`tccutil reset All com.lumaworkshop.vox`), so nothing of Vox lingers in
  System Settings' Privacy & Security lists.
- **Only Vox's own.** The person's commands and modes are left alone. Before
  changing Voice Control's commands it backs them up, as setup does. Its
  report gives the command that restores a chosen backup, for returning Voice
  Control's commands exactly to an earlier state.
- **It keeps the settings file and the activity log,** and says where they
  are. `--all` removes them too.
- **It prints how to remove the `vox` program,** which can't remove itself
  while it's running.
- **Like setup** (ADR-0016), `--dry-run` previews it, and running it again
  changes nothing and says so.
- **It sits beside `setup` in the help.** `vox off` (ADR-0003) stays separate:
  it stops listening, and removes nothing.

## Why

- "Uninstall" is the word people know for taking software off a machine, and
  its usual promise holds.
- Removing only Vox's own entries keeps whatever the person changed since
  setup, and a full restore is still there when it's wanted.

## Alternatives

- **`vox setup --undo`:** clearly tied to setup, but a flag that reverses its
  own command is unusual and easy to miss.
- **`vox undo`:** short, but ambiguous.
- **`vox teardown`:** accurate, but infrastructure jargon.

## Revisit When

Vox installs something that can't be removed without undoing the person's own
changes.
