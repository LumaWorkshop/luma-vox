---
type: decision
title: Keep settings in a TOML file, config.toml in the settings directory
decided: 2026-12-12
stage: provisional
reopen_trigger: Settings need structure TOML handles badly, or people need settings per project.
---

# ADR-0030: Keep settings in a TOML file, config.toml in the settings directory

## Summary

Vox's settings file is `config.toml` in the settings directory, written in
TOML, with one entry per setting, and a starter file from `vox setup`.

## Problem

Settings reach `vox` as flags or variables (ADR-0022), but a phrase runs `vox`
through Vox.app, which doesn't see the person's shell variables. Without a
file, settings such as the trigger word's aliases or the paste restore delay
can't reach the runs that matter most.

## Decision

We will read settings from `$XDG_CONFIG_HOME/vox/config.toml` (default
`~/.config/vox/config.toml`, ADR-0014), in TOML, between variables and
defaults in ADR-0022's order. Entries are named for their setting in
lowercase with underscores (`trigger`, `trigger_aliases`, `switch_timeout`,
`paste`, `paste_restore`) and hold the same values as their variables, with
lists as TOML lists and true or false for on and off. A missing entry means
the default. An unknown entry or a value of the wrong kind is refused, naming
the file and entry, so a typo isn't silently ignored. `vox setup` writes a
starter file with every setting commented out and explained, and never
overwrites an existing one.

## Why

- TOML is made for settings files: comments explain each setting, and lists
  and numbers are written naturally.
- A file is the one source every run sees, including those started by a
  phrase through Vox.app.
- Refusing unknown entries catches typos that would otherwise do nothing.

## Alternatives

- **A shell-style file of `VOX_` lines:** no library, but text only, with
  lists as comma strings, and it looks like a script without being one.
- **JSON:** read without a library, but no comments, and fiddly by hand.

## Tradeoffs

**Cons**
- A dependency, the BurntSushi TOML library.

## Revisit When

Settings need structure TOML handles badly, or people need settings per
project.
