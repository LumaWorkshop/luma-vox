---
type: decision
title: Organize Vox's commands in layers: tool, mode, role, in use, and phrases
decided: 2026-12-12
stage: provisional
reopen_trigger: A second command tool is in daily use, or a tool fills a role in a way these layers don't fit.
---

# ADR-0035: Organize Vox's commands in layers: tool, mode, role, in use, and phrases

## Summary

Vox's commands divide into layers, each answering one question with one
command: `vox tool` describes the tools, `vox mode` sets a tool's own mode,
`vox role` chooses which tool fills each role, `vox use` puts a role in use
(with `vox dictate` and `vox command` as its short forms), and phrases are
`<trigger> <role or action>`.

## Problem

Vox's command set grew one need at a time: `vox use <tool>` chose a
recognizer, `vox dictate` and `vox command` switched, and `vox mode` set
Voice Control's modes. Without a shared shape, each new tool or need, such as
a second command tool, Voice Control dictating, or Superwhisper's modes, would
add commands that overlap. And Voice Control's custom commands can't take
arguments, so every spoken choice costs a phrase of its own.

## Decision

- **Tool:** `vox tool [<tool>]` lists the tools Vox knows, or shows one:
  whether it's installed and running, the roles it can fill, and its modes.
  It only describes; `vox on` and `vox off` start and quit tools (ADR-0003).
  Tools have concrete names, such as `voice-control`, `superwhisper` and
  `talon`; "native" is a property (built into the operating system), not a
  name.
- **Mode:** `vox mode <tool> [<mode>]` sets a tool's own mode (ADR-0034).
- **Role:** two roles, `command` and `dictate`, each filled by one tool at a
  time; one tool may fill both. `vox role [<role> [<tool>]]` sets or shows
  them, and each is a setting (`role_command`, `role_dictate`). The built-in
  command tool fills the command role by default, and is the fallback when
  another fails.
- **In use:** `vox use <role>` puts a role in use, and does nothing if it
  already is (ADR-0021). `vox dictate` and `vox command` are its short forms.
  Each tool fills a role with its own means: for dictate, Superwhisper
  records, while Voice Control enters Dictation Mode.
- **Phrases:** `<trigger> <role or action>`, kept few: the roles, plus
  actions such as sleep. There's no `<trigger> use` phrase, and tools are
  chosen by typing. A mode or a second command tool gets a phrase only when
  there's a clear need.
- The same pair of words, `command` and `dictate`, names the roles, the
  commands, the phrases and `vox status`'s parts.

## Why

- Each question has one command, so a new tool adds names, not commands.
- Asking for what's already in use changes nothing, which "switch" didn't
  convey.
- Phrases cost a custom command each, so they're kept for what's said often.

## Alternatives

- **`vox use <name>` working out whether a name meant a tool, a mode or a
  microphone:** fewer commands, but ambiguous names, and phrases already give
  voice its shortcuts.
- **Roles set on `vox tool`:** that would mix describing a tool with choosing
  who does what.

## Revisit When

A second command tool is in daily use, or a tool fills a role in a way these
layers don't fit.
