---
type: decision
title: Have vox setup add Vox's phrases to Voice Control itself
decided: 2026-12-12
stage: provisional
reopen_trigger: A macOS release changes how custom commands are stored, or Voice Control stops picking up the "settings changed" message.
---

# ADR-0039: Have vox setup add Vox's phrases to Voice Control itself

## Summary

`vox setup` writes Vox's phrases into Voice Control's custom commands itself,
backing them up first, instead of listing them to add by hand. Alias phrases
are added only with `--include-aliases`.

## Problem

Typing each phrase into System Settings is slow and easy to get wrong, and
has to be redone when the trigger word changes. Writing the commands directly
works: Voice Control uses them at once, after a "settings changed" message
([results](../design/installing-phrases-options.md#results)).

## Decision

- **`vox setup` adds or fixes the trigger word's phrases** (`<trigger> dictate`,
  `<trigger> command`, `<trigger> over`), each opening its `vox://` link, and
  lists each one as `[added]`, `[updated]` or `[unchanged]` (ADR-0036). It
  removes duplicates of a phrase, keeping one.
- **It changes only commands that open `vox://` links,** and only the phrases
  it lists. The person's other commands are never touched. It backs up the
  commands before any change (ADR-0038), and makes no backup when nothing
  changes.
- **`--include-aliases` also adds each alias's phrases.** Without it, setup
  adds only the trigger word's, since an alias's phrases matter only if Voice
  Control mishears the trigger word. Aliases are used for trimming either way.
- **It writes through `defaults`,** then sends
  `DictationIMNotificationClientCommandSettingsChanged`. When it changed
  anything, it says to close and reopen Voice Control's Commands window, which
  doesn't refresh itself.
- **If writing fails,** it lists the phrases to add by hand, as before.

## Why

- No typing, nothing to get wrong, and a trigger word change is one command.
- Touching only Vox's own phrases, after a backup, keeps the person's
  commands safe.
- Alias phrases on request keep Voice Control's list short for the many who
  never need them.

## Alternatives

- **Listing the phrases to add by hand:** always works, but slow and
  error-prone. It's kept as the fallback.
- **An import file:** Voice Control does the writing, but it's an extra step,
  and it's untested.
- **Always adding alias phrases:** simpler, but it fills the list for no gain
  unless the trigger word is misheard.

## Revisit When

A macOS release changes how custom commands are stored, or Voice Control stops
picking up the "settings changed" message.
