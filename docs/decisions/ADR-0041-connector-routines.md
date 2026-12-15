---
type: decision
title: Turn Voice Control on and off through connector routines, starting with System Settings' window
decided: 2026-12-12
stage: draft
reopen_trigger: Apple fixes the Shortcuts action, System Settings' Voice Control page changes, or a routine that needs no window is proven.
---

# ADR-0041: Turn Voice Control on and off through connector routines, starting with System Settings' window

## Summary

The Voice Control connector turns Voice Control on and off through connector
routines, tried in order. The first, `system-settings-window`, presses the
switch on System Settings' Voice Control page through the Accessibility API,
out of sight.

## Problem

`vox on` and `vox off` must switch Voice Control without anyone opening System
Settings; that is the problem Vox grew out of. The Apple Shortcuts the prior
art used don't work on macOS 27 as tested so far: the "Set Voice Control"
action reports success and changes nothing, on and off
([voice-control-shortcut-failure.md](../design/voice-control-shortcut-failure.md)).
The cause isn't settled. It may be a bug Apple fixes, or something about how
they're built or run that we haven't found yet. Either way, any single way of
switching may stop working with a macOS release.

## Decision

- **Connector routines.** A connector can have several routines for the same
  capability, tried in order. Each routine first reads the observed state and
  does nothing if it already matches. A switch is done only once the observed
  state matches; if a routine fails, the next is tried. `vox doctor` reports
  which routines are available.
- **Voice Control's on and off use `system-settings-window` first,** and it
  stays as a fallback once better routines exist
  ([system-settings-window-routine.md](../design/system-settings-window-routine.md)).
  It:
  1. reads `CommandAndControlEnabled`, and stops if no change is needed;
  2. if System Settings isn't running, opens it at the Voice Control page with
     its link, hidden (`open -j`);
  3. if it is running with its window minimized or a dialog open, quits it and
     carries on as in 2;
  4. otherwise hides it, and navigates inside the hidden window by pressing
     buttons, never with the link, which reveals it;
  5. finds every element by fixed identifier, never by name:
     `com.apple.settings.accessibility`, `AX_FEATURE_VOICECONTROL` and
     `AX_VOICE_CONTROL_ENABLED`, waiting for each up to a time limit;
  6. presses the switch, and waits for `CommandAndControlEnabled` to change;
  7. leaves System Settings hidden.
- **Three settings**, defaults first:
  - `system_settings_window_on_start`: `hide` or `show`;
  - `system_settings_window_on_dialog`: `quit` or `stop`;
  - `system_settings_window_on_done`: `hide`, `show`, `close` or `restore`.
- **It runs in `vox-helper`,** using Vox.app's Accessibility permission
  (ADR-0028).

## Why

- It works on macOS 27, on and off, each press taking effect within 250 ms,
  without System Settings appearing or taking keyboard focus.
- Identifiers make it independent of the display language.
- Quitting a minimized or interrupted System Settings makes switching just
  work; what can be lost is only what was typed into a dialog not yet
  confirmed, and `stop` is there for anyone who minds.
- Several routines in order mean one breaking with a macOS release doesn't
  leave Vox unable to switch.

## Alternatives

- **The Apple Shortcuts "Set Voice Control" action:** not working on macOS 27
  as tested so far; still being investigated, and a candidate to come back as
  a routine.
- **The Accessibility Shortcut's menu (⌥⌘F5):** turns Voice Control on, but
  blurs every screen and announces itself.
- **The Accessibility Shortcut with only Voice Control ticked:** takes the menu
  away from the person's other features, and is untested from a program.
- **The newer "Update Voice Control" Shortcuts action:** untested; a candidate
  for a later routine.
- **Asking the person to switch it by hand:** what Vox exists to avoid.

## Revisit When

Apple fixes the Shortcuts action, System Settings' Voice Control page changes,
or a routine that needs no window is proven.
