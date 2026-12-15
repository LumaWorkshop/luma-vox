# Keeping phrases out of dictated text

Phase 2 of the [MVP roadmap](mvp-roadmap.md) must stop Vox's phrases from
being typed (R5). This document lists the ways to do it with Superwhisper, and
what is still untested. It records options, not a choice.

Checked: 2026-12-11, with Superwhisper 3.7.0 on macOS 27. Terms are the
[glossary](../glossary.md)'s; `<trigger>` is the trigger word, "luma" by
default (ADR-0004).

## The problem

With the awake guard, Voice Control hears the phrase that ends dictation
while Superwhisper is still recording, so Superwhisper types it too. Phase 1
showed this every round ([results](mvp-roadmap.md#results)):

- the phrase that ends dictation is typed at the end of the text, such as
  "… Luma Command.";
- misheard forms are typed too, such as "Lumba Command" or "Luna Command",
  so removing only the exact phrase isn't enough;
- a phrase said by mistake during dictation, such as `<trigger> dictate`, is
  typed where it was said.

## What a Superwhisper mode holds

Superwhisper keeps each mode as a JSON file in
`<appFolderDirectory>/superwhisper/modes/`. The fields that matter here:

| Field | What it does | Relevance |
|---|---|---|
| `prompt` | The mode's AI instructions | Where "remove a trailing `<trigger> over`, or anything that sounds like it" would go. Catches misheard forms. |
| `languageModelID` | Which AI model applies the instructions | Instructions need one, which is a Superwhisper Pro feature. The models offered so far are cloud models (R16). |
| `script`, `scriptEnabled` | Apparently a script run on the result | If it does what its name suggests, Vox could trim the phrase with a plain, predictable script: no AI, possibly no Pro, nothing sent anywhere. Untested. |
| `key` | The mode's ID | Must have no spaces: switching to a key with a space silently fails ([dictation tools](dictation-tools.md#results)). |
| `activationApps` | Switches to this mode automatically in the given apps | Matters for how Vox's mode coexists with a person's own (below). |

## Options

| # | Option | Catches misheard forms | Needs | Status |
|---|---|---|---|---|
| 1 | A Vox Superwhisper mode with AI instructions | Yes | Superwhisper Pro, an AI model, likely in the cloud | Untested here; known to work as an approach |
| 2 | A Vox Superwhisper mode with a script | Partly, by loose matching | That `script` runs on the result | **Not available:** the field didn't run ([results](#results)) |
| 3 | Both: the script, plus AI instructions where available | Yes, with Pro | As 1 and 2 | Not available, as 2 |
| 4 | **Vox pastes the trimmed text itself** | Near-misses, by the rule | The Accessibility permission | **Recommended;** shown to work by Macrowhisper |
| 5 | Superwhisper's text replacements | Only forms listed by hand | Nothing extra | Replaces anywhere, not only at the end |

### 1. A Vox Superwhisper mode with AI instructions

A Superwhisper mode Vox sets up for every
user, whose instructions remove the phrases that start, end or switch
dictation, including misheard forms.

- **Would give:** clean text, even when the phrase is misheard.
- **Catch:** needs Superwhisper Pro and an AI model; the models offered are
  cloud models, which conflicts with R16 (speech processed on the machine).
  An AI can occasionally change words it shouldn't.

### 2. A Vox Superwhisper mode with a script

The same mode, with `script` trimming the text instead of instructions.

- **Would give:** predictable trimming, with no AI, possibly no Pro, and
  nothing sent anywhere.
- **Catch:** a script matches patterns rather than meaning, so misheard forms
  need loose matching, such as removing the last two words when the last is
  a phrase's final word ("over", "command"). That risks trimming real text
  that happens to end that way. What the field does is untested.
- **Test first:** a throwaway test mode with a script that changes the text
  visibly, used once, without touching anyone's own modes.

The trimming rule (ADR-0026), run as `vox trim`, so it is written and tested
in Vox whichever way it is run:

1. Note the marks at the very end that end a sentence, if any: full stops,
   question marks, exclamation marks and ellipses. Case is ignored
   throughout.
2. If the last two words are a Vox phrase, the last being the final word of a
   phrase that ends dictation (`over`, `command`) and the one before it the
   trigger word or a near-miss of it ("Luna", "Lumba", "Loma"): no shorter
   than the trigger word, and one letter different for a word of up to five
   letters, two for a longer one, so "ox" doesn't count for "vox",
   ignoring case and any punctuation between them, remove them, and any
   comma, semicolon, colon or dash left dangling.
3. If what's left doesn't already end a sentence (looking past closing quotes
   and brackets), put back the marks noted in step 1, all of them, such as
   "??" or "…", so the sentence the phrase ended keeps its ending.
4. Repeat while the end is still a Vox phrase.

| Dictated | Result |
|---|---|
| "This is round three. Luma Command." | "This is round three." |
| "How are you? Luma over." | "How are you?" |
| "Hi there, luma over." | "Hi there." |
| "Okay. Lumba Command, Lumba Command." | "Okay." |
| "What's going on with you, Luma Over? Luma Over." | "What's going on with you?" |
| "Welcome to the jungle, Luma Over." | "Welcome to the jungle." |
| "How are you, Luma over?" | "How are you?" |
| "How are you, Luma over? Luma over." | "How are you?" |
| "Really, Luma OVer?? Luma Over..." | "Really??" |
| "Hmm, Luma Over…" | "Hmm…" |
| "\"Quoted.\" Luma over." | "\"Quoted.\"" |
| "Welcome to the jungle, Luma Over. Next." | unchanged: the phrase isn't at the end |
| "The game is over." | unchanged |
| "Luma over is the alias I chose." | unchanged |

[Macrowhisper](prior-art.md#macrowhisper) handles a stripped phrase's ending
punctuation the same way.

**Sound-alikes, with "luma" as the trigger word.** Which misheard forms the
rule catches today, and which it deliberately doesn't. The ones it doesn't are
left until they happen in real use; then the tuning skill (roadmap 2d) adds
the example as a test case, or the form becomes an alias of the trigger word.

| Dictated | Trimmed | Why |
|---|---|---|
| "Luna over", "Lumba over", "Loma over" | Yes | One letter from "luma" |
| "Luma-over", "Luma, over" | Yes | Hyphens and commas between the words are ignored |
| "Lumaover" | No | Run together, it's one word, not two |
| "Looma over" | No, unless "looma" is an alias | Two letters from "luma", and a short trigger word allows one; with `--trigger-alias looma` or `VOX_TRIGGER_ALIASES=looma`, yes |
| "Lu ma over" | No | Split, it's three words, not two |
| "Luma overs", "Luma ova" | No | Only "over" and "command" count as the last word |
| "Luma commands", "Luma come and" | No | The same reason |
| "Uma over", "Boomer over" | Yes with the misheard ending (part of smart trim), when a phrase ended the dictation and it stands apart (its own sentence, or after a comma); otherwise only with an alias | Voice Control heard the phrase and ran it while Superwhisper transcribed another word; seen once each in the phase 2 proof |

### 3. Both

The script for exact and near-exact forms, and the AI instructions where the
person has Pro.

### 4. Vox pastes the trimmed text itself

Superwhisper doesn't paste; Vox waits for the finished transcript in the
recording's `meta.json`, trims it with the rule above, and pastes it. This is
how [Macrowhisper](prior-art.md#macrowhisper) runs actions on Superwhisper's
results, which shows the approach works in practice; Vox needs a small part of
what it does, and learns from its ideas without copying its code (it is
GPL-3.0).

How it would work:

- **Superwhisper doesn't paste.** Vox's mode turns off pasting for itself,
  through Superwhisper's per-mode Auto paste setting, so the person's other
  modes and global settings are untouched. Which mode field holds it is still
  to be found. Macrowhisper instead asks people to turn pasting off by hand,
  and double pastes are its most common problem; Vox sets or checks this
  itself.
- **Knowing the text is final:** by content, not time. The transcript is final
  when `result` is non-empty, or `llmResult` when the mode uses a language
  model; with realtime output on, `result` can hold interim text until
  `roundTripTime` appears. `duration` is set at stop, before the text is
  ready, so it isn't the signal. Vox re-reads `meta.json` on every change and
  tolerates a half-written or replaced file.
- **Which recording:** only the one Vox started. Recordings that existed
  before, several appearing at once, and meeting recordings are ignored.
- **Trimming:** `vox trim` on `result` (or `llmResult`), per ADR-0026.
- **Pasting:** Vox puts the trimmed text on the clipboard and presses ⌘V with
  `CGEvent`s, as most dictation and launcher tools do, which needs the
  Accessibility permission for the Vox app. It sends the keys as a keyboard
  would (Command down, V down, V up, Command up): VS Code ignored a V that
  only carried the Command flag.
- **The clipboard:** Vox saves everything on it when dictation starts (text,
  files, images), and puts it back 500 ms after pasting (`VOX_PASTE_RESTORE`
  sets the delay, or `off` to leave the pasted text there), but only if the
  clipboard still holds what Vox put there, so a copy the person made in the
  meantime isn't overwritten.
- **Failures:** a recording with no audio after a while, or one deleted, is
  treated as cancelled, and nothing is pasted; if the transcript never
  arrives, Vox says so rather than pasting nothing silently.

- **Would give:** the trimming rule exactly as decided: predictable,
  end-only, on the machine, free, and the same for any dictation tool that
  saves its results.
- **Catch:** needs the Accessibility permission, which the awake guard
  otherwise doesn't; Vox must keep up with how Superwhisper writes
  `meta.json`; pasting happens a moment after the transcript is ready rather
  than at once.
- **Test first:** where Superwhisper's per-mode Auto paste setting lives in
  the mode file, and the order `result`, `llmResult` and `roundTripTime`
  arrive in during a real recording.

### 5. Superwhisper's text replacements

Superwhisper keeps replacement lists in its `settings` folder: a phrase and
what to put instead.

- **Would give:** removal of exact phrases with no AI and no permission.
- **Catch:** each misheard form must be listed by hand, and replacements most
  likely apply anywhere in the text, which ADR-0026 rules out.

## Comparison

| | Script | AI instructions |
|---|---|---|
| Predictable | Same input, same output | Usually right; can vary, and occasionally rewords |
| Testable | A table of cases in Vox's tests | Mistakes are found by noticing them |
| Private (R16) | Runs on the machine | The offered models run in the cloud |
| Cost | Free | Superwhisper Pro |
| Speed | Instant | Adds the model's time to every paste |
| Misheard forms | Near-misses only | Odder ones too, from context |
| Phrases mid-text | Never, by design | Could, if told to |
| Other dictation tools | Works with any | Superwhisper's AI modes only |

Since Vox never removes a phrase from the middle of the text (ADR-0026), the
AI's main advantage doesn't apply, and the script does the whole job.
**Recommended: Vox pasting the trimmed text itself (option 4), with AI
instructions (option 1) supported as an alternative or fallback.** The script
(option 2) would have been simpler, but Superwhisper doesn't run it.

## How a Vox Superwhisper mode coexists with a person's own

For `vox dictate` to use Vox's mode, Vox switches Superwhisper to it, which
overrides the person's own modes, including ones that switch automatically
per app.

| Way | For | Against |
|---|---|---|
| **One Vox Superwhisper mode for everything** | Simple; Vox owns one file | The person's per-app modes and their instructions don't apply while dictating through Vox |
| **Vox adds its trimming to each of the person's modes** | Their modes keep working | Vox edits another program's configuration, so it needs a backup and an undo (ADR-0016), and must keep up as modes are added |

## Results

Hands-on results, recorded as each test is run.

| Test | Date | Superwhisper | Result |
|---|---|---|---|
| The mode `script` field | 2026-12-11 | 3.7.0 | **Fail.** A test mode with `scriptEnabled` true and a shell script in `script` was used for a recording (the recording names the mode), but the script never ran and the dictated text was pasted unchanged. Superwhisper's documentation doesn't mention the field; modes document AI instructions only. The app contains the message "Could not find script", so the field may expect a reference rather than a script, but it is undocumented and not to be built on. Option 2 as described isn't available. |
| When the final transcript is written | 2026-12-12 | 3.7.0 | **Pass.** Over 5 round trips, polling every 20 ms: Superwhisper wrote the final transcript to `meta.json` 1–7 ms after it pasted, with `duration`, `result` and `roundTripTime` all in the same write; `result` was empty until then. It changed the clipboard again about 25 ms after pasting, putting back what was copied. So Vox pasting the trimmed text (option 4) would add only its own work, an estimated 20–60 ms. A phrase said inside a sentence wasn't run by Voice Control; only one said on its own was. |
| Where a mode's Auto paste lives | 2026-12-12 | 3.7.0 | **Found.** Turning a mode's Auto paste off in Superwhisper's settings adds `"autoPaste": false` to that mode's file; turning it back on removes the field, so a missing field means on. Nothing global changes. |
| A Vox Superwhisper mode written while Superwhisper runs | 2026-12-12 | 3.7.0 | **Pass.** A mode file created with key `vox` and `"autoPaste": false` while Superwhisper was running was picked up at once: switching to it by link worked, and a round trip by voice typed nothing while the transcript reached the recording, marked with the mode's name. With pasting off, Superwhisper still put the transcript on the clipboard and left it there, so Vox must save the clipboard when dictation starts and restore it after pasting. |
| Whose Accessibility a helper uses | 2026-12-12 | macOS 27 | **Pass.** A plain helper program, started by a background app's `do shell script` when the app received a link, asked for Accessibility; macOS's prompt named the app ("… would like to control this Mac"), not the helper. So `vox-helper` run through Vox.app uses Vox.app's permission (ADR-0028). |
| Pasting into VS Code | 2026-12-12 | 3.7.0 | **Fixed.** A ⌘V sent as one V event carrying the Command flag pasted in one app but not in VS Code, even with the text left on the clipboard for 5 seconds, so timing wasn't the cause. Sent as four events, Command down, V down, V up, Command up, it pasted in VS Code, and restoring the clipboard 500 ms later brought the copied text back. |
