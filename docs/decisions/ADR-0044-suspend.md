---
type: decision
title: Suspend the command recognizer with vox suspend and vox resume
decided: 2026-12-13
stage: draft
reopen_trigger: Vox gains a reliable way to sleep and wake Voice Control from the command line, which could take over pausing on request, though not guarding dictation; or Voice Control's catalogue or settings change shape, or suspend misses commands in practice.
---

# ADR-0044: Suspend the command recognizer with vox suspend and vox resume

## Summary

Suspended means the command recognizer listens but acts only on the permitted
commands, filtering every other, whichever voice system or extension provides
it; asleep, it doesn't listen at all, except for its wake phrase. Suspend does two jobs: pausing on request, which Voice Control's sleep
can't do from the command line without flashing its menu, and coming back only
with "Wake up"; and guarding dictation, so nothing dictated sets off a command
while Vox's phrases still end it.

`vox suspend`, or "luma suspend", switches off every one of the command
recognizer's own commands, so it stays on and listening but acts only on Vox's
phrases. `vox resume`, or "luma resume", puts them back exactly as they were.
It is a Vox state, suspended, alongside sleep and wake, not a replacement for
them ([suspend.md](../design/suspend.md)).

## Problem

Voice Control's own sleep comes back only with "Wake up", which is unreliable,
and Vox can only drive it through Voice Control's menu, which flashes on
screen. There was no way to stop Voice Control acting on speech while keeping a
reliable way back by voice.

## Decision

- **`vox suspend`** stops dictation first, pasting its text, as `vox command`
  does, then suspends the command role's tool. **`vox resume`** resumes it and
  puts it in Command Mode. The phrases are `<trigger> suspend` and
  `<trigger> resume`, added by `vox setup`.
- **Suspending is a capability of the command recognizer's connector.** For
  Voice Control:
  1. read the catalogue of built-in commands each time, from every language
     Voice Control has, plus, for each `_OSX` id, the id without the suffix,
     which is how System Settings stores it on a Mac, and add the person's own
     custom commands, those not opening a `vox://` link, which are filtered
     too;
  2. write a snapshot of those commands' current settings to the state
     directory, before changing anything;
  3. set every one to `Enabled = 0`, keeping anything else stored with it, in
     one write, then send "settings changed".
- **Resuming** puts back only the entries that still hold what Vox wrote:
  ones that had a setting get it back whole; ones that didn't are removed, in
  one write. Then the snapshot is deleted. Anything changed by anyone else
  while suspended is left alone.
- **While a snapshot exists, Vox is suspended:** `vox suspend` does nothing,
  so the real settings are never overwritten. `vox status` shows `suspended`.
- **The permitted commands** are `<trigger> resume`, `<trigger> command`,
  `<trigger> over` and `<trigger> shutdown`, the ones that end the suspension
  or get back to a working, recovered state. Every other command is filtered:
  heard, but not acted on; Vox logs a filtered Vox phrase, with the reason.
  The set may hold any command, whatever provides it, and changes only by
  decision. Voice Control keeps listening throughout; suspend changes what is
  acted on, not what is heard.
  - `resume` resumes, in Command Mode.
  - `command` stops any dictation, pasting its text, then resumes, in Command
    Mode, so it always gets back to a working state.
  - `over` stops any dictation, pasting its text, and stays suspended.
  - `shutdown` resumes, then turns everything off.
  - A filtered phrase, such as `<trigger> dictate`, changes nothing, and the
    log says why.
- **Suspend applies to voice only.** The recognizer still hears, and acts only
  on the permitted commands. Commands typed in a terminal or run by a program,
  such as `vox dictate` or `vox mode`, are never refused while suspended.
- **`vox on`, `vox off` and `vox uninstall` resume first,** so Voice Control
  is never left with its commands switched off.
- **`vox doctor`** checks that the catalogue can be read, and warns while Vox
  is suspended.

## Why

- No menu flash, and the way back is a Vox phrase, not "Wake up".
- Tested: by voice, built-in commands did nothing while Vox's phrase ran;
  suspending took 0.06 s and resuming 0.10 s, and the commands came back
  identical to a backup.
- Undoing only what Vox did, from a snapshot written first, survives a crash
  and never overwrites the person's own changes.
- An explicit list of the phrases that work while suspended leaves nothing to
  interpret when phrases are added later.

## Alternatives

- **Voice Control's sleep, through its menu (option 1):** flashes, and comes
  back only with "Wake up".
- **Restoring a whole backup on resume:** would overwrite changes made while
  suspended.
- **Switching off only some commands:** Voice Control then runs the
  next-best match, such as opening the Numbers app for "Show numbers".
- **Letting every Vox phrase work while suspended:** dictation could start
  while the person expected nothing to act on their speech.

## Revisit When

Vox gains a reliable way to sleep and wake Voice Control from the command line,
which could take over pausing on request, though not guarding dictation; or
Voice Control's catalogue or settings change shape, or suspend misses commands
in practice.
