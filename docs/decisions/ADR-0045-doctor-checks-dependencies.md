---
type: decision
title: vox doctor checks everything Vox relies on that it doesn't own
decided: 2026-12-13
stage: draft
reopen_trigger: A dependency can't be checked without changing something visible, or doctor grows too slow to run often.
---

# ADR-0045: vox doctor checks everything Vox relies on that it doesn't own

## Summary

Whenever Vox comes to rely on something it doesn't control, a doctor check is
added with it, so when a macOS or tool update breaks Vox, `vox doctor` shows
what broke.

## Problem

Vox depends on undocumented details of other software: files inside macOS,
the shape of Voice Control's settings, identifiers in System Settings' window,
message names, other apps' behaviour. Some update will change one of them.
Without a check, the first sign is a phrase that silently does nothing.

## Decision

- **Every dependency on something Vox doesn't own gets a doctor check,** added
  in the same change that adds the dependency.
- **`vox doctor` avoids running a routine or opening an app;** checks that
  need one belong in `scripts/system-check` instead, which maintainers run after
  each update.
- **A failed check names what broke** and what Vox can no longer do because of
  it, such as "none found; vox suspend can't work on this macOS".
- `docs/design/` keeps a list of these dependencies and the check for each,
  including any that can't yet be checked, and why
  ([dependencies.md](../design/dependencies.md)).

## Why

- Vox will break with some update; what matters is finding out from
  `vox doctor`, not from a phrase that does nothing.
- Adding the check with the dependency is cheap; finding the dependency later
  is not.

## Revisit When

A dependency can't be checked without changing something visible, or doctor
grows too slow to run often.
