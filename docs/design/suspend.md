# Suspend

**Suspended:** a Vox state where Voice Control stays on and listening, but acts
only on the permitted commands; every other command is filtered: heard, but not
acted on (ADR-0044). `vox suspend` and "luma suspend" go into it; `vox resume` and
"luma resume" come back. It is option 14 in
[voice-control-options.md](voice-control-options.md), first called quiet mode.

It applies to voice only: commands typed or run by a program still work.
Suspend is here to stay. Suspended means listening but not acting, except on
the phrases Vox lets through; asleep means not listening at all, except for the
wake phrase. It pauses on request, and is the basis of a dictation guard.
Voice Control's own sleep comes back only with "Wake up", which is unreliable,
and Vox can only drive it through Voice Control's menu, which flashes on
screen; suspend avoids both. Decided in ADR-0044, including which of Vox's
phrases work while suspended.

Terms are the [glossary](../glossary.md)'s.

## How it would work

1. **Suspending:** Vox switches off every built-in Voice Control command in
   its settings, then sends the "settings changed" message, so Voice Control
   reloads them.
2. **While suspended:** Voice Control is awake, but only custom commands work,
   Vox's among them.
3. **Resuming:** a Vox phrase, a custom command like any other, runs Vox,
   which puts every built-in command back exactly as it was, including any the
   person had switched off themselves.

## What we know

Checked 2026-12-12 on macOS 27.2.1.

- **The catalogue:** every built-in command, with its identifier and English
  phrases, is in
  `/System/Library/PrivateFrameworks/SpeechRecognitionCommandServices.framework/Versions/A/Resources/en.lproj/CommandStrings.strings`:
  700 commands, such as `System.SwitchToApplication` ("Open <app>"),
  `System.ShowElementNumbersContinuously` ("Show numbers") and 187 under
  `Text.`, which include dictated punctuation. Other languages have their own
  `.lproj` folders.
- **The mode phrases are built-in commands,** such as `System.StartCommandMode`
  ("Command mode"), so they would be off while suspended. Vox changes modes by
  message, so it doesn't need them.
- **Voice Control's own sleep and wake are built-in commands too:**
  `System.SleepListening` ("Go to sleep") and `System.WakeListening` ("Wake
  up").
- **A built-in command is switched off** by writing `{Enabled = 0}` under its
  identifier in
  `com.apple.speech.recognition.AppleSpeechRecognition.CustomCommands`, the
  domain that holds custom commands. Settings only holds the ones someone has
  changed, so most built-ins have no entry at all.
- **Tested:** with "Show numbers" switched off and Voice Control reloaded,
  saying "Show numbers" didn't show numbers, while "Show numbers once", a
  different command left on, still did.
- **Suspending part way misbehaves:** with "Show numbers" off, Voice Control ran
  the next-best match instead, `System.SwitchToApplication`, and opened the
  Numbers app. So suspending must switch off every built-in command, not some.

## Full test

Run by hand on macOS 27.2.1, with the snapshot approach below:

- **Suspending:** every built-in command in the English catalogue was set to
  `{Enabled = 0}`, keeping anything else stored with it, in a single
  `defaults import`, then the "settings changed" message was sent. Writing took
  0.01 s and the message 0.03 s. System Settings' Commands window then showed
  them unticked, while custom commands, Vox's among them, stayed ticked.
- **Mac-only variants:** three commands stayed ticked: Close Spotlight, Stop
  listening Mac and Start listening Mac. For a few commands the catalogue has
  only a Mac-specific id, such as `AppSpotlight.Cancel_OSX`, while System
  Settings on a Mac stores it under the id without `_OSX`. Switching off the
  plain id too, for every `_OSX` id, left nothing ticked: 705 entries in all.
- **Resuming:** putting back the 23 entries that had settings before and
  deleting the 682 Vox had added took 3.6 s, and left the commands identical to
  a backup taken before the test.
  Nearly all of that was one `defaults delete` per entry, each a new process.
  Removing them all from one process instead, through `NSUserDefaults` (or
  `CFPreferencesSetMultiple`), took 0.09 s for 700 entries on a test domain,
  against 3.25 s one at a time, so resuming can be as fast as suspending.
- **Both, fast:** a second full run on the real commands, switching off the
  `_OSX` base ids from the start and resuming with one import and one process
  removing entries, took 0.05 s to suspend all 705 and 0.12 s to resume, and
  again left the commands identical to the backup.
- **By voice,** 2026-12-13: suspended in 0.06 s, "Show numbers once", "Open
  Safari" and "Command mode" did nothing, while "luma over" ran; Voice
  Control's log shows only that custom command running. Resumed in 0.10 s,
  leaving the commands identical to the backup.

## How it could break

- **New commands** in a macOS update are picked up if Vox reads the catalogue
  each time, rather than keeping a list.
- **A changed convention,** like the `_OSX` one, or a moved catalogue, would
  leave some commands working while suspended. That fails safe: resuming
  touches only the snapshot's entries, and the way back is a custom command,
  so nothing is lost and no one is stranded.
- **Other languages:** the ids are the same in every language, but some
  commands exist only in some; reading every language's catalogue covers them.
- **Checks:** `vox doctor` can check the catalogue is there and readable, and
  the `vox-test-run` skill can suspend and look for anything still ticked in
  the Commands window.

## Open questions

- **The person's own custom commands,** the ones not opening `vox://` links:
  leave them working while suspended, or switch them off too.
- **How soon after the reload** Voice Control starts filtering its commands;
  within the seconds a person takes to speak, as far as tested.

## Putting things back: a snapshot

Vox undoes only what Vox did. Suspending, it snapshots the entries it is
about to change; resuming, it puts back those entries and nothing else.
Anything else changed in the meantime, by the person or anyone, is left alone.

- **The snapshot is written to disk before anything changes,** in Vox's state
  directory, so coming back still works after a crash or a restart, and
  `vox recover` can use it too.
- **While a snapshot exists, Vox is suspended:** suspending again does
  nothing, and the snapshot holding the real settings stays. Resuming uses it,
  then deletes it.
- **Only entries that still hold what Vox wrote are put back,** so a command
  the person changed while suspended keeps their change.
- **Back exactly as it was:** a command with no entry before has its entry
  deleted, not set to on; one that had an entry gets its whole previous value
  back, including anything else stored with it.

This also avoids restoring a whole backup, which `defaults import` can't do
exactly: it merges, leaving entries added since the backup in place.

## Names

**Chosen: suspend / resume,** with the state called suspended. It says what
Vox does: Voice Control's commands are suspended, with their state kept, until
resumed, the computing sense of the words. "Pause" was the main alternative,
easier to remember, but it suggests pausing dictation, and the phrases are
shown by `vox help`, `vox setup` and `vox doctor` anyway. Sleep and wake were
ruled out because they name Voice Control's own state. "Mode" is ruled out by
the glossary: this is a Vox state, not a tool mode.

The maintainer's three picks were suspend / resume, pause / resume and
disable / enable. Also considered: deactivate / activate, commands off / commands on, snooze /
alert, freeze / unfreeze, idle / ready, off duty / on duty, hold / go, halt /
continue, mute / unmute (suggests the microphone is off), quiet / listen
("listen" is close to Voice Control's "Start listening"), and standby / ready
("standby" can be written as one word or two, the trap "shutdown" fell into;
see [trigger-word.md](trigger-word.md)).
