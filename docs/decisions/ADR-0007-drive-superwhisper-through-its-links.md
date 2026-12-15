---
type: decision
title: Drive Superwhisper through its links, opened in the background
decided: 2026-12-11
stage: provisional
reopen_trigger: Superwhisper's CLI opens its links without taking focus, or Superwhisper changes its links.
---

# ADR-0007: Drive Superwhisper through its links, opened in the background

## Summary

Vox starts and stops Superwhisper by opening `superwhisper://record/start` and
`superwhisper://record/stop` with `open -g`.

## Problem

Vox needs to start and stop recording reliably. Superwhisper's hotkey is a
toggle, and its CLI opens the same links in a way that takes focus, so the
paste fails.

## Decision

We will open the record links with `open -g`, through the external-command
interface. Superwhisper needs no special setup; its default mode works.

## Why

- Tested on a Mac with Superwhisper 3.7.0: each link is safe to repeat
  (start sent twice gave one recording), and opened with `-g` the text lands
  in the focused field.
- Separate start and stop can't get out of step, unlike a toggle.
- Opening the link starts Superwhisper if it isn't running.

## Alternatives

- **The CLI:** takes focus, so the paste fails; it works only behind a
  wrapper that forces `-g`.
- **The hotkey:** a toggle, and needs keystrokes sent.

## Revisit When

Superwhisper's CLI opens its links without taking focus, or Superwhisper
changes its links.
