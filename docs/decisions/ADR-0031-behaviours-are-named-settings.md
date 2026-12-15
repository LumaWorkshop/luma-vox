---
type: decision
title: Make each judgement call a named setting, with features that bundle them
decided: 2026-12-12
stage: provisional
reopen_trigger: The settings grow too many to read in one list, or bundles start to overlap.
---

# ADR-0031: Make each judgement call a named setting, with features that bundle them

## Summary

Each behaviour that is a judgement call is a setting named for what it does,
with a named default in the code. A feature people turn on and off, such as
smart trim, bundles several of them and sets their defaults; each one's own
setting wins over the bundle. Every setting is listed in
[settings.md](../settings.md).

## Problem

How Vox trims and pastes rests on judgements that may prove wrong for some
voices, recognizers or apps: whether to trim near-misses of the trigger word,
whether to trim a misheard phrase, whether to add a space after pasting.
Hard-coded, each can only be changed by changing Vox. Named loosely, such as
"smart", a setting says that something clever happens but not what, and
can't be reasoned about once behaviours are layered.

## Decision

We will make each behaviour that is a judgement call, one we might tune,
compare or turn off, a setting named for exactly what it does
(`trim_near_misses`, `trim_misheard_ending`, `paste_trailing_space`), read in
ADR-0022's order, with its default as a named constant in the code. The code
names each behaviour the same way.

A name that promises a result rather than a mechanism, such as smart trim, is
only for a feature people turn on and off. It bundles specific behaviours: it
sets the default for each, and each behaviour's own setting, when set, wins
over it. So `smart_trim = false` with `trim_misheard_ending = true` trims a
misheard ending but not near-misses.

A detail nobody would want different stays fixed, so the list stays readable;
it can become a setting when a reason appears. Every setting is listed in
`docs/settings.md`, with its names, default and what it does.

## Why

- A behaviour that can be switched off on its own can be tested, compared and
  blamed on its own when something is trimmed wrongly.
- Specific names say what will happen; a bundle gives people one switch
  without hiding what it switches.
- Defaults as named constants are found in one place and change in one place.

## Alternatives

- **Hard-code the behaviours:** simplest, but every change needs a new Vox.
- **One "smart" switch with nothing underneath:** easy to explain, but its
  behaviours can't be told apart or tuned.
