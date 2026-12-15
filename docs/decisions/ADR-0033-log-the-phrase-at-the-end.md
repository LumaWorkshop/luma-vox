---
type: decision
title: Log the end of each dictation where Vox's phrase is, on by default
decided: 2026-12-12
stage: provisional
reopen_trigger: The words logged prove more than tuning needs, or people want the log free of any dictated text by default.
---

# ADR-0033: Log the end of each dictation where Vox's phrase is, on by default

## Summary

When Vox pastes a dictation, the activity log records what it removed as a
phrase, exactly as transcribed, what matched it, and the last three words
before trimming; or, when a phrase ended dictation and nothing was removed,
the last three words kept. It is a setting, `log_phrases`, on by default.

## Problem

Tuning the trigger word needs to know how its phrases are transcribed: which
were removed and by what, and which slipped through. ADR-0025 keeps dictated
text out of the activity log, so today each example has to come from the
person, after the fact, from memory.

## Decision

We will make one exception to ADR-0025. On the run that pastes a dictation,
the log line adds:

- `removed`: what was removed as a phrase, exactly as transcribed, with its
  punctuation; `by`: what matched each phrase's first word (`trigger`,
  `alias`, `near-miss` or `misheard-ending`); and `tail`: the last three words
  before trimming, with the punctuation and spaces in and after them;
- or, when a phrase ended the dictation and nothing was removed, `kept`: the
  last three words, as in `tail`.

Nothing else from the text is logged. It is the setting `log_phrases`
(`VOX_LOG_PHRASES`), on by default (ADR-0031); off, the log holds no
dictated text at all.

## Why

- These words are where Vox's phrase is, and they're what tuning needs:
  `removed` shows each mishearing caught, `kept` each one that slipped
  through, so `vox-trigger-tune` can suggest aliases and fixes from the log.
- Three words is the least that shows a phrase and what came before it, which
  decides whether it stands apart, and a trigger word transcribed as two
  words. A fourth adds only more of the person's text.
- Punctuation is kept exactly, since it decides whether a phrase stands apart.
- The log stays on the person's computer, and one setting turns it off.

## Tradeoffs

**Cons**
- When the dictation tool misses a phrase entirely, `kept` holds the last
  three words the person dictated.
