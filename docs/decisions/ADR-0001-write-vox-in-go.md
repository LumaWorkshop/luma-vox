---
type: decision
title: Write Vox in Go
decided: 2026-12-10
stage: provisional
reopen_trigger: Most of Vox's code turns out to be native macOS calls rather than coordination.
---

# ADR-0001: Write Vox in Go

## Summary

Vox stays a Go program.

## Problem

The scaffold is Go. Python was offered as an alternative, since much of the
prior art is scripts.

## Decision

We will keep writing Vox in Go.

## Why

- Go builds one binary per platform with no runtime to install, which suits a
  tool people put on their path and run from voice commands.
- It cross-compiles for macOS, Windows and Linux from one machine, which keeps
  later platforms cheap (R18, R20).
- The scaffold, its packages and its tests already exist in Go.

## Tradeoffs

**Cons**
- Native macOS features (state messages, the Accessibility API) need Swift
  helpers or cgo; Python would need its own bridge too.

## Revisit When

Most of Vox's code turns out to be native macOS calls rather than coordination.
