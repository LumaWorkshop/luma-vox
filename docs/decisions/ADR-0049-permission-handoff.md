---
type: decision
title: Typed vox on and vox off have the Vox app run the System Settings step, through a permission handoff
decided: 2026-12-16
stage: draft
reopen_trigger: The handoff proves slow or unreliable, or macOS gains a way for a command-line program to hold Accessibility on its own.
---

# ADR-0049: Typed vox on and vox off have the Vox app run the System Settings step, through a permission handoff

## Summary

When `vox on` or `vox off` isn't already running inside the Vox app, it makes
a **permission handoff**: it hands the `system-settings-window` step to the
Vox app with a one-time **handoff ticket**, so the Vox app is the only app
that needs Accessibility.

## Problem

`vox-helper` gets its Accessibility permission from the app that started it
(ADR-0028). Spoken, that's the Vox app, which `vox setup` asks to be allowed.
Typed in a terminal, or run by a script or agent, it's the terminal, which
nothing asks for, so the switch fails
([issue](../issues/typed-commands-need-terminal-permission.md)).

## Decision

- **When:** every time `vox on` or `vox off` reaches the
  `system-settings-window` step and wasn't started by a link, it makes a
  permission handoff. This covers commands typed in a terminal and those run
  by scripts and agents. Started by a link, it runs the step directly, as
  now.
- **How:** it writes a handoff ticket, a random value, to a file in Vox's
  state folder that only the person can read, then opens
  `vox://settings-window?on=1&ticket=<value>` with `open -g`. The Vox app
  passes the link to `vox`, which runs the step with the Vox app's
  permission.
- **Who may:** the link runs only with a handoff ticket that matches, hasn't
  been used, and is less than 10 seconds old; the ticket is deleted when
  used. Without one, Vox refuses the link like any other it doesn't accept
  (ADR-0020).
- **The result:** the linked `vox` writes the step's result, success or the
  exact failure, beside the ticket. The typed command waits for it, up to the
  routine's own time limit plus 5 seconds, and reports it as if it had run
  the step itself. With no result in time, it says the Vox app didn't answer,
  and to run `vox doctor`.
- **Scope:** the System Settings step first. Pasting, the other step that
  needs Accessibility, can use a permission handoff when a typed command
  needs it.

## Why

- One permission, for one app, asked once by `vox setup`, whichever terminal,
  script or agent runs `vox`.
- Narrower than granting a terminal Accessibility, which covers every
  program run in it.
- Typed and spoken switches behave the same.
- It costs about 0.1 s: a link the Vox app handles took about 100 ms, and
  300 ms the first time.

## Alternatives

- **Grant the terminal Accessibility:** no code, but a second permission per
  terminal, broader than Vox needs, and easy to miss.
- **Ask for the terminal's permission when it's missing:** macOS can show its
  prompt, but it's still a second, broader permission.
- **Hand the whole `vox on` or `vox off` to the Vox app:** fewer special
  cases, but passing every flag and its output through a link is more to get
  right than one step.
- **No handoff ticket:** any program could open the link and turn Voice
  Control on, so it could start listening.
- **Other names:** "app handoff" could be read as Vox handing your voice from
  one app to another, its main job; "accessibility handshake" suggests a
  two-way exchange, and ties the name to one permission.

## Revisit When

The handoff proves slow or unreliable, or macOS gains a way for a
command-line program to hold Accessibility on its own.
