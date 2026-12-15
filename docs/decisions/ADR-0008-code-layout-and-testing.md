---
type: decision
title: Keep platform code behind connectors and outside commands behind one interface
decided: 2026-12-11
stage: provisional
reopen_trigger: The fake drifts from real outputs often enough that tests pass while Vox fails on a Mac.
---

# ADR-0008: Keep platform code behind connectors and outside commands behind one interface

## Summary

The switch logic knows nothing about any platform, every outside command goes
through one runner that tests replace with a fake, and no test needs a Mac.

## Problem

Vox drives macOS apps, but its logic (ordering switches, never stranding,
never two command recognizers at once) has to be tested often and cheaply,
and later run on Windows and Linux.

## Decision

We will lay the code out as:

- `cmd/vox`: the CLI.
- `internal/core`: the switch logic, platform-free, tested with fake
  connectors.
- `internal/connectors/…`: one connector per voice system.
- `internal/runner`: one concrete runner for every outside command (`open`,
  `defaults`, `shortcuts`, `osascript`, helpers), each with a deadline.
  Each connector declares the small interface it needs from it, and tests
  pass a fake that returns recorded real outputs.
- `internal/platform`: the one place that asks which operating system Vox is
  on.
- `internal/state`: the settings and state directories, lock and settings.

`vox setup` and `vox doctor` call one setup interface with one implementation
per platform; only macOS is built, and on any other platform they say it isn't
supported yet and exit 0. Real checks happen in each phase's proof, by voice.

## Why

- Rules like R21 (one command recognizer at a time) and R22 (swap back on
  failure) are about order, which fake connectors test exactly.
- Recorded outputs make connector tests run anywhere, including CI.
- Interfaces declared by the code that uses them, not by the runner, follow
  Go Code Review Comments: the runner stays concrete, and each connector
  depends only on what it calls.
- A per-platform setup interface leaves room for Windows and Linux (R20)
  without building them.

## Tradeoffs

**Cons**
- A fake can drift from what macOS really prints; the phase proofs are what
  catch that.

## Revisit When

The fake drifts from real outputs often enough that tests pass while Vox fails
on a Mac.
