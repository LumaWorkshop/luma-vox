---
type: decision
title: Name spoken phrases after where you end up
decided: 2026-12-11
stage: provisional
reopen_trigger: Proper recognition testing finds a trigger word that is rarer in dictation and harder to mishear than luma, or shows a phrase is misheard or triggered by dictation often enough to matter.
---

# ADR-0004: Name spoken phrases after where you end up

## Summary

Every phrase starts with a trigger word, "luma" (name pending) by default, names the state
it leads to, and matches a `vox` command: `<trigger> dictate`, `<trigger> command`, `<trigger> use voice-control`,
`<trigger> use talon`, `<trigger> sleep`, `<trigger> wake`, `<trigger> shutdown`.

In documents, phrases are written with `<trigger>` in place of the trigger word, so they stay true when the word changes.

## Problem

Phrases are said to a command recognizer that may also hear dictated text, so
they must be rare in normal speech, hard to confuse with each other, and safe
when misheard.  Different people may need different trigger words for optimal
usage.

## Decision

We will make each phrase a trigger word plus the destination, matching the
`vox` command it runs (except `<trigger> shutdown`, see ADR-0003). `<trigger> use <tool>`
chooses a command recognizer or dictation tool.

`vox command` also has an alias, `vox over`, spoken `<trigger> over`, for
ending dictation in the words of being done talking, as radio does. A
phrase's alias runs the same command and is a setting like the phrase.

The trigger word is a setting, "luma" by default (ADR-0022: `trigger` in the
settings file, `VOX_TRIGGER`, and `--trigger` on `vox setup`), and every
phrase is built from it, so changing one word changes them all. The trigger
word can have aliases, other words the recognizer hears it as, also a setting
(`trigger_aliases`, `VOX_TRIGGER_ALIASES`, `--trigger-alias`), with none by
default; each gets its own phrases, and `vox trim` treats each like the
trigger word. The rest of
each phrase can be changed too. `vox setup` installs the phrases from the
settings, so a change takes effect when it is run again.

**Amended by ADR-0035:** there's no `<trigger> use <tool>` phrase; tools are
chosen with `vox role`.

## Why

- A trigger word that rarely comes up in dictated text makes a two- or
  three-word phrase starting with it rarely fire by accident.
- "luma" is two open syllables, is the project's own name, and was recognised
  more often than "vox" in initial research attempts
  ([results](../design/voice-control-options.md#results)).
- A phrase that names a state is safe to repeat: `<trigger> dictate` while
  dictating does nothing, so a mishearing can't flip a state the wrong way, as
  a single start/stop toggle can.
- "dictate" and "command" share no sounds.
- One set of words for voice, typing and agents (R9).
- How well a word is recognised depends on the voice and the recognizer, so
  the trigger word has to be easy to tune.

## Alternatives

- **"vox" as the trigger word:** the default at first; in a first try Voice
  Control often suggested the phrase instead of running it. Not ruled out,
  and still available with `--trigger vox`.
- **`<trigger> start` / `<trigger> stop`:** "stop" is ambiguous about what it stops.
- **One toggle phrase:** a missed word inverts every later one.

## Tradeoffs

**Cons**
- The stop phrase is also heard by the dictation tool and may be typed (R5);
  Vox removes it before pasting (ADR-0026).
- Someone dictating about Vox itself can say a phrase by accident while
  Voice Control is awake.

## Revisit When

Proper recognition testing finds a trigger word that is rarer in dictation
and harder to mishear than "luma", or shows a phrase is misheard or triggered
by dictation often enough to matter. "luma" is a stopgap until then.
