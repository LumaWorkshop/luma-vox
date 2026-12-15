---
type: decision
title: Manage Vox's own Superwhisper modes from templates, and never touch a person's
decided: 2026-12-12
stage: provisional
reopen_trigger: Superwhisper offers a supported way to configure modes, or people need to customise Vox's modes in ways settings can't express.
---

# ADR-0027: Manage Vox's own Superwhisper modes from templates, and never touch a person's

## Summary

Vox creates and maintains Superwhisper modes of its own, from templates that
ship with Vox, changes them freely, and leaves the person's own modes alone.

## Problem

Vox needs Superwhisper modes set up its way: pasting off, so Vox can trim and
paste the transcript (ADR-0026); later, modes for kinds of writing such as code
or prose. Changing a person's own modes would mean editing their settings each
time Vox needs something different, and asking them to set modes up by hand
defeats the point of Vox working without effort.

## Decision

We will have `vox setup` create Vox's modes in Superwhisper's modes folder
from templates built into Vox. A template is laid over the person's Default
mode: Vox sets what it needs (key, name, pasting off, no AI instructions) and
keeps their voice model and language, so a Vox Superwhisper mode transcribes as their
Superwhisper already does.

- **Keys** start with `vox` and contain no spaces (`vox`, later `vox-code`),
  since Superwhisper can't switch to a key with a space, and so Vox's modes are
  recognisable.
- **Versioned:** Vox records, in its own state folder (ADR-0014), the Vox
  template version each mode was made from, the Superwhisper version it was
  made for, and a fingerprint of the file as Vox wrote it, never in
  Superwhisper's folder, where an unknown file could be read as a broken mode.
  An edit made in Superwhisper shows as a changed fingerprint. `vox setup` rebuilds it when
  either changes, as with the Vox app (ADR-0020), and `vox doctor` reports a
  mode made for an older Superwhisper, since the mode format isn't
  documented and may change with it.
- **Owned by Vox:** Vox changes them whenever it needs to, such as setting
  `autoPaste` to false. Changes made to a Vox Superwhisper mode in Superwhisper are replaced
  on the next setup, and `vox doctor` reports them; personal choices belong in
  Vox's settings or the person's own modes.
- **The person's own modes are never changed.**

Creating them is still setup changing another program's files, so it follows
ADR-0016: listed, previewable with `--dry-run`, and removed by undo. No backup
is needed for files Vox created.

## Why

- Vox can set up exactly what it needs, with nothing for the person to do.
- A person's modes, and the work they put into them, are never at risk.
- Templates and versions keep every Vox Superwhisper mode the same on every machine, and
  updatable.

## Tradeoffs

**Cons**
- Vox depends on Superwhisper's mode file format, which isn't documented; a
  change there breaks Vox's modes until Vox catches up.
- Someone who tweaks a Vox Superwhisper mode in Superwhisper loses the tweak on the next
  setup.

## Revisit When

Superwhisper offers a supported way to configure modes, or people need to
customise Vox's modes in ways settings can't express.
