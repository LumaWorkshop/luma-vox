---
type: decision
title: Report state with one status vocabulary
decided: 2026-12-11
stage: provisional
reopen_trigger: A part of Vox has a state the four values can't express.
---

# ADR-0009: Report state with one status vocabulary

## Summary

`vox status` reports every part with the same field names and one set of
values, `on`, `asleep`, `off` or `unknown`, as text for people and JSON for
programs.

## Problem

Vox has several parts (itself, the command recognizer, dictation, the
background service). Calling one "active", another "on" and a third "running"
makes the output harder to read and harder to program against, and a state
Vox can't read must never be guessed (R15).

## Decision

We will print:

```text
vox
  status     on

commands     Voice Control
  status     on
  mode       unknown

dictate      Superwhisper
  status     off
  app        on
  mode       vox

background   
  status     on

Voice Control's mode can't be read
  Vox puts it in Command Mode each time it returns to commands, but can't read it back
```

and, with `--json`:

```json
{
  "vox": {
    "status": "on"
  },
  "command": {
    "tool": "voice-control",
    "name": "Voice Control",
    "status": "on",
    "mode": "unknown"
  },
  "dictate": {
    "tool": "superwhisper",
    "name": "Superwhisper",
    "status": "off",
    "app": "on",
    "mode": "vox"
  },
  "background": {
    "status": "on"
  },
  "messages": [
    {
      "level": "note",
      "code": "command-mode-unreadable",
      "text": "Voice Control's mode can't be read",
      "reason": "Vox puts it in Command Mode each time it returns to commands, but can't read it back"
    }
  ]
}
```

- **One object per part** (`vox`, `command`, `dictation`, `background`), so
  every part is read the same way and each can grow fields of its own.
- **`status`** everywhere, valued `on`, `asleep`, `off` or `unknown`;
  `asleep` only where something can sleep.
- **`tool`** is what `vox use <tool>` takes; **`name`** is for people.
- **`mode`** is the tool's own mode (a tool mode): for Voice Control
  `command`, `dictation`, `spelling`, `number`, `swift` or `unknown`, as
  `vox mode` takes them (ADR-0034); for Superwhisper, its mode's key.
- **Dictation's `status`** is whether it is recording; **`app`** is whether
  its app is running.
- **`guard`**, the dictation guard (ADR-0006), joins dictation's fields once
  it is built.
- Each field is read just now, or `unknown`
  ([state-sources.md](../design/state-sources.md)).
- **`messages`** each have `level` (`error`, `warning` or `note`), a fixed
  `code`, `text`, `reason`, and `fix`, a command that runs as written. People
  see them as heading, detail and command.

**Amended by ADR-0035:** `tool` is what `vox role` and `vox mode` take, and the
dictation part is named `dictate`.

## Why

- One word and one set of values for every part means a reader learns them
  once, and a program checks one field.
- `unknown` as a value lets any reading admit it can't be read, without a
  separate field for each.
- `tool` matching `vox use` means the output can be fed back as a command.
- Messages carrying a runnable `fix` let an agent act without a second
  command.
- The plain text may change; the JSON is stable and only grows.

## Revisit When

A part of Vox has a state the four values can't express.
