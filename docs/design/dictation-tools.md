# Dictation tools for Vox

Vox needs a dictation tool it can drive on macOS without the user touching a key.
A common setup starts and stops Superwhisper with a Voice Control custom command
that presses Superwhisper's hotkey, so native voice control has to keep listening for
the whole dictation just to hear the stop word. This document compares dictation
tools on what a connector would need: a way to start and stop recording without a
hotkey, ideally by the tool's own wake and stop words, a way to read and select
its configuration, and how safe it is with stray audio. It records evidence, not a
choice.

Checked: 2026-12-10. This landscape changes monthly; recheck before building a
connector from it.

Terms are the [glossary](../glossary.md)'s. What is already proven about
Superwhisper is in [hands-free-learnings.md](hands-free-learnings.md) and is
not repeated here.

## Evidence labels

- **source**: read in the code, at the commit linked.
- **docs**: the vendor's or project's own documentation.
- **claimed**: marketing, a pull request description, or a third party.
- **unknown**: looked for and not found, or not checkable without running it.

Nothing here was installed or run. Every behaviour still needs the hands-on tests
at the end.

## Candidates

- **Superwhisper**: closed source, the dictation tool Vox drives first.
- **VoiceInk**: open source (GPL-3.0), paid builds.
- **Handy**: open source (MIT), cross-platform.
- **hands-free** ([rogertruong7/hands-free](https://github.com/rogertruong7/hands-free)):
  wake-word daemon. This document always gives its author's name with it, to
  keep it apart from the everyday word.
- **Murmur** ([costajohnt/murmur](https://github.com/costajohnt/murmur)):
  open source, wake word added in PR #81.
- **TypeWhisper**: added because it is the only one found with a local HTTP API
  that starts, stops and reports recording.

Also looked at and left out: OpenWhispr (hotkey only for dictation; its CLI is
for notes and transcription,
[docs](https://docs.openwhispr.com/cli/commands)), FluidVoice (its CLI reads
meetings only, [README](https://github.com/altic-dev/FluidVoice)), px-dictate
(wake word only on its roadmap).

## The wider market

What reviews say about the main alternatives, as context rather than as
candidates. All **claimed**: third-party reviews gathered on 2026-12-12 and not
checked, with the source named after each.

- **VoiceInk** is the usual local alternative bought once rather than by
  subscription: open source, and Apple silicon only (BuildBetter; VoiceInk's
  own comparison).
- **Handy** is free and open source, runs Whisper and Parakeet models on the
  computer, and works on macOS, Windows and Linux (Voibe).
- **Wispr Flow** is thought to clean up text best, but runs only in the cloud,
  for about $15 a month, so audio leaves the computer (Lume Voice).
- **Apple Dictation** is the free baseline. Reviews disagree on it: one says
  Apple Intelligence has made it competitive (Zack Proser), others still find
  its accuracy limited (Resonant).
- **MacWhisper** transcribes recordings rather than dictating live, so it
  doesn't fit Vox.

The kind that matters most to Vox is newer: dictation that starts on one
spoken phrase and stops on another, with no hotkey. Its two examples,
hands-free (rogertruong7) and Murmur, are covered below. Murmur's author warns
that with both its wake word and its send word on, stray audio could type text
and submit it, which is risky in a terminal.

## Comparison

| | Superwhisper | VoiceInk | Handy | hands-free (rogertruong7) | Murmur | TypeWhisper |
|---|---|---|---|---|---|---|
| 1. Start/stop without a hotkey | CLI `start`/`stop`; URL `record/start`, `record/stop` (docs) | Shortcuts action, toggle only (source) | CLI `--toggle-transcription`, `SIGUSR2`, toggle only (source) | Own wake phrase; stops on "finish"/"send", "stop"/"cancel", or 10 s silence (source) | Own wake phrase; stops on silence or a send word (source) | HTTP `POST /v1/dictation/start`, `/stop` (source) |
| 2. Start/stop word kept out of text | No own words; the stop word heard by Voice Control is scrubbed by Superwhisper's mode instructions (verified) | Spoken trigger words at the start or end are stripped (source) | No words to strip | Yes, wake phrase and commands stripped (source) | Yes, wake heard on a separate stream; send word stripped (source) | No words to strip |
| 3. Local models | Yes; Parakeet and Cohere need Pro (docs) | Yes (docs) | Yes (docs) | Yes, sherpa-onnx (source) | Yes, Parakeet on the Neural Engine (docs) | Yes (docs) |
| 4. State readable | Running: `pgrep`. Selected mode: `defaults` (verified). Recording: menu bar dot only (docs); no status command found (unknown) | Running: `pgrep`. Selected: `defaults` key (source). Recording: no (unknown) | Running: `pgrep`. Settings: JSON file (source). Recording: no (unknown) | Daemon: `launchctl`. Recording: log only (source) | Running: `pgrep`. Settings: `defaults` (source). Recording: no (unknown) | `GET /v1/dictation/status` gives `is_recording`, model, workflow (source) |
| 5. Configuration selectable | CLI `switch <name or key>`; URL `mode?key=` (docs) | No external control; per-app rules and spoken trigger words only (source) | Only "with post-processing" or not (source) | Edit config, then `hands-free restart` (docs) | `defaults write`; does the running app pick it up? (unknown) | `workflow_id` on each start (source) |
| 6. Stray audio | Records only when told to | Records only when told to | `--toggle-transcription` launches Handy *and starts recording* if it isn't running (source) | Always listening; silence **presses Return** (source) | Always listening when on; send word presses Return (source) | Records only when told to; API token required (docs) |
| 7. Licence, price | Closed; free tier, Pro $8.49/mo, $84.99/yr, $249.99 lifetime (docs) | GPL-3.0; $25 to $49 one-time (claimed) | MIT, free | No licence file | MIT, free | GPL-3.0 or commercial; Premium extras (docs) |
| 7. Platforms | macOS 14+, Intel and Apple silicon; Windows; Linux app listed; CLI macOS only (docs) | macOS 15+; Intel recommended to use cloud (claimed) | macOS 10.15+ Intel and Apple silicon, Windows, Linux (source) | Apple silicon only (docs) | macOS 14+, Apple silicon only (docs) | macOS 14+; separate Windows app (source) |
| 7. Last release | 3.6.1, 2026-12-08 (docs) | v2.30, 2026-12-08 | v0.10.3, 2026-12-07 | 0.2.1, 2026-09-11; one person, 1 star | v1.5.0, 2026-12-01; one person | v1.8.3, 2026-11-12; daily pre-releases |

## Superwhisper

**How Vox would control it.** Two control surfaces now exist beyond the hotkey:

- Deep links `superwhisper://record/start` and `superwhisper://record/stop`, which
  act only when needed: start does nothing if already recording, stop does nothing
  if not. Added in 2.16.3, July 2026 (**docs**:
  [switching modes](https://superwhisper.com/docs/modes/switching-modes),
  [changelog](https://superwhisper.com/changelog)).
- A `superwhisper` CLI with `record` (toggle), `start`, `stop` and
  `switch [mode]`, "by name or key". It talks to the running app, which must be
  open. macOS only. Installed by a curl script; binaries are published at
  [superultrainc/superwhisper-cli-release](https://github.com/superultrainc/superwhisper-cli-release),
  latest v0.2.0, 2026-10-08 (**docs**: [CLI](https://superwhisper.com/docs/get-started/cli)).

This answers the first carried-forward unknown in the learnings: the URL scheme
does expose record start and stop (**docs**). `switch` taking a display name may
avoid the space bug in `mode?key=` and the quit-and-relaunch fallback (**unknown**
until tested).

**What it lacks.** No wake word or stop word of its own appears anywhere in the
full documentation ([llms-full.txt](https://superwhisper.com/docs/llms-full.txt))
or the changelog (**unknown**, likely absent). No silence auto-stop is documented
either. So Superwhisper still needs a command recognizer to hear the stop word.
What the CLI changes is how that recognizer stops it: a Voice Control custom
command or a Talon command could run `superwhisper stop` instead of pressing a
hotkey. That turns a blind toggle into a safe start or stop, which may remove
the failures a blind toggle causes, but not the dependency.

Recording state is shown only by the menu bar dot: red is recording
(**docs**: [menu bar](https://superwhisper.com/docs/get-started/interface-menu-bar)).
The CLI has `--json` output, but no status command is documented, so whether
Superwhisper is recording stays **unverifiable**.

Keeping the stop word out of the text relies on a mode's AI instructions, which
are a Pro feature: the Free tier allows two modes "no AI processing"
(**docs**: [plans](https://superwhisper.com/docs/billing/plans)). "Hold shift to
auto-send after paste" is the only auto-submit setting found, and it needs a held
key (**docs**: [pasting issues](https://superwhisper.com/docs/common-issues/pasting-issues)).

## VoiceInk

**How Vox would control it.** Through Apple Shortcuts only. VoiceInk publishes two
App Intents, "Toggle VoiceInk Recorder" and "Dismiss VoiceInk Recorder"
(**source**: [AppIntents](https://github.com/Beingpax/VoiceInk/tree/baf4556/VoiceInk/App/AppIntents)).
There is no separate start or stop, no URL scheme for control (its `open urls`
handler only accepts audio files for transcription), no CLI, no AppleScript
dictionary (**source**: [AppDelegate.swift](https://github.com/Beingpax/VoiceInk/blob/baf4556/VoiceInk/App/Lifecycle/AppDelegate.swift)).
A connector would `shortcuts run` a user-made Shortcut, which brings back the
install click and the hangs described in the learnings.

**Spoken trigger words.** Each of VoiceInk's Modes can carry trigger words. If a
transcript starts or ends with one, that Mode is applied and the word is stripped,
with surrounding punctuation (**source**:
[ModeTriggerWordDetectionService.swift](https://github.com/Beingpax/VoiceInk/blob/baf4556/VoiceInk/Features/Modes/Models/ModeTriggerWordDetectionService.swift)).
That would strip a stop word without AI processing, but it acts after recording;
it does not start or stop anything.

**State.** The active Mode's id is in `defaults` key `activeConfigurationId`,
Modes in `modeConfigurationsV2`, bundle id `com.prakashjoshipax.VoiceInk`
(**source**: [ModeConfig.swift](https://github.com/Beingpax/VoiceInk/blob/baf4556/VoiceInk/Features/Modes/State/ModeConfig.swift)).
Recording state is not exposed. Modes can auto-send a key after paste
(`autoSendKey`), off by default (**source**). Wake word: none in the code or the
issue tracker (**source**).

## Handy

**How Vox would control it.** Run the app binary with a flag; the single-instance
plugin forwards it to the running copy:
`/Applications/Handy.app/Contents/MacOS/Handy --toggle-transcription`, also
`--toggle-post-process` and `--cancel`. `pkill -USR2 -n handy` toggles too
(**source**: [cli.rs](https://github.com/cjpais/Handy/blob/da0efb5/src-tauri/src/cli.rs),
[signal_handle.rs](https://github.com/cjpais/Handy/blob/da0efb5/src-tauri/src/signal_handle.rs),
[lib.rs](https://github.com/cjpais/Handy/blob/da0efb5/src-tauri/src/lib.rs)). All
of these are toggles; there is no start-only or stop-only.

**Safety.** If Handy is not running, `--toggle-transcription` launches it and
starts recording (**source**, README). A connector must check it is running first,
never toggle to probe it.

**State.** Settings are JSON at `settings_store.json` in the app data folder for
`com.pais.handy`, history in `history.db` (**source**:
[settings.rs](https://github.com/cjpais/Handy/blob/da0efb5/src-tauri/src/settings.rs)).
Recording state is not exposed. `auto_submit` exists, off by default (**source**).
No wake word in code or issues. Of all candidates, Handy has the best platform
coverage: macOS Intel and Apple silicon, Windows, Linux, all with the same flags
(**source**: [v0.10.3 assets](https://github.com/cjpais/Handy/releases/tag/v0.10.3)).

## hands-free (rogertruong7)

**How Vox would control it.** It needs no control during dictation: it is a
LaunchAgent daemon that listens for a wake phrase (default "hey computer",
configurable, open-vocabulary), types each phrase as you pause, and ends on its
own (**source**:
[daemon.py](https://github.com/rogertruong7/hands-free/blob/210eb65/src/hands_free/daemon.py),
[default_config.toml](https://github.com/rogertruong7/hands-free/blob/210eb65/src/hands_free/default_config.toml)).
Vox would make it active or inactive with `hands-free install`/`uninstall` or the
LaunchAgent `com.hands-free.daemon`. The CLI has no start, stop or status command
for a dictation (**source**:
[cli.py](https://github.com/rogertruong7/hands-free/blob/210eb65/src/hands_free/cli.py)).

**Words out of the text.** Audio is dropped for 0.15 s after the wake phrase, and
`strip_wake_phrase` removes any leak from the first phrase. Finish and cancel
phrases count only as a whole utterance (**source**).

**Safety, the main concern.** Ending on 10 s of silence always presses Return,
and no setting turns that off (**source**: `_end_session`). "Stop" or "cancel"
withholds Return but cannot remove phrases already typed. So a false wake from a
video, followed by speech, types text and submits it; in a terminal that runs a
command. Sessions are capped at 120 s (**source**). Its README says synthesised
speech cannot test the wake word (**docs**).

**Practical.** Apple silicon only, English only, about 700 MB resident, microphone
always open (**docs**). No licence file (GitHub reports none), so reuse rights are
unclear. One author, 1 star, last commit 2026-09-11.

## Murmur

**How Vox would control it.** Turn on Settings > Hands-Free. While idle, Murmur
listens for a wake phrase (default "hey murmur"); it then chimes and starts a
separate recording. Wake-started dictations always stop on silence (3 s if
silence auto-stop is off), or at the pause after a send word
(**source**:
[DictationCoordinator.swift](https://github.com/costajohnt/murmur/blob/f903ebd/Sources/Murmur/DictationCoordinator.swift),
[VoiceCommands.swift](https://github.com/costajohnt/murmur/blob/f903ebd/Sources/Murmur/VoiceCommands.swift);
**claimed**: [PR #81](https://github.com/costajohnt/murmur/pull/81)). There is no
release-build control surface: the only external hooks are distributed
notifications compiled in only for DEBUG builds with `MURMUR_DEV_HOOKS`
(**source**: [DevTestHooks.swift](https://github.com/costajohnt/murmur/blob/f903ebd/Sources/Murmur/DevTestHooks.swift)).

**Words out of the text.** The wake phrase is heard on the listener stream, which
releases the microphone before dictation starts, so it never reaches the
transcript; the send word is matched as the last words and stripped (**source**).
Speech before the chime may be lost (**docs**). There is no stop-only word:
stopping without pressing Return means waiting for silence.

**State and configuration.** `defaults` for `com.costajohnt.murmur`:
`wakeWordEnabled`, `wakePhrase`, `sendWord`, `cleanupMode`, `tonePreset`
(**source**: [AppSettings.swift](https://github.com/costajohnt/murmur/blob/f903ebd/Sources/Murmur/AppSettings.swift)).
Recording state is not exposed.

**Safety.** With wake and send words both on, any audio the microphone hears can
type and press Return; the README and PR say so. Issue
[#82](https://github.com/costajohnt/murmur/issues/82): wake dictation never
auto-stopped in a noisy room (closed 2026-10-25). Bluetooth headsets drop to call
quality while it listens (**docs**). Apple silicon only, releases self-signed and
not notarized (**docs**). One author.

## TypeWhisper

**How Vox would control it.** A local HTTP API, off by default, bound to
`127.0.0.1:8978`, with a bearer token kept in the Keychain and written to a
discovery file while the server runs (**docs**:
[README](https://github.com/TypeWhisper/typewhisper-mac/blob/22e4629/README.md#http-api)):

- `POST /v1/dictation/start`, optional body `{"workflow_id": "<uuid>"}`; returns
  409 "Dictation is not idle" if already recording.
- `POST /v1/dictation/stop`.
- `GET /v1/dictation/status`: `state`, `is_recording`, `active_model`,
  `active_workflow`, `active_workflow_id`.
- `GET /v1/profiles` (workflows) and `PUT /v1/profiles/toggle`.

(**source**: [APIHandlers.swift](https://github.com/TypeWhisper/typewhisper-mac/blob/22e4629/TypeWhisper/Services/HTTPServer/APIHandlers.swift).)
It is the only candidate where Vox could read whether dictation is recording
rather than report it unverifiable. Toggle dictations can stop on silence
(`toggleDictationSilenceStopEnabled`, **source**); whether that applies to
API-started dictations is **unknown**.

**What it lacks.** No wake or stop word (**source**). Like Superwhisper, it still
needs a command recognizer to hear "stop".

**Practical.** GPL-3.0 or commercial; Premium features need a licence (**docs**).
A separate Windows app shares at least the audio settings API contract (**docs**);
whether it has the dictation endpoints is **unknown**. Apple silicon
"recommended", macOS 14+ (**docs**).

## What this means for Vox

**Only the two wake-word tools would let Vox stop depending on Voice Control for
dictation**: hands-free (rogertruong7) and Murmur. Both start on their own phrase
and end on their own word or on silence, and both keep those words out of the
text. Both are one-person projects, Apple silicon only, read no external commands,
and expose no recording state, so a connector for either could make it active and
read its settings but would report recording as unverifiable. Both can submit text
from stray audio. Murmur's risk is opt-in (leave the send word empty and nothing
presses Return); hands-free's is not (silence always presses Return).

**Superwhisper, TypeWhisper, Handy and VoiceInk all still need a command
recognizer to hear the stop word.** Among them, the control surface differs a lot:

- TypeWhisper: start, stop, status and per-start configuration over HTTP. Best
  fit for a connector's capabilities; no voice of its own.
- Superwhisper: safe start and stop by CLI or URL, `switch` by name; recording
  state unverifiable. Replacing the hotkey press with `superwhisper stop` is a
  small change to a setup that presses the hotkey, not a new topology.
- Handy: toggle only, but the same flags on Windows and Linux.
- VoiceInk: toggle only, through an Apple Shortcut.

A hybrid is possible and untested: a wake-word tool to start, or a command
recognizer that is not native voice control (Talon, v0.3) running
`superwhisper start`/`stop` or the TypeWhisper API.

No single winner is supported yet. The deciding facts are ones only hands-on use
can give: how often each wake phrase false-fires in a real room, and whether
silence-stop works there.

### Tests to run first

Run each in TextEdit, never a terminal, until the false-trigger behaviour is known.

1. **Superwhisper safe start and stop.** With Superwhisper open:
   `open -g "superwhisper://record/start"`, run it twice, speak, then
   `open -g "superwhisper://record/stop"` twice. Pass: one recording, text typed
   once, the second call of each does nothing. Then install the CLI and repeat with
   `superwhisper start` / `stop`.
2. **Superwhisper `switch` and the space bug.** With a mode whose key contains a
   space, `superwhisper switch "<its display name>"`, then
   `defaults read com.superduper.superwhisper activeModeKey`. Pass: reads that key
   with no relaunch. Also check whether `superwhisper switch` with
   no argument, or any `--json` output, marks the active mode or recording.
3. **Superwhisper stop through Voice Control.** With a custom command that
   stops dictation by pressing the hotkey, change it to run `superwhisper stop`
   (through an Apple Shortcut) instead of pressing the hotkey. Count failures over 20 dictations against the hotkey.
4. **Murmur wake word beside Voice Control.** Turn on the wake word, leave the send
   word empty, Voice Control on. 20 wakes at normal distance; then 10 minutes of a
   podcast playing. Count misses, false wakes, and whether Voice Control acted on
   anything dictated.
5. **Murmur silence-stop in the real room.** With a fan or other background
   noise on, check every wake-started dictation ends by itself (issue #82).
6. **hands-free (rogertruong7) false wakes.** Run `hands-free tune`, then the same
   podcast test as 4. Any false wake will end with Return, so test only in
   TextEdit.
7. **TypeWhisper API round trip.** Enable the API; `curl` start, status, stop,
   status. Pass: `is_recording` goes true then false, and the text lands in the
   focused app. Then check whether silence-stop ends an API-started dictation.

## Unknowns

- Whether Superwhisper's CLI or URL scheme can report recording state, and whether
  `switch` avoids the space bug.
- Whether Superwhisper will add a wake word; nothing published suggests it.
- Whether Murmur picks up `defaults` changes while running.
- Whether TypeWhisper for Windows has the dictation endpoints.
- How either wake-word tool's always-open microphone interacts with Voice Control
  and Superwhisper on the same input device.

## Results

Hands-on results on macOS, recorded as each test is run. Each
**verified** result supersedes the **docs** or **claimed** label above for the
same behaviour.

| Test | Date | Version | Result |
|---|---|---|---|
| 1. Superwhisper safe start and stop, by URL | 2026-12-10 | Superwhisper 3.7.0 | **Pass, verified.** `record/start` sent twice: one recording. `record/stop` sent twice: the text was typed once and no new recording started. Both are safe to repeat, unlike the hotkey toggle. |
| 1. Superwhisper safe start and stop, by CLI | 2026-12-10 | Superwhisper 3.7.0, CLI 0.2.0 | **Pass with a workaround, verified.** The CLI's `start` and `stop` run `open superwhisper://record/start` and `…/record/stop` **without `-g`**, so Superwhisper comes to the front, the text field loses focus, and the paste at stop fails with an error sound; the transcript stays in history only. With `open` forced to `open -g`, the CLI typed the text once, like the URL. A connector should open the URLs itself with `open -g` rather than call the CLI for start and stop. The CLI prints "Sent start/stop" and exits 0 whether or not anything changed. |
| 2. Superwhisper `switch` and the space bug | 2026-12-10 | Superwhisper 3.7.0, CLI 0.2.0 | **Fail, verified.** `superwhisper switch Default` works. Switching to a mode whose key contains a space, by display name or by key, prints "Switched to mode…" and exits 0 but changes nothing: the next recording still used the previous mode. Repeated three times. The space bug from the URL scheme is in the CLI too, so a mode Vox creates should have a key without spaces. `switch --json` lists modes but doesn't mark the active one, and nothing reports whether Superwhisper is recording. |
| 3. Reading whether Superwhisper is recording | 2026-12-11 | Superwhisper 3.7.0, CLI 0.2.0 | **Pass, verified.** The CLI has no status command, and with the recording window hidden no window changes. The newest folder in `<appFolderDirectory>/superwhisper/recordings/` appears the moment recording starts, named by its start time; during recording its `meta.json` has `duration` 0 and `output.ogg` grows, even in silence; at stop `duration` is set. No permission needed. Undocumented, so an update could change it (ADR-0021). |
