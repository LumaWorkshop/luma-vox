---
type: decision
title: Trim Vox's phrases only from the end of dictated text, by a rule Vox owns
decided: 2026-12-11
stage: provisional
reopen_trigger: The rule trims real text, misses misheard phrases often enough to matter, or the dictation tool can no longer run it.
---

# ADR-0026: Trim Vox's phrases only from the end of dictated text, by a rule Vox owns

## Summary

Vox removes the phrase that ended dictation, and near-misses of it, from the
very end of the dictated text, with a predictable rule in a `vox` command, and
never touches anything in the middle.

## Problem

With the awake guard, the phrase that ends dictation is typed with the text
(R5), often misheard. Removing it with a dictation tool's AI instructions works
but needs a paid feature and a cloud model, can vary, and can't be tested.

`<trigger>` is the trigger word: a setting, "luma" by default (ADR-0004).

## Decision

We will trim with a rule in a `vox` command that reads text and writes it
back: while the last two words are a phrase that ends dictation (the last
`over` or `command`, the one before the trigger word or a near-miss of it: no
shorter, and one letter different for a word of up to five letters, two for
longer), remove them and any comma, semicolon, colon or dash left dangling, and
keep the full stop, question mark or exclamation mark that ended the phrase
if what's left has none, so "… with you, Luma Over? Luma Over." becomes
"… with you?".

**The misheard ending.** When Vox knows a spoken phrase ended the dictation
(it ran from a phrase's link), the last two words are known to be a phrase
however the dictation tool transcribed them, since the command recognizer and
the dictation tool hear the same speech differently. Then the last phrase's
first word is also removed if the phrase stands apart from the sentence: its
own sentence, the start of the text, or set off by a comma, semicolon, colon
or dash. So "Three. Boomer over." becomes "Three.". Any phrase before the last
is held to the stricter rule, so "Game over. Boomer over." keeps "Game over.".
Run on its own, `vox trim` doesn't know a phrase ended the dictation unless
given `--ended-by-phrase`.

Near-misses and the misheard ending are each a setting, and smart trim turns
both on or off together (ADR-0031); all are on by default. The rule is
described with examples in
[clean-text-options.md](../design/clean-text-options.md). For Superwhisper,
Vox runs it itself: Superwhisper doesn't paste, and Vox pastes the trimmed
transcript (option 4 there), since Superwhisper doesn't run a mode's script.

The dictation tool's AI instructions are supported as an alternative or
fallback, for when the script can't run or a person prefers them, held to the
same rule: only the end, never the middle.

Vox never removes a phrase from the middle of the text. A phrase said there
by mistake stays, like any other slip.

## Why

- Only the end is where the phrase that ends dictation lands, so only the end
  needs trimming; anything else risks removing words the person meant.
- A rule in Vox is the same every time, covered by Vox's tests, runs on the
  machine (R16), costs nothing, and works with any dictation tool.
- Near-misses of one letter, never shorter than the trigger word, catch what
  early tests saw ("Luna", "Lumba") without matching ordinary words such as "ox"
  for "vox".

## Alternatives

- **The dictation tool's AI instructions as the main way:** catches odder
  mishearings, but needs Superwhisper Pro and a cloud model, varies, and can't
  be tested; its one further advantage, removing phrases mid-text, is excluded
  by this decision. Kept as the alternative or fallback.

## Tradeoffs

**Cons**
- A mishearing further from the trigger word than a near-miss stays in the
  text.
- Real text that happens to end with something like "Luna over" would be
  trimmed.

## Revisit When

The rule trims real text, misses misheard phrases often enough to matter, or
the dictation tool can no longer run it.
