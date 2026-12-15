---
type: decision
title: Use clig.dev's standard flag names
decided: 2026-12-11
stage: provisional
reopen_trigger: A command needs a flag the standard names don't cover.
---

# ADR-0013: Use clig.dev's standard flag names

## Summary

Vox's flags are the standard ones: `--help`, `--version`, `--json`,
`-q, --quiet`, `-n, --dry-run`, `--no-color`, with `NO_COLOR` and `VOX_…`
environment variables.

## Problem

Flags that differ from what other tools use have to be looked up every time.

## Decision

We will use:

- `-h, --help` on every command, and `--version` at the top.
- `--json` on commands that report data (`vox status`, `vox doctor`).
- `-q, --quiet` to print only what is essential.
- `-n, --dry-run` on commands that change things outside Vox (`vox setup`).
- `--no-color`, and no colour when `NO_COLOR` is set, `TERM` is `dumb`, or
  output isn't a terminal.
- Settings also readable from environment variables named `VOX_…`.

Short forms only for those used often. No `-v`, which means verbose to some
and version to others.

## Why

- clig.dev lists these names because they are what people guess first.
- `--json` and `--quiet` are what scripts and agents need; `--dry-run` is what
  makes changing another program's settings safe to try.

## Revisit When

A command needs a flag the standard names don't cover.
