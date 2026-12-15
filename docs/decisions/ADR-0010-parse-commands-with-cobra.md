---
type: decision
title: Parse commands with Cobra, in Vox's own words
decided: 2026-12-11
stage: provisional
reopen_trigger: Cobra's behaviour can't be made to match the output patterns without fighting it at every turn.
---

# ADR-0010: Parse commands with Cobra, in Vox's own words

## Summary

Vox parses its commands and flags with Cobra, and rewrites Cobra's messages to
match the project's output patterns.

## Problem

Vox has a dozen commands, some with arguments (`vox mode <tool> [<mode>]`), flags, and
help for each. clig.dev says to use an argument-parsing library rather than
hand-rolled parsing, and the output patterns say a parser's messages must not
reach the user in the parser's own style.

## Decision

We will use [Cobra](https://github.com/spf13/cobra). Help follows the style
guide's templates, and Cobra's errors for unknown commands and flags are
translated at the boundary into Vox's refusal shape, keeping Cobra's "did you
mean" suggestion.

## Why

- clig.dev names Cobra for Go; it is the parser behind `gh`, whose help shape
  the style guide copies.
- It gives per-command help, `vox help <command>`, `-h` anywhere and
  suggestions for typos without writing them.
- Translating its messages at one boundary keeps every message in one voice.

## Alternatives

- **The standard library's `flag`:** no subcommands or suggestions; Vox would
  write them itself.
- **urfave/cli:** also listed by clig.dev; less like `gh`.

## Tradeoffs

**Cons**
- A dependency, and Cobra's default help and errors must be overridden.

## Revisit When

Cobra's behaviour can't be made to match the output patterns without fighting
it at every turn.
