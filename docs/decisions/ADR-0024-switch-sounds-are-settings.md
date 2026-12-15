---
type: decision
title: Let people notice the changes they'd care about, by sound or sight, and nothing else
decided: 2026-12-11
stage: provisional
reopen_trigger: The default sound proves hard to hear, stutters, or clashes with Voice Control's own sounds; or people turn cues off because there are too many, or miss a change they needed to notice.
---

# ADR-0024: Let people notice the changes they'd care about, by sound or sight, and nothing else

## Summary

Vox makes the changes people care about noticeable, with a short sound or a
visual cue, so they're never surprised, and stays quiet about everything that
should just work. The first cue is a sound when a switch completes, macOS's
Funk by default, and a setting.  And we do not want to add cues where cues 
already exist provided by the tools we're using.

## Problem

Hands-free, people can't glance at a terminal. If a switch goes unnoticed, or
fails unnoticed, their next words go to the wrong place: dictation acted on
as commands, or commands typed as text (R13). But a cue for every small thing
becomes noise: people learn to ignore it, or turn it all off and lose the
cues that matter. Being noticeable and being unobtrusive pull against each
other, and each cue has to earn its place.

## Decision

- **Cue what changes where your voice goes, or what needs you:** dictation
  turning on or off, sleep and wake, Vox turning on or off, and a switch that
  failed or can't be confirmed.
- **Stay quiet about what should be seamless:** pasting, restoring the
  clipboard, trimming, the steps inside a switch, retries, background checks,
  and asking for what's already the case (ADR-0021).
- **Keep each cue short and distinct:** one per change, unlike Voice
  Control's own sounds, and a failure doesn't sound like a success.
- **Make every cue a setting,** so anyone can choose their own or turn it off
  (ADR-0022). The sound is `VOX_SOUND` and `sound` in the settings file: a
  macOS system sound name, a path to a sound file, or `none`. It optionally
  plays when a switch completes, Funk by default. There's no flag, since
  nobody changes it for a single run. Visual cues, such as a notification,
  follow the same rules when they're built.

## Why

- Surprise is the failure that matters: words going somewhere unexpected is
  worse than a moment's noise.
- Cueing only what people care about keeps each cue meaningful, so they keep
  listening for it.
- Funk was chosen by ear from the macOS system sounds: short, and distinct
  from Voice Control's own mode-switch sweep. System sounds need no files
  shipped with Vox.

## Assumptions

- The sound stays clear while Voice Control lowers other audio during
  listening; short sounds may stutter as it does.

## Revisit When

The default sound proves hard to hear, stutters, or clashes with Voice
Control's own sounds; or people turn cues off because there are too many, or
miss a change they needed to notice.
