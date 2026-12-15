---
type: decision
title: Have Voice Control's custom commands open vox:// links, handled by a background Vox app
decided: 2026-12-11
stage: provisional
reopen_trigger: The link route proves slow or takes focus, or Voice Control gains a way to run a command directly.
---

# ADR-0020: Have Voice Control's custom commands open vox:// links, handled by a background Vox app

## Summary

Each of Vox's Voice Control custom commands opens a `vox://` link, such as
`vox://dictate` or `vox://mode?tool=voice-control&mode=spelling`, and a small
background-only Vox app that `vox setup`
installs receives the link and runs `vox` by its full path.

## Problem

Voice Control's custom commands can press a keystroke, run a Shortcut, open a
URL, open a file or app, paste text, or choose a menu item; none runs a
program or an AppleScript directly. Whatever runs `vox` mustn't take focus,
or the dictation tool's paste lands in the wrong place, and doesn't get the
shell's `PATH`.

## Decision

We will have `vox setup` build and install a background-only app (an
AppleScript app with `LSBackgroundOnly`) at `~/Applications/Vox.app`
(ADR-0014) that handles the `vox` link scheme. Each phrase's custom command is of type URL
and opens `vox://<command>`; the app passes the link to the `vox` it was
built for, by full path, which checks the link against the commands a link may
run.

A link carries its command's arguments and flags as query parameters, each
named as the command's help names it: `vox mode <tool> [<mode>]` takes `tool`
and `mode`, so `vox mode voice-control spelling` is
`vox://mode?tool=voice-control&mode=spelling`, and
`vox dictate --switch-timeout 3000` is `vox://dictate?switch-timeout=3000`.
`vox` checks each parameter the way the typed command checks its argument or
flag, and refuses any it doesn't know, so a link can do nothing its typed
command couldn't. Free text, such as what `vox trim` reads, never comes in a
link.

`vox doctor` checks the app is registered and the path still exists.

`vox setup` rebuilds the app only when what it would build differs from what
is installed, because the app is signed on this machine and each rebuild gives
it a new signature, and macOS ties permissions such as Accessibility to the
signature.

## Why

- One app serves every phrase, and a URL is the simplest custom command for
  `vox setup` to install.
- A background-only app never comes to the front, so focus stays where the
  person is working
  ([results](../design/voice-control-options.md#results)).
- The full path doesn't depend on the shell's `PATH`.

## Alternatives

- **An AppleScript per phrase:** custom commands can't run one.
- **A Shortcut per phrase:** each must be imported and approved by hand, and
  `shortcuts run` can hang. Kept as the fallback; the prior-art `hands-free`
  script used it.
- **An app per phrase, opened as a file:** several apps to keep for no gain.
- **Arguments as path segments**, such as `vox://mode/voice-control/spelling`:
  shorter and like the typed command, but the values are unnamed and
  order-dependent, and flags would still need a query.

## Tradeoffs

**Cons**
- An app bundle to build, sign and register, and to remove on undo
  (ADR-0016).
- Any program or web page can open a `vox://` link, so the links `vox`
  accepts are limited to the switches a phrase runs.

## Assumptions

- A permission granted to the app, such as Accessibility for the menu route
  (ADR-0006, way 1), survives as long as the app isn't rebuilt. To be checked
  when Vox first sleeps and wakes Voice Control through its menu.

## Revisit When

The link route proves slow or takes focus, or Voice Control gains a way to
run a command directly.
