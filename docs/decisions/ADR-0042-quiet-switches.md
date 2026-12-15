---
type: decision
title: Say one line when a switch works, and every step with --verbose
decided: 2026-12-12
stage: draft
reopen_trigger: People want to see the steps by default, or a switch's single line hides something they need.
---

# ADR-0042: Say one line when a switch works, and every step with --verbose

## Summary

`vox dictate`, `vox command`, `vox on` and `vox off` print one line when they
work, such as `Vox on`. With `-v` or `--verbose` they print every step. When
they fail, they always print every detail.

## Problem

Each switch printed every step it took, every time, though success needs no
detail and `vox status` says where things stand. The steps were noise for
people at a terminal, while a phrase's run, through the Vox app, shows nothing
on screen anyway.

## Decision

- **On success, one line:** the outcome, such as `Dictating`, `Back to
  commands` or `Vox on`. `vox off` says how to get back: `Vox off; turn it back
  on with: vox on`.
- **`-v` or `--verbose`** adds every step, such as which routine switched Voice
  Control.
- **On failure, every detail,** whatever the flag: each routine's reason, what
  was already done, and where things stand now.
- **The activity log records every step either way** (ADR-0025).
- `vox mode` keeps printing its steps, for now.

## Why

- Success needs no detail; `vox status` says where things stand.
- Failure needs all of it, to know what is half done.
- One line still confirms Vox ran, which matters when an agent or a phrase
  runs it.

## Alternatives

- **Silence on success:** gives no confirmation that anything ran.
- **Every step always:** the old behaviour, which buried the outcome.

## Revisit When

People want to see the steps by default, or a switch's single line hides
something they need.
