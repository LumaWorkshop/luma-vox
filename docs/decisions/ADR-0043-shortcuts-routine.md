---
type: decision
title: Install Vox's Apple Shortcuts, as a routine only maintainers run for now
decided: 2026-12-12
stage: draft
reopen_trigger: Apple's "Set Voice Control" action works again, or installing the Shortcuts costs people more than it gives.
---

# ADR-0043: Install Vox's Apple Shortcuts, as a routine only maintainers run for now

## Summary

`vox setup` installs two Apple Shortcuts, "Vox Voice Control On" and "Vox
Voice Control Off", and Vox has a `shortcuts` connector routine that runs
them. `vox on` and `vox off` don't use it unless asked with `--routine
shortcuts`, because Apple's action doesn't work on macOS 27; maintainers run it
from time to time to see whether it does again.

## Problem

Apple's "Set Voice Control" action reports success and changes nothing on
macOS 27
([voice-control-shortcut-failure.md](../design/voice-control-shortcut-failure.md)).
It may work again after an update, and a Shortcut is the one route that needs
no window. Having it ready means that when it works, it can be promoted without
building anything.

## Decision

- **`vox setup` installs the two Shortcuts when they're missing:** it builds,
  signs and opens each, then waits up to a minute for the person to click Add,
  checking with `shortcuts list`. Ones already there are left alone.
- **The `shortcuts` routine** runs the right Shortcut with `shortcuts run`,
  bounded, ignoring its exit status, and leaves the check to the observed state
  (ADR-0041).
- **`vox on` and `vox off` use only `system-settings-window`** by default.
  `--routine <name>` uses that routine alone, for maintainers testing one.
- **`vox doctor`** checks both Shortcuts are installed; a missing one is a
  warning, since nothing depends on it yet.
- **`vox uninstall`** says how to remove them, as no program can.
- **The `vox-test-run` skill** runs `vox off` and `vox on` with
  `--routine shortcuts`, so a fix from Apple is noticed.

## Why

- Ready the moment Apple's action works, with nothing to build then.
- No cost in everyday use: the routine doesn't run unless asked.
- One flag lets each routine be tested on its own.

## Alternatives

- **Shortcuts first in the order:** every switch would wait for a failing
  Shortcut before falling back.
- **Not installing them until the action works:** nothing to click now, but
  nothing ready either.

## Revisit When

Apple's "Set Voice Control" action works again, or installing the Shortcuts
costs people more than it gives.
