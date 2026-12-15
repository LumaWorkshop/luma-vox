---
type: decision
title: Use the glyph marks for state
decided: 2026-12-11
stage: provisional
reopen_trigger: Vox's output is commonly read where these glyphs don't render.
---

# ADR-0011: Use the glyph marks for state

## Summary

Where Vox marks state in its output, it uses the glyph set `○ ◐ ✔ ↪ ⊘ ✘`,
and only that set.

## Problem

The ASCII style guide offers two sets of marks with the same six meanings,
bracketed ASCII and glyphs, and requires a project to pick one: mixing them
makes a success read as a failure.

## Decision

We will use the glyph set throughout Vox, in the guide's fixed order, with the
heavy `✔` and `✘`. Colour, where shown, repeats the mark and never replaces it.

**Amended by ADR-0036:** this glyph set is Vox's go-to set of marks, not the
only one allowed. Reports of checks and changes, such as `vox doctor`'s and
`vox setup`'s, use bracketed words instead.

## Why

- Vox's output is read at a glance, often mid-task; one-column marks are
  quieter and narrower than three-column brackets.
- The glyphs come from old, widely covered Unicode blocks, which every
  terminal Vox targets renders.

## Tradeoffs

**Cons**
- Not ASCII: a terminal without the glyphs shows boxes.

## Revisit When

Vox's output is commonly read where these glyphs don't render.
