---
type: decision
title: Keep settings in ~/.config/vox, state in ~/.local/state/vox, and installed files in ~/.local/share/vox
decided: 2026-12-11
stage: provisional
reopen_trigger: Work on Windows support begins, or another platform Vox supports has a convention that XDG locations would break.
---

# ADR-0014: Keep settings in ~/.config/vox, state in ~/.local/state/vox, and installed files in ~/.local/share/vox

## Summary

Settings live in `~/.config/vox`, state, including the lock, in
`~/.local/state/vox`, and files `vox setup` installs, such as the background
Vox app, in `~/.local/share/vox`, following the XDG base directories on every
platform.

## Problem

The earlier concept put everything in `~/Library/Application Support/Vox`,
the macOS convention. clig.dev says to follow the XDG specification.

## Decision

We will use `$XDG_CONFIG_HOME/vox` (default `~/.config/vox`) for settings,
`$XDG_STATE_HOME/vox` (default `~/.local/state/vox`) for state and the lock,
and `$XDG_DATA_HOME/vox` (default `~/.local/share/vox`) for files Vox
installs for itself, on macOS as on Linux.

One exception: on macOS, an app Vox installs goes in `~/Applications`, the
standard place for one person's apps, so it can be found in System Settings'
permission lists and file pickers, which hide `~/.local`.

## Why

- clig.dev recommends XDG, and command-line tools on macOS commonly follow it,
  so people know where to look.
- Settings are separate from state, so the settings can be kept in a
  dotfiles repository without carrying the lock and last-known state.
- One layout on macOS and Linux keeps later platforms cheap (R20).
- macOS doesn't restrict where a locally built app runs from (it registered a
  link handler kept in `~/.local/share`;
  [results](../design/voice-control-options.md#results)), so the exception for
  apps is about people finding them, not about macOS allowing them.

## Alternatives

- **`~/Library/Application Support/Vox`:** the macOS convention for apps,
  less expected for a command-line tool, and different on every platform.

## Tradeoffs

**Cons**
- Windows has no XDG convention; it will need its own choice.

## Revisit When

Work on Windows support begins, or another platform Vox supports has a
convention that XDG locations would break.
