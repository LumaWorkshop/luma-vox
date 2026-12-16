---
name: vox-walkthrough
description: Walk someone through Vox step by step, from setup to switching between commands and dictation by voice, checking that each step works. Use when someone is new to Vox, wants to learn what it does, or wants to check that it all still works.
---

# Walk through Vox

Vox lets someone move between Voice Control, for commands, and Superwhisper,
for dictation, by voice. This walkthrough teaches it one step at a time, in
the order it's learned, and checks each step works before moving on. Terms
are `docs/glossary.md`'s; every setting is in `docs/settings.md`.

**How to run each step:** say in a sentence or two what the step is for, give
the person one thing to do, then check the result yourself, with
`vox status`, `vox status --json` or the activity log
(`~/.local/state/vox/activity.log`). Don't take "it worked" as the check.
If a step fails, stop there: explain what the check showed, and help fix it
before going on (`/vox-trigger-tune` helps with phrases). At the end, list each
step as passed or failed.

The trigger word below is `luma`, the default. If the settings file
(`~/.config/vox/config.toml`) sets another `trigger`, use that instead.

Never copy what the person dictates into a file or a message; the checks
need only the log, which holds no dictated text beyond the phrase at the end.

## 1. See where things stand

Run `vox status`. Explain each part: the command recognizer (Voice Control),
dictation (Superwhisper), and the background app that phrases reach Vox
through.

**Check:** `vox` shows `status on`. Otherwise, follow the messages
underneath it: each says what's off and how to fix it.

## 2. Set Vox up

Run `vox setup`. Explain what it lists: the Vox app, `vox-helper` for
pasting, Vox's Superwhisper mode, and the settings file. Then have the person
add each phrase it prints in System Settings > Accessibility > Voice Control
> Commands, with When using Any App and Perform Open URL, and allow anything
macOS asks.

**Check:** running `vox setup` again says everything is unchanged, and
`vox doctor` ends "All checks passed". If it doesn't, each `[problem]` or
`[warning]` line says what's wrong, with the command that fixes it under it.

## 3. Dictate, then go back to commands

Have the person open a text editor, say "luma dictate", say a sentence, then
say "luma over".

**Check:** the log's last two lines are `vox link vox://dictate` with outcome
`Dictating`, and `vox link vox://over` with "pasted N characters". Ask
whether the sentence appeared without "luma over", followed by a space.

Explain: "luma command" does the same as "luma over"; Vox removes the phrase
from the end of the text, and puts Voice Control back in Command Mode.

## 4. The clipboard is kept

Have the person copy some text, then do step 3 again, then press ⌘V.

**Check:** ⌘V pastes what they copied, not the sentence: Vox pastes through
the clipboard and puts it back afterwards.

## 5. When the phrase is misheard

Explain that Superwhisper hears the phrase too and may write it differently,
such as "Luna over", and that smart trim removes it anyway. Show it in the
terminal:

```bash
echo "How are you? Luna over." | vox trim
echo "This is test number three. Boomer over." | vox trim --ended-by-phrase
```

**Check:** both print the sentence without the phrase. The log's `removed=`
and `by=` on each paste show what Vox removed and why.

## 6. Sleep and wake

Have the person say "go to sleep" to Voice Control, run `vox status`, then
say "wake up" and run it again.

**Check:** `vox` shows `status asleep`, then `status on`. If waking takes a few
tries, that's Voice Control's phrase, not Vox.

## 7. What status sees

Have the person turn Voice Control off, run `vox status`, turn it back on;
then quit Superwhisper, run it, and open Superwhisper again.

**Check:** each time, `vox status` reports that part off, and Vox itself as
partly on, with a message saying what to do, then on again.

Turned back on, Voice Control may start in Dictation Mode rather than Command
Mode, which `vox status` can't see. Say "luma over", or run `vox command`, to
put it back.

## 8. Make it yours

Open the settings file and walk through its settings: the trigger word and
aliases, pasting, smart trim, and logging. Point to `/vox-trigger-tune` for
when a phrase is misheard often.

**Check:** none; ask whether anything should be changed.
