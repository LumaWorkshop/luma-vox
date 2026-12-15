---
type: decision
title: Follow the style guide and output patterns for help and messages
decided: 2026-12-11
stage: provisional
reopen_trigger: The style guide or output patterns this record follows change in a way Vox should take up.
---

# ADR-0015: Follow the style guide and output patterns for help and messages

## Summary

Vox's help uses the style guide's templates, and everything it prints uses
the output patterns: data to stdout, messages to stderr, each message as
heading, detail and a command on its own line.

## Problem

The scaffold prints usage to stderr and exits 2 when run bare, and has no
message style. Without one, every command answers in a different voice.

## Decision

We will:

- Make bare `vox`, `vox help` and `vox --help` print help to stdout and exit
  0, in the style guide's layout: tagline from the README, core commands by
  frequency, then other groups, getting started, flags, a first session of
  examples, and where to learn more.
- Give every command its own help in the command template, including the exit
  codes it can return.
- Send data (`vox status`) to stdout and every message about the run to
  stderr.
- Write messages as a heading stating the outcome, an indented detail block,
  and the next command on its own line after a lead-in, never in backticks.
- Report a re-run that changes nothing with the same heading and exit 0.

## Why

- They are the command line style guide and output patterns from LumaStack's
  [command-line-interface](https://github.com/LumaStack/luma-catalog-prototype/tree/main/catalog/bundles/command-line-interface)
  guidelines (0.6.0), which this record takes as Vox's own (ADR-0019).
- Data on stdout and messages on stderr keep `vox status --json` clean for
  scripts and agents.
- A runnable next command in every message lets a person or agent act without
  looking anything up.

## Revisit When

The style guide or output patterns this record follows change in a way Vox
should take up.
