# Choosing the trigger word

Every spoken phrase starts with the trigger word (ADR-0004), so how reliably
the command recognizer hears it decides how well Vox works by voice. "luma" is
a stopgap; the default is chosen in phase 7 of the
[MVP roadmap](mvp-roadmap.md). This document holds what a good trigger word
needs, the candidates, how to test them, and the results. Terms are the
[glossary](../glossary.md)'s.

**Choose for recognition, not for the brand.** The product can be called Luma
Vox without anyone having to say either word: the trigger word only has to be
heard reliably, every time, all day.

## What a good trigger word needs

The goal is a word **common enough that the recognizer knows it well, but
rarely said at the start of a phrase**, so it is heard when meant and not
when it isn't.

- **An established English word.** Recognizers are trained on what people
  say, so an everyday dictionary word is heard more reliably than a coined
  name or a brand.
- **Few or no sound-alikes.** A word with no rhymes and no near neighbours,
  like "orange" or "purple", can't be misheard as another word; phase 1 heard
  "luma" as "Luna" and "Lumba".
- **Two or three syllables.** More sound to recognize than one syllable, still
  quick to say.
- **Clear consonants.** Hard sounds such as k, t, p and g give a word edges a
  recognizer can catch; soft, vowel-led words blur ("luma" is mostly vowels).
- **Distinct from the words after it,** so `<trigger> dictate`,
  `<trigger> command`, `<trigger> over`, `<trigger> sleep` and `<trigger> wake`
  can't be confused with each other.
- **Rare at the start of a phrase in conversation and dictation.** The word
  may be common on its own, but "orange command" should almost never be said
  by accident.
- **Not one of Voice Control's own command words,** such as "open", "close",
  "click", "show", "press", "control" or "command mode", so a phrase never
  collides with a built-in command.
- **Easy to say clearly without effort,** many times a day; phase 1 showed
  that having to enunciate carefully is tiring.

## Why "vox" and "luma" were misheard: a hypothesis

Unproven. Both looked ideal: short, distinctive, and rare in dictation. Both
were misheard often in phase 1, as more common words ("box", "Luna", "Lumba").
The likely reason is that recognizers are trained on what people say, so rare
or coined words have little training behind them, and the recognizer's
language model prefers the nearest familiar word that sounds about right.
Adding "vox" to Voice Control's vocabulary, the feature meant for new words,
didn't seem to help in one session. Other assistants' names show the same
pattern with general-purpose transcription: "Alexa" heard as "Alex", "Nova" as
"Noah", "Echo" as "eco".

If this is right, being rare in dictation (good for avoiding accidents) works
against being heard reliably, and the answer is a common word that is rare
only *as the start of a phrase*. Phase 7's test can check it: compare coined
words (vox, luma) with common words that have no rhymes (orange, purple)
under the same conditions.

## Candidates

Not yet measured; the notes are judgements against the needs above.

| Word | Syllables | Notes |
|---|---|---|
| **octopus** | 3 | Hard consonants, well known, rarely said; a strong acoustic candidate |
| **switchboard** | 2 | Describes what Vox does (switching between voice systems); distinct |
| **peppercorn** | 3 | Familiar but unlikely to come up in most dictation |
| **passport** | 2 | Hard consonants, distinct |
| **rocket** | 2 | Short and effortless; more likely in dictation than most |
| **captain** | 2 | Natural to address software with; some sound-alikes ("caption") |
| **compass** | 2 | Distinct; "compass" is uncommon in dictation |
| **checkpoint** | 2 | Hard consonants; may come up in technical dictation |
| **penguin** | 2 | Distinct, easy to say |
| **telescope** | 3 | Distinct, a little long |
| **cactus** | 2 | Hard consonants, rare in dictation |
| **orange** | 2 | No rhymes; common as a colour and fruit, rarely before "dictate" |
| **purple** | 2 | No rhymes; distinct sound |
| **silver** | 2 | Almost no rhymes |
| luma | 2 | Current default; mostly vowels; misheard in phase 1 |
| vox | 1 | Tried first; one syllable; often suggested rather than run |

Poor fits, kept so they aren't suggested again: **control**, **keyboard**,
**activate** and **command mode** sound like or are Voice Control's own
commands; **Alexa**, **Jarvis** and other assistant names are coined or
proper nouns, with the same weakness as "vox".

**Two words instead of one.** A trigger phrase such as "voice switch" gives the
recognizer more to match and is even less likely to be said by accident, at
the cost of saying more each time. Worth testing alongside single words if no
single word reaches the target.

## How to test them

Phase 7 measures rather than guesses:

- **Each candidate, many times:** say each phrase, such as `<trigger> over`, a
  set number of times, with the activity log counting which ran.
- **Followed straight by the command:** test the whole phrase as it's used,
  not the trigger word alone.
- **False activation:** dictate ordinary text, and text that mentions the
  word, and count phrases that ran by accident.
- **Aliases:** where a candidate is often heard as one near form (such as
  "switch board" for "switchboard"), count it with and without a second custom
  command for that form.
- **Each command recognizer:** Voice Control now, Talon later, since each
  hears differently.
- **Effort:** note whether the word needs careful enunciation.

The bar is R6, at least 19 in 20 on the first try; much higher is the aim for
a default people will say all day. First to test: octopus, switchboard,
peppercorn, passport and rocket, against orange and purple, and luma as the
baseline.

## Seen so far

- In the phase 2 proof, `<trigger> dictate` went unnoticed by Voice Control 4
  times in about 17 tries, while `<trigger> over` was never missed. The
  phrase that starts dictation, said from silence, may be harder to catch
  than the one that ends it, or "dictate" may be; worth testing both in
  phase 7.
- For `vox off`'s phrase, said in quick succession about 3 seconds apart,
  with Voice Control in Command Mode, counted from its log: "luma shutdown"
  ran 3 times in 5, "luma shut down" 6 in 6, "luma power down" 8 in 8 and
  "luma disable" 4 times in about 6. With both "shutdown" and "shut down"
  installed, Voice Control ran the two-word one every time, even when
  "shutdown" was meant: it seems to write "shut down" as two words, so a
  phrase that can be one word or two matches only some of the time.
  "luma shutdown" was kept for now. Earlier misses, 3 or 4 tries each, were
  while `vox on` had left Voice Control in Dictation Mode, since fixed.
- In a short trial, `<trigger> off` ran more reliably than
  `<trigger> shutdown`, and replaced it (ADR-0003, 2026-12-16).
- Every phrase above shares "luma", so it can't explain why one did better
  than another, but it may account for the misses all of them had; the
  trigger word itself is chosen in phase 7.
- Phrases with one spelling and the intuitive wording, untested:
  "luma shut it down" and "luma turn it off". Avoid "luma stop listening",
  which contains Voice Control's own sleep command.

## A phrase must be its own utterance

Voice Control runs a phrase only when it is said as an utterance of its own:
speech it hears as one stretch, ended by a pause. Said straight after other
words, "…the last sentence luma over" is one utterance that matches no
command, so nothing runs, and the phrase may be typed as text.

How long the pause must be isn't documented. Apple says to "pause about half
a second between commands" said in quick succession, and, in its older
dictation guide, "If you're dictating text, pause a few seconds before saying
the command (otherwise, it may be dictated as text)." In testing, a phrase
said less than about a second after dictated speech often didn't run, and
one said after a pause of about a second did.

So the working rule is **pause about half a second to a second before a
phrase**. Vox can't change it: Voice Control has no setting for it. A
command recognizer that can, such as Talon, may allow a shorter pause
(phase 8).

Sources: [Use Voice Control commands](https://support.apple.com/guide/mac-help/mh40719),
[dictation commands, macOS 10.13](https://support.apple.com/en-md/guide/mac-help/control-mac-apps-dictation-commands-mh40719/10.13/mac).

## To investigate: why `<trigger> dictate` is missed more

Scheduled in roadmap phase 7, piece 7e.

In the phase 2 proof `<trigger> dictate` worked about 7 times in 10, while
`<trigger> over` almost always did. Possible causes, not yet tested:

1. **Vox itself.** After every `<trigger> over`, Vox sends Voice Control the
   Command Mode message (ADR-0034); if that briefly resets its listening, a
   `<trigger> dictate` said soon after could be missed. `<trigger> over` is
   never said just after a Vox message.
2. **Starting from silence.** `<trigger> dictate` usually follows a pause, so
   its first sound may be clipped; `<trigger> over` comes mid-speech, with the
   recognizer already engaged.
3. **The word "dictate".** Voice Control has its own dictation commands, which
   a phrase containing "dictate" may compete with.

The activity log was suggestive, not conclusive: `<trigger> dictate` worked
2.5 seconds after `<trigger> over` three times, so Voice Control isn't deaf for
long after the message, but other gaps of 6 to 17 seconds look like retries
after a quick first attempt was missed.

**How to tell them apart:** 10 rounds saying `<trigger> dictate` straight after
each paste, then 10 waiting 5 seconds first. Fewer misses after waiting
points to cause 1, fixed by sending the Command Mode message less often, as
ADR-0034 suggests; no difference points to causes 2 or 3, for phase 7 and
for seeing what Voice Control heard (roadmap 7c).

## To ponder: smart sensing

Beyond fixed aliases, Vox could sense more cleverly what was meant: a phrase
heard with its first sound lost ("Uma" for "luma"), or one Voice Control
nearly matched. It is a slippery slope: each clever guess is another way to
remove or act on words someone meant, and harder to predict and test. Fixed,
explicit aliases come first; anything smarter needs evidence that they aren't
enough.

## Aliases

A trigger word can have aliases: other forms the recognizer is known to hear
it as, installed so they open the same link: either as more phrases on one
custom command, if Voice Control allows it (a command stores its phrase as a
list), or as one custom command each. Like
the trigger word, aliases are a setting, none by default, so people can tune
them to their own voice and recognizer: `--trigger-alias` (repeatable) on
`vox setup` and `vox trim`, `VOX_TRIGGER_ALIASES` (comma-separated), and later
the settings file. `vox setup` prints each alias's phrases, and `vox trim`
treats an alias like the word itself, near-misses included.

## Results

Recognition results, recorded as each test is run. The phase 1 results for
"vox" and "luma" are in
[voice-control-options.md](voice-control-options.md#results).

| Word | Date | Tries | Ran | Notes |
|---|---|---|---|---|
