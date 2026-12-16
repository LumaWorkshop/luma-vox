# MVP roadmap

The plan for Vox on macOS, to the MVP through the first release. **This is
the live document.**

Terms are the [glossary](../glossary.md)'s. What Vox must achieve is in the
[requirements](../requirements.md). The evidence behind each choice is in
[voice-control-options.md](voice-control-options.md),
[dictation-tools.md](dictation-tools.md) and
[hands-free-learnings.md](hands-free-learnings.md).

## The goal

Run `vox on` once, and from then on everything works by voice: dictate, return
to commands, switch command recognizer, sleep, wake, shut down. No keyboard
after that one command, and none at all once Vox starts at login.

## How we work

Each phase runs the same way:

1. **Agree first.** Before any code, the maintainer and the agent agree the
   phase's decisions and practices, listed under the phase. Each decision is
   written as a record in [docs/decisions](../decisions/README.md) and linked
   from its phase.
2. **Build in pieces.** Each piece is one branch, small enough for hours, not
   days, and merged only once its check passes.
3. **Prove the phase.** The phase's proof is run by hand, by voice, and the
   result is recorded here before the next phase starts.

A phase that shows an earlier decision was wrong changes the decision here
first, then the code.

## Principles

- **Command line first.** Anything Vox does can be done by a `vox` command, so
  people, scripts and agents all drive it the same way (R9). Commands are
  non-interactive, safe to repeat, return the shared exit codes, and offer
  `--json`. Other means are used only where macOS leaves no choice:
  - granting the Accessibility permission, which macOS only allows by hand;
  - approving a Shortcut when it is imported;
  - installing Talon.

  For those, Vox prints the exact steps and `vox doctor` checks the result.
- **Speech reaches Vox through the command recognizer.** You speak to Voice
  Control or Talon; Vox's extension in it runs `vox`. Every spoken phrase is
  also a `vox` command.
- **Check, then act.** Read the state, act only when needed, read it again, and
  report success only when it matches.
- **Never stranded** (R12). Every switch leaves a way back by voice, except
  shutting down, which says how to get back.
- **No containers.** Vox drives apps on the Mac itself (the microphone, the
  Accessibility permission, system messages), which a container can't reach. The
  command shape can still borrow from tools like Docker: one command to bring
  everything up, one to take it down, one to see what's running.

## Decided so far

### What you say

| Say | Command | Result |
|---|---|---|
| "luma dictate" | `vox dictate` | Dictation on |
| "luma command", or "luma over" | `vox command`, or `vox over` | Dictation off; back to commands |
| "luma sleep" | `vox sleep` | Everything ignores speech until woken |
| "luma wake", or "Wake up" to Voice Control | `vox wake` | Back to commands |
| "luma off" | `vox off` | Everything off; no voice path back |

Tools are chosen by typing, such as `vox role command talon`, not by phrase;
`vox use <role>` is the typed form of `vox dictate` and `vox command`
(ADR-0035).

Phrases are a setting, with these as defaults. Sleep belongs to Vox as a whole;
waking always returns to commands, never to dictation.

### The command recognizer during dictation

All four ways are supported, chosen per user:

1. **Sleep** Voice Control through its menu bar menu (Accessibility permission;
   the menu flashes).
2. **Keep it awake** in Command Mode (it may act on dictated command words).
3. **Turn it off and on** with Shortcuts (needs another way to hear the stop
   phrase).
4. **Use Talon**, which can sleep and still hear chosen phrases.

After waking or turning Voice Control on, Vox sends the "set recognizer mode"
message so it is in Command Mode at once.

## Phases

| # | Phase | Proof |
|---|---|---|
| 0 | Foundations | `vox help` shows the agreed commands; tests pass without a Mac |
| 1 | Dictate and back, by voice | 20 round trips by voice; daily use starts |
| 2 | Clean text | No phrase of Vox's typed in 20 round trips |
| 3 | Know the state | `vox status` matches reality in every state |
| 4 | Setup | A fresh setup with no trips to Settings except the unavoidable ones |
| 5 | `vox on` and the background service | From cold, `vox on`, then everything by voice |
| 6 | Release v0.1 | A tagged release a newcomer can set up from the README |
| 7 | Choose the trigger word | Each phrase runs 19 times in 20 without careful enunciation, and the new default is released |
| | *Completing the MVP* | |
| 8 | Talon | Phase 1's round trips with Talon; switching recognizers by voice |
| 9 | Way 3: off and on | Phase 1's round trips, using way 3 |
| 10 | Way 1: sleep; `vox sleep` and `vox wake` | Phase 1's round trips, using way 1; sleep and wake by voice |
| 11 | Release with the MVP complete | Everything in the goal works by voice, in a tagged release a newcomer can set up from the README |

### Phase 0 — Foundations

**Agree first:**
- The command set and names, following the command-line guidelines
  (ADR-0019). In particular, the lifecycle: recommended `vox on` and `vox off`
  on the command line, with "luma off" as the spoken phrase (ADR-0003; "luma
  shutdown" until 2026-12-16).
- The glossary changes: shutting down, sleep as a state of Vox, `vox command`.
- The Go layout, and testing every external command through one interface with
  a fake, so no test needs a Mac.
- The `--json` shape for `vox status`.

**Agreed,** as decision records in [docs/decisions](../decisions/README.md):
- [ADR-0001](../decisions/ADR-0001-write-vox-in-go.md) Write Vox in Go
- [ADR-0002](../decisions/ADR-0002-command-line-first.md) Make everything a command first
- [ADR-0003](../decisions/ADR-0003-vox-on-and-off.md) Name the lifecycle vox on and vox off
- [ADR-0004](../decisions/ADR-0004-phrases-name-where-you-end-up.md) Name spoken phrases after where you end up
- [ADR-0005](../decisions/ADR-0005-sleep-belongs-to-vox.md) Make sleep a state of Vox, and wake to commands
- [ADR-0006](../decisions/ADR-0006-support-every-dictation-guard.md) Support every dictation guard, chosen per user
- [ADR-0007](../decisions/ADR-0007-drive-superwhisper-through-its-links.md) Drive Superwhisper through its links
- [ADR-0008](../decisions/ADR-0008-code-layout-and-testing.md) Keep platform code behind connectors and outside commands behind one interface
- [ADR-0009](../decisions/ADR-0009-status-output.md) Report state with one status vocabulary
- [ADR-0010](../decisions/ADR-0010-parse-commands-with-cobra.md) Parse commands with Cobra, in Vox's own words
- [ADR-0011](../decisions/ADR-0011-use-the-glyph-marks.md) Use the glyph marks for state
- [ADR-0012](../decisions/ADR-0012-no-confirmation-for-vox-off.md) Turn Vox off without asking for confirmation
- [ADR-0013](../decisions/ADR-0013-standard-flags.md) Use clig.dev's standard flag names
- [ADR-0014](../decisions/ADR-0014-settings-and-state-locations.md) Keep settings in ~/.config/vox, state in ~/.local/state/vox, and installed files in ~/.local/share/vox
- [ADR-0015](../decisions/ADR-0015-help-and-message-style.md) Follow the style guide and output patterns for help and messages
- [ADR-0016](../decisions/ADR-0016-say-what-setup-changes.md) Say exactly what setup changes, and make it undoable
- [ADR-0017](../decisions/ADR-0017-exit-codes.md) Use one set of exit codes, where 2 means could not run
- [ADR-0018](../decisions/ADR-0018-go-practices.md) Write Go to the ranked guides, checked by scripts/check
- [ADR-0019](../decisions/ADR-0019-command-line-guidelines.md) Design the command line against clig.dev, with Vox's records winning
- The glossary is updated, with R21 and R22 added to the requirements.
- **Native macOS code:** recommended as small Swift helpers that `vox` runs,
  rather than cgo. Decided in phase 5, the first phase that needs it.

**Pieces:**
- 0a. Glossary updated with the agreed terms.
- 0a′. `scripts/check` and the linter configuration (ADR-0018).
- 0b. `vox help` lists the agreed commands; each unbuilt one says so.
- 0c. The external-command interface and its fake.
- 0d. The state directory, the lock, and the exit codes.

**Proof:** `go test ./...` passes; `vox help` matches this document.

### Phase 1 — Dictate and back, by voice

The thinnest slice that's useful every day, using way 2 (keep Voice Control
awake), which needs no permission.

**Agree first:**
- How a custom command runs `vox`: it opens a `vox://` link that a background
  Vox app handles, running `vox` by its full path, since custom commands can't
  run a program or an AppleScript.
- What `vox dictate` does if dictation is already on, and `vox command` if it's
  already off (nothing, and exit 0).

**Agreed:**
- [ADR-0020](../decisions/ADR-0020-custom-commands-run-vox-by-path.md) Have Voice Control's custom commands open vox:// links, handled by a background Vox app
- [ADR-0021](../decisions/ADR-0021-repeating-a-switch-does-nothing.md) Make repeating a switch harmless, and read Superwhisper's state from its recordings
- [ADR-0022](../decisions/ADR-0022-setting-precedence.md) Take each setting from the flag, then the environment, then the settings file, then the default
- [ADR-0023](../decisions/archived/ADR-0023-confirm-command-mode-by-its-reply.md) Confirm Command Mode by Voice Control's reply *(archived: now part of ADR-0034)*
- [ADR-0024](../decisions/ADR-0024-switch-sounds-are-settings.md) Let people notice the changes they'd care about, by sound or sight, and nothing else
- [ADR-0025](../decisions/ADR-0025-log-every-run.md) Keep an activity log, with no dictated text beyond Vox's phrases
- [ADR-0026](../decisions/ADR-0026-trim-only-the-end.md) Trim Vox's phrases only from the end of dictated text, by a rule Vox owns
- [ADR-0027](../decisions/ADR-0027-vox-manages-its-own-modes.md) Manage Vox's own Superwhisper modes from templates, and never touch a person's
- [ADR-0028](../decisions/ADR-0028-vox-helper.md) Do native platform work in vox-helper, under Vox.app's permissions
- [ADR-0029](../decisions/ADR-0029-build-vox-helper-into-vox.md) Build vox-helper into the vox binary
- [ADR-0030](../decisions/ADR-0030-settings-file.md) Keep settings in a TOML file, config.toml in the settings directory
- [ADR-0031](../decisions/ADR-0031-behaviours-are-named-settings.md) Make each judgement call a named setting, with features that bundle them
- [ADR-0032](../decisions/ADR-0032-name-skills-vox.md) Name Vox's agent skills vox-<area>-<action>, kept in skills/
- [ADR-0033](../decisions/ADR-0033-log-the-phrase-at-the-end.md) Log the end of each dictation where Vox's phrase is, on by default
- [ADR-0034](../decisions/ADR-0034-vox-mode.md) Put a voice system in one of its modes with vox mode <tool> <mode>
- [ADR-0035](../decisions/ADR-0035-layers.md) Organize Vox's commands in layers: tool, mode, role, in use, and phrases
- [ADR-0036](../decisions/ADR-0036-check-results-as-words.md) Mark checks and changes with bracketed words, in colour on a terminal
- [ADR-0037](../decisions/ADR-0037-vox-uninstall.md) Remove what vox setup installed with vox uninstall
- [ADR-0038](../decisions/ADR-0038-back-up-before-changing.md) Back up another program's settings before changing them
- [ADR-0039](../decisions/ADR-0039-setup-adds-phrases.md) Have vox setup add Vox's phrases to Voice Control itself
- [ADR-0040](../decisions/ADR-0040-vox-restore.md) Put a backup back with vox restore
- [ADR-0041](../decisions/ADR-0041-connector-routines.md) Turn Voice Control on and off through connector routines, starting with System Settings' window
- [ADR-0042](../decisions/ADR-0042-quiet-switches.md) Say one line when a switch works, and every step with --verbose
- [ADR-0043](../decisions/ADR-0043-shortcuts-routine.md) Install Vox's Apple Shortcuts, as a routine only maintainers run for now
- [ADR-0044](../decisions/ADR-0044-suspend.md) Suspend the command recognizer with vox suspend and vox resume
- [ADR-0045](../decisions/ADR-0045-doctor-checks-dependencies.md) vox doctor checks everything Vox relies on that it doesn't own
- [ADR-0046](../decisions/ADR-0046-vox-on-ends-working.md) vox on always ends in a working state
- [ADR-0047](../decisions/ADR-0047-vox-states.md) Vox's state is on, asleep, suspended, partly on, off or setup incomplete
- [ADR-0048](../decisions/ADR-0048-apache-license.md) License Vox under the Apache License 2.0
- [ADR-0049](../decisions/ADR-0049-permission-handoff.md) Typed vox on and vox off have the Vox app run the System Settings step, through a permission handoff

**Pieces:**
- 1a. Superwhisper connector: start and stop with `open -g` and the record
  links. Check: `vox dictate` and `vox command` from the terminal start and stop
  recording, and the text lands in the focused field.
- 1b. Voice Control connector: send the "set recognizer mode" message. Check:
  `vox command` leaves Voice Control in Command Mode from Dictation Mode.
- 1c. `vox setup` builds, signs and registers the background Vox app in
  `~/Applications` (ADR-0020), rebuilding it only when its version or `vox`'s
  path changed, has it ask for its permissions while you're at the keyboard,
  and prints the "luma dictate" and "luma command" custom commands to add by
  hand. Check: following them, both phrases run `vox`.
- 1d. Daily use.

**Proof:** 20 round trips by voice into a text field and a terminal, with text
full of command words. Record how often a command fired by mistake (R4) and
whether "luma command" was typed (R5).

### Phase 2 — Clean text

The options are in [clean-text-options.md](clean-text-options.md).

**Agree first:** the fix for whatever phase 1 shows; most likely trimming
Vox's phrases from the end of the dictated text, or having Superwhisper drop
them. Seen in 1c: dictating a sentence then saying "luma command" typed the
sentence followed by "Luma Command.".

**Pieces:**
- 2a. Test what Superwhisper's mode `script` field does, with a throwaway test
  mode. Done: it didn't run, so Vox pastes instead.
- 2a′. Measure before building 2c: over a few normal round trips, with
  Superwhisper pasting as usual, record when the stop link arrived, when
  Superwhisper pasted, and when the final transcript was written to
  `meta.json`. Times only, no text. This shows the delay and risk of Vox
  pasting; 2c is built behind a setting only if they are acceptable.
- 2b. `vox trim`: the rule in ADR-0026, with its examples as test cases.
- 2c. Vox pastes the trimmed transcript (option 4 in
  [clean-text-options.md](clean-text-options.md)): a Vox Superwhisper mode with Superwhisper's
  pasting off (`"autoPaste": false`), created by `vox setup` from a template
  (ADR-0027); Vox waits for the final transcript,
  trims it, pastes it with `vox-helper` (ADR-0028), and restores the
  clipboard. `vox setup` asks for the Accessibility permission for Vox.app,
  which pressing ⌘V needs, while the person is at the keyboard. First,
  prove macOS counts `vox-helper` as Vox.app for Accessibility. AI instructions supported as
  the alternative or fallback.
- 2d. An agent skill, `vox-trigger-tune`, for tuning the trigger word: given
  an example that slipped through, was trimmed wrongly, or wasn't run, it
  tries a setting first, then a Voice Control phrase, and only then adds the
  example to the trim rule's tests, adjusts the rule until every case passes,
  and proposes the change. Examples come from the activity log, which holds
  the end of each dictation where Vox's phrase is (ADR-0033), or from the
  person.

**Proof:** no Vox phrase typed in 20 round trips.

### Phase 3 — Know the state

**Agree first:** what each state reads from, and what is reported as unknown
rather than guessed (R15). Agreed: [state-sources.md](state-sources.md).

**Pieces:**
- 3a. `vox status` and `--json`: Voice Control on or off, asleep or awake,
  Superwhisper running, the chosen way.
- 3b. `vox doctor`: each missing piece with its fix, including whether the
  Vox app is registered, its `vox` path still exists, and it may read the
  dictation tool's recordings (found in 1c: macOS asks the Vox app, not the
  terminal, for access to Documents), and whether each expected custom command
  is present, correct, enabled and not duplicated
  ([installing-phrases-options.md](installing-phrases-options.md#checking-them)).

- 3c. `vox mode <tool> [<mode>]` (ADR-0034): put Voice Control in Command,
  Dictation, Spelling, Number or Swift Mode, or list them. Spoken phrases for
  them, such as `<trigger> spelling`, come later; first, test whether
  Voice Control still runs Vox's phrases in each mode.

**Proof:** `vox status` matches what you see with Voice Control on, off, asleep
and awake, and Superwhisper running and quit.

### Phase 4 — Setup

**Agree first:** backing up Voice Control's custom commands before writing
them, and how a restore works. Agreed: ADR-0038 (backups) and ADR-0037 (removing
only Vox's own, with a full restore as a separate step).

**Pieces:**
- 4a. Test installing custom commands directly (option 9) with a harmless test
  command, then restore; and test the import file, the fallback
  ([installing-phrases-options.md](installing-phrases-options.md)).
- 4b. `vox setup` installs the custom commands, or prints the steps if
  writing fails (ADR-0039); alias phrases with `--include-aliases`.
- 4c. `vox setup` imports the Shortcuts that way 3 needs, and checks the
  Accessibility permission that way 1 needs.
- 4d. `vox uninstall` (ADR-0037): removes what setup added, only Vox's own,
  backing up Voice Control's commands first.
- 4e. `vox restore` (ADR-0040): lists the backups, and puts one back after
  checking it and backing up the current state.

**Proof:** on a clean user account, `vox setup` and `vox doctor` reach a working
setup, opening Settings only for the Accessibility permission.

### Phase 5 — `vox on` and the background service

**Agree first:**
- What runs in the background, and how: a `vox` process started by macOS at
  login (a launch agent), which listens for Voice Control's state messages.
  Recommended: `vox on` installs and starts it; `vox off` stops it.
- What `vox on` brings up: Voice Control on and in Command Mode, Superwhisper
  started and ready, the background service running, dictation off. And what
  `vox off` takes down: Voice Control off and Superwhisper quit, so nothing is
  listening and nothing can start listening by accident (ADR-0003).

**Pieces:**
- 5a. The background service, listening for Voice Control's state messages.
  **Deferred** until something needs it.
- 5b. `vox on`, `vox off` and the spoken phrase for off. **Built:** Voice Control is
  switched through connector routines, `system-settings-window` first, since
  Apple's Shortcuts action doesn't work on macOS 27 (ADR-0041, ADR-0043);
  "luma off" runs `vox off`, and `vox off` says how to get back
  (ADR-0042). No notification or sound.
- 5e. A sound on every completed switch, Funk by default, set with
  `VOX_SOUND` or the settings file (ADR-0024, R13). **Deferred:** the tools
  already make their own sounds. Worth revisiting for a switch where none of
  them does.
- 5c. Starting at login, as a setting. **Deferred** with 5a.
- 5d. `vox command` and `vox status` read whether Voice Control is asleep,
  from the background service, and `vox command` wakes it or says it is
  asleep. Found in 1b: asleep, Voice Control still answers the Command Mode
  message. **Deferred** with 5a.

**Proof:** with everything off, run `vox on`, then do phase 1's round trips and
shut down, all by voice.

### Phase 6 — Release v0.1

**Agree first:** what the README promises. v0.1 ships with way 2 and Voice
Control alone, and with "luma" as the trigger word, which the README says is
provisional: phase 7 chooses the default, and the `trigger` setting keeps
"luma" for anyone who wants it.

**Proof:** a tagged release that someone new can set up from the README alone.

### Phase 7 — Choose the trigger word

After v0.1, so recognition results can come from more than one voice. The
trigger word is a setting, and "luma" is a stopgap (ADR-0004).

The criteria and candidates are in [trigger-word.md](trigger-word.md).

**Agree first:** the candidate words, and how many tries each. Several
trigger words at once comes after the MVP (phase 12), so candidates are
tried one at a time, changing the trigger word between runs.

**Pieces:**
- 7a. A recognition test: each candidate phrase said a set number of times,
  with the activity log counting which ran.
- 7b. Choose the default from the counts, and update the docs that use the
  current default.
- 7c. Research, any time: whether there's a way to see what Voice Control
  thought it heard when it doesn't run a phrase and shows a suggestion such as
  "Try 'luma dictate'" instead, so a mishearing can be tuned, repaired or
  added as an alias. Places to look: Voice Control's own logs, macOS's
  unified log for its recognizer, and its state messages. Found so far: the
  unified log names each custom command Voice Control runs, by key
  (`handleRecognizedCommand Custom.<key>`), so which phrase ran can be told
  apart; what it heard is logged only as a hash.
- 7d. Research, any time: aliases in Voice Control, so "luma dictate" and
  "luna dictate" both open `vox://dictate`. First check: a custom command
  stores its phrase as a list (`"en_US" = ("luma over")`), so one command may
  accept several phrases; otherwise one custom command per alias.
- 7e. Find out why `<trigger> dictate` is missed more often than
  `<trigger> over`, once every feature is in: the causes to test and the
  experiment are in [trigger-word.md](trigger-word.md). Deliberately last.
- 7f. Cold or warm: whether a phrase said after a silence is missed more
  often than one said straight after speaking, as rapid tries seemed to
  suggest. Say a phrase once after 30 seconds of silence, and once after a
  throwaway word such as "okay", three times each, counting matches in
  Voice Control's log. If silence is the difference, the start of the phrase
  may be getting clipped, and longer phrases or a lead-in word may help.

- 7g. Release the new default, saying how to move to it (`vox setup`) or keep
  "luma" (the `trigger` setting).

**Proof:** the chosen phrases run at least 19 times in 20 without having to
enunciate (R6).

## Completing the MVP

After v0.1, the rest of the goal: Talon, ways 1 and 3, then a release with
the MVP complete.

### Phase 8 — Talon

**Agree first:** after an hour of research, how Vox drives Talon, and whether
its free licence suits Vox's users.

**Pieces:**
- 8a. Talon connector.
- 8b. The Talon extension, with the same phrases.
- 8c. `vox tool`, `vox role` and `vox use` (ADR-0035): choosing
  `vox role command talon` and `vox role command voice-control`.

**Proof:** phase 1's round trips with Talon; switching recognizers by voice in
both directions.

### Phase 9 — Way 3: off and on

Switching Voice Control off and on now exists (5b, ADR-0041), so what is left
is using it as the dictation guard, and hearing the stop phrase while Voice
Control is off.

A candidate guard: **suspended** (ADR-0044). Voice Control would filter all its
own commands while dictation is on, yet still hear Vox's phrases, so nothing
dictated sets off a command and "luma over" still ends dictation. To test:
whether suspending at the start and resuming at the end of every dictation is
fast and reliable enough.

**Agree first:**
- How the stop phrase is heard while Voice Control is off: Superwhisper's
  silence auto-stop, a wake-word listener, or the background service.
- Voice handoff: Vox must detach before turning off the Voice Control that
  started it.

**Proof:** phase 1's round trips using way 3, compared with way 2: mistaken
commands, typed phrases, and time per round trip.

### Phase 10 — Way 1: sleep; `vox sleep` and `vox wake`

**Agree first:** whether the menu flash is acceptable, and treating Voice
Control's "Wake up" as the way back from dictation and from sleep.

"Wake up" took six tries in phase 3's proof. For now it's treated as good
enough; to revisit later. While asleep, Voice Control hears only its own
"Wake up", so anything more reliable needs a second listener that is always
on: Siri running an Apple Shortcut that runs `vox wake`, or Talon's wake word
(phase 8). Phase 7's recognition test could measure "Wake up" too.

**Pieces:**
- 10a. The Voice Control connector sleeps and wakes it through the menu.
- 10b. `vox sleep` and `vox wake`, with the background service noticing
  "Wake up".
- 10c. `vox on` wakes the command recognizer if it is asleep, as it resumes it
  if it is suspended (ADR-0044), once Vox has a way to wake it, so `vox on`
  always ends in a working state.

**Proof:** phase 1's round trips using way 1; sleep and wake by voice.

### Phase 11 — Release with the MVP complete

**Agree first:** the default way, from the results of phases 1, 9 and 10, the
version number, and what the README promises.

**Proof:** everything in the goal works by voice, in a tagged release that
someone new can set up from the README alone.

## After the MVP

Planned for after the MVP is complete, in the same way: agree first, build in
pieces, prove it.

### Phase 12 — Several trigger words at once

After the MVP. Several trigger words can be live at once,
each with its own aliases: an alias fixes how one word is misheard, while a
second trigger word is a different word. For trying words side by side, moving
from an old word to a new one, or more than one voice on a Mac. One word stays
the default.

**Agree first:** the settings shape, a list of trigger words each with its
aliases, the first being the one help and the docs show; and whether phrase
links carry the word they came from, such as `vox://dictate?via=octopus`, so
the activity log can count per word.

**Pieces:**
- 12a. Settings for a list of trigger words with aliases; `vox setup` prints
  every word's phrases, and `vox trim` treats every word and alias alike.
- 12b. Phrase links carry their word, recorded in the activity log.

**Proof:** two trigger words, each with an alias, all run their phrases, and
the activity log shows which word ran each time.

### Phase 13 — Several Vox Superwhisper modes

After the MVP. Phase 2 gives Vox one Superwhisper mode of its own, with
Superwhisper's pasting off so Vox can trim and paste. This phase adds more,
each for a kind of writing, such as:

- **Vox Author:** cleans up what was said into readable prose.
- **Vox Code:** works out technical words, names and symbols for code and the
  command line.

Each is installed by `vox setup` (with a key that has no spaces, since
Superwhisper can't switch to one that does), pastes through `vox trim`, and
leaves the person's own Superwhisper modes alone.

**Agree first:** how one is chosen: by phrase (such as `<trigger> dictate
code`), by `vox mode superwhisper <mode>` (a tool mode, ADR-0035), by app,
or as a setting; which Vox Superwhisper mode is the default;
and whether each one's instructions need Superwhisper's AI.

**Proof:** dictating the same passage in each mode gives the text that mode is
for, with Vox's phrases trimmed.

### Phase 14 — Switch microphones

After the MVP. Switch the microphone that Voice Control and the dictation tool
listen to, from the command line and by phrase, such as moving to a headset
for a call.

**Agree first:** how microphones are named and found; whether Vox switches
macOS's input device, each tool's own setting, or both; and what happens to a
recording in progress.

**Proof:** switching microphones by phrase moves both Voice Control and the
dictation tool to the new one, and `vox status` shows which is in use.

### Other platforms

After the MVP. Windows (Voice Access, and settings locations per ADR-0014) and
Linux, each agreed before it starts.

## Results

Each phase's proof, recorded as it is run.

| Phase | Date | Result |
|---|---|---|
| 0 | 2026-12-11 | **Pass.** `go test ./...` passes on macOS, and Vox builds for Linux and Windows. `vox help` lists every agreed command in the agreed groups, and each says it isn't built yet with its phase. `scripts/check` passes: build, vet, tests, `golangci-lint` and `gofmt`. Decisions ADR-0001 to ADR-0019 recorded as drafts. |
| 1a | 2026-12-11 | **Pass.** From the terminal, `vox dictate` then a spoken sentence then `vox command` typed the sentence into a text editor. Both switches were confirmed by reading Superwhisper's state, and each exited 0. The wait for a switch is tunable with `VOX_SWITCH_TIMEOUT`. |
| 1b | 2026-12-11 | **Pass.** With Voice Control awake and put in Dictation Mode by voice, `vox command` returned it to Command Mode and exited 0, confirmed by its reply. **Gap found:** with Voice Control asleep, it still answers the message, so `vox command` reported "Voice Control in Command Mode" although commands wouldn't work until it was woken. Phase 1 can't read sleep; phase 5's background service must, so that `vox command` wakes Voice Control or says it is asleep (R15). |
| 2b | 2026-12-12 | **Pass.** `vox trim` reads text on standard input and writes it with Vox's phrases removed from the end (ADR-0026). Every example in clean-text-options.md, the phase 1 cases and edge cases are table tests; a short trigger word only matches near-misses no shorter than itself. The activity log records how many characters were removed, never the text. |
| 2c | 2026-12-12 | **Pass.** `vox setup` installed `vox-helper` and the Vox Superwhisper mode, and macOS asked for Accessibility for Vox.app once. By voice, with text copied beforehand: "luma dictate" saved the clipboard and switched Superwhisper to the Vox Superwhisper mode (248 ms); a sentence ending in "luma over" was pasted without the phrase, the copied text came back on the clipboard, and Superwhisper returned to its own mode (696 ms, including a 300 ms pause before restoring the clipboard). |
| 2c fix | 2026-12-12 | **Pass.** In VS Code, Vox's ⌘V didn't paste until it was sent as Command down, V down, V up, Command up. With that, and the clipboard restored 500 ms after pasting (`VOX_PASTE_RESTORE`, or `off`), dictating into VS Code pasted once and the copied text came back. |
| 2 | 2026-12-12 | **Vox: pass. Recognition and spacing: not yet.** 13 round trips by voice into VS Code: all 13 "luma dictate" and 13 "luma over" ran, and each "luma over" pasted exactly once, with no errors. 12 of 13 pastes had no Vox phrase; the other typed "Uma over." after an alert sound masked the start of "luma", shorter than the trigger word so not trimmed (an alias fixes it). Pastes ran together with no space between them, since Superwhisper adds one when it pastes and Vox didn't; fixed. "luma dictate" went unnoticed by Voice Control 4 times; "luma over" never did. |
| 2 recheck | 2026-12-12 | **Pass.** With the space fix and an alias for a misheard trigger word set in the new settings file: in VS Code, with text copied first, a round pasted the sentence with no phrase and a trailing space, and pasting by hand afterwards gave the copied text back. |
| 2 final run | 2026-12-12 | **Vox: pass.** 10 more round trips into VS Code: all 10 pasted exactly once, with a trailing space, and the copied text came back. One phrase, transcribed as "Boomer over." though Voice Control heard and ran "luma over", was typed; with "Uma over." earlier, 21 of 23 rounds had no phrase. Fixed by trimming phrase-aware when a phrase ended the dictation (ADR-0026). "luma dictate" was again missed several times (roadmap 8½e). |
| 2 proof | 2026-12-12 | **Pass.** 23 round trips by voice across the runs: every one pasted exactly once, with the clipboard restored. The two phrases typed were Superwhisper transcribing a phrase Voice Control heard correctly; both are now removed, with those transcripts kept as tests (trim_misheard_ending, ADR-0031). |
| 3a | 2026-12-12 | **Pass.** Watching `vox status` every second while Voice Control was put to sleep, woken, turned off and on, Superwhisper was quit and reopened, and a dictation was made: each change showed within a few seconds. Voice Control read on, asleep, on, off, on; Superwhisper not running, with its mode unknown and Vox off, then running; recording on in Vox's mode, then off in the default one. Command Mode can't be read, so it shows unknown, as agreed. |
| 4a | 2026-12-12 | **Pass for writing directly.** Backed up as ADR-0038 describes, a test custom command written into Voice Control's settings and announced with "settings changed" showed in System Settings as written and ran by voice at once; deleting it restored the commands as backed up, apart from modify dates System Settings re-stamps. The import-file fallback is untested, and not needed while this works. |
| 4b | 2026-12-12 | **Pass.** With one of Vox's phrases turned off in Voice Control's settings, `vox setup` backed up the commands (ADR-0038), reported that phrase `[updated]` and the others `[unchanged]`, and turned it back on; System Settings showed it on after reopening the window. Of the person's commands, only that one changed. |
| 4e | 2026-12-12 | **Pass.** `vox restore` listed the backups; restoring the one setup saved with a phrase turned off backed up the current commands first and turned that phrase off again, as System Settings showed; `vox restore --latest` then put back the state from just before, turning it on again, and backed up first too. |
| 4e, deleted commands | 2026-12-12 | **Pass.** With two of Vox's three custom commands deleted in System Settings, `vox restore` of the latest matching backup brought them back under their original keys, identical to the backup apart from the modify dates System Settings re-stamps; they showed in System Settings and worked by voice. |
| 4d | 2026-12-12 | **Pass.** `vox uninstall` removed Vox's phrases (backed up first), its Superwhisper mode, `vox-helper`, the Vox app and the app's permissions, kept the settings file, log and backups, and a second run changed nothing; `vox setup` then put it all back, and once the app's permission was switched on again, `vox doctor` passed and dictating by voice worked. The first run found a bug, since fixed: the permissions reset must come before the app is unregistered. On this macOS, the Accessibility permission is listed as Device Control and Data Access, and the app's icon shows unframed only from an asset catalog. |
| 1 | 2026-12-11 | **Vox: pass. Recognition: not yet good enough.** About 20 round trips by voice, with "luma dictate" and "luma command", typing into an editor. The activity log shows 39 switches, all exit 0 and confirmed by reading state: 20 dictate (one while already recording, correctly a no-op), 19 command; dictate took about 160 ms, command 330–660 ms. Voice Control ran "luma command" on roughly 7 attempts in 10, mishearing it as similar words, and needed deliberate enunciation; "luma dictate" also missed a few times. R5 failed every round: the phrase ending dictation, including misheard forms, was typed, as was "luma dictate" said during dictation. R4 wasn't exercised: the sentences had no command words. Saying "luma command" when a dictated sentence mentioned the phrase stopped dictation. Follow-ups: phase 2 (typed phrases), an alias for ending dictation ("luma over"), and the trigger word, moved to phase 8½. |
| 5b | 2026-12-12 | **Pass, in parts.** After a macOS update left Voice Control off, `vox on` turned it on and put it in Command Mode in 4.5 s; `vox off` and `vox on` then took 0.4 s and 1.4 s, with System Settings never appearing. "luma shutdown" ran `vox off` through the Vox app. Phase 1's round trips between `vox on` and the shutdown are still to run as one proof. |
| 4e, exactly | 2026-12-12 | **Pass, after a fix.** `defaults import` merges, so a restore had left commands added since the backup in place. Restore now deletes them too. Restoring a setup backup from before "luma shutdown" was added removed it, and restoring the backup that restore made first brought it back; `vox doctor` then passed. |
| 3 | 2026-12-16 | **Pass.** `vox status`, recorded once a second, followed each change within a second: Voice Control put to sleep showed asleep; woken, on; Superwhisper quit showed it not running with its mode unknown; reopened, running in its default mode. A dictation showed recording, then returned to commands. Command Mode reads unknown, as agreed. **Found:** with Superwhisper quit, Vox read off although Voice Control still listened; Vox now reads partly on (ADR-0047). |
| 5 | 2026-12-16 | **Pass, with 10 round trips.** From everything off, `vox on`, typed, brought Vox on in 1.9 s, passing through partly on as Superwhisper started first. Then by voice: 10 of 10 "luma dictate" ran, starting recording in 0.1 to 0.2 s; 10 of 10 "luma over" ran, pasting and returning to commands in about 1 s; no phrase was left in the text, three of them removed though transcribed wrongly ("Pluma over", "Uma over", and one said twice). "luma off" then turned everything off in 0.5 s, and `vox status` read off. Each switch took effect within 7 ms of its press. |
