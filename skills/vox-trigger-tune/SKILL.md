---
name: vox-trigger-tune
description: Help tune Vox's trigger word, the activation word every phrase starts with. Use when a Vox phrase was typed into dictated text, words someone meant were trimmed away, or Voice Control didn't run a phrase.
---

# Tune the trigger word

Every Vox phrase starts with the trigger word (`luma` by default), so how
well it is heard, and how well Vox removes it from dictated text, decides
how well Vox works by voice. This skill finds what went wrong and fixes it
with the smallest change that works, in this order:

1. **A setting:** an alias for a word the trigger is often heard as, or one
   trimming behaviour on or off. See `docs/settings.md`.
2. **A phrase in Voice Control:** when Voice Control itself misses or mishears
   the phrase.
3. **The trim rule, in code:** only when no setting can fix it, and only in
   this repository.

Terms are `docs/glossary.md`'s.

## 1. Get the example

Start with the activity log, `~/.local/state/vox/activity.log`. It shows which
phrases ran and what each paste did, and, unless `log_phrases` is off, the end
of each dictation where Vox's phrase is (ADR-0033):

- `removed="Boomer over." by=misheard-ending tail="three. Boomer over."`: a
  phrase was removed. `by` says what matched it, and `tail` is the last three
  words before trimming.
- `kept="jungle Boomer over."`: a phrase ended dictation but nothing was
  removed, so the phrase was probably typed.

Look for patterns across many lines: a word often removed as a near-miss or
misheard ending is a candidate alias, and every `kept` is a slip to explain.
Nothing else of the text is logged, so for anything beyond the last three
words, or a run with no line at all, ask the person what was said and exactly
what was typed.

Read the settings in effect: the settings file
(`~/.config/vox/config.toml`) and any `VOX_` variables. Phrases run Vox
through the Vox app, which doesn't see shell variables, so for phrases only
the file counts.

## 2. Find which kind of problem it is

**A phrase was typed into the text.** Vox didn't remove it. Reproduce it:

```bash
printf '%s' 'This is test number three. Boomer over.' | vox trim --ended-by-phrase
```

Leave out `--ended-by-phrase` if the dictation wasn't ended by a phrase.

- **The first word is a word the trigger word is often heard as** ("Uma" for
  "luma"): add it as an alias, `trigger_aliases = ["uma"]`. An alias is
  trimmed like the trigger word, and `vox setup` gives it phrases of its own
  for Voice Control.
- **A trimming setting is off**, `smart_trim`, `trim_near_misses` or
  `trim_misheard_ending`: say what turning it back on would do.
- **The phrase is run into the sentence** ("…the game Boomer over"), so it
  doesn't stand apart and its first word isn't like the trigger word: a
  setting can't fix it. Consider an alias, then a change to the rule.

**Words the person meant were removed.** Find which behaviour removed them by
rerunning with each turned off:

```bash
printf '%s' "$text" | VOX_TRIM_NEAR_MISSES=off vox trim --ended-by-phrase
printf '%s' "$text" | VOX_TRIM_MISHEARD_ENDING=off vox trim --ended-by-phrase
```

Suggest turning that one behaviour off, saying what it will stop removing
too. Leave smart trim itself on if the other behaviour is still wanted.

**Voice Control didn't run the phrase.** There's no line for it in the
activity log.

- Check the custom command exists and opens the right link: `vox setup`
  prints every phrase and its link.
- If Voice Control repeatedly hears the trigger word as another word, add
  that word as an alias, run `vox setup` again, and add the new phrases it
  prints in Voice Control.
- If one phrase is missed more than others, such as `<trigger> dictate`,
  that is known and scheduled for later (roadmap phase 7, and
  `docs/design/trigger-word.md`). Note it there rather than working around it.
- If no alias helps, the trigger word itself may be the problem: it is the
  `trigger` setting, and phase 7 chooses the default.

## 3. Make the change

**A setting.** Show the exact line to add or change in the settings file and
what it will do, and change the file only once the person agrees. After a
change to `trigger` or `trigger_aliases`, run `vox setup` and point out any
new phrases to add in Voice Control. Then check with `vox trim` that the
example now comes out right.

**The trim rule,** in this repository only, as a proposal:

1. Add the example to `internal/trim/trim_test.go` and show it failing.
2. Add a case that must not be trimmed: the nearest ordinary sentence the
   change could wrongly catch, such as "The game is over."
3. Change `internal/trim/trim.go` as little as possible. A new behaviour is
   a field of `trim.Rule` named for exactly what it does, and a setting of its
   own, with a default and a place under smart trim if it trims a misheard
   phrase (ADR-0031): its `VOX_` variable, its settings-file key, the starter
   file in `internal/settings/settings.go`, and a row in `docs/settings.md`.
4. Run `scripts/check`.
5. Add the example to the rule's examples or the sound-alikes table in
   `docs/design/clean-text-options.md`, and update ADR-0026 if the rule
   itself changed.
6. Propose the change with the before and after for the example, and commit
   only once it's agreed.

Text written into the repository is public. Ask before committing someone's
own words; an invented sentence with the same shape usually serves as well.
