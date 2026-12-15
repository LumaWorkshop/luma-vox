# Where Vox reads each state

`vox status` and `vox doctor` report what each voice system is doing. This
document records where each piece of state is read from, and what is
reported as `unknown` rather than guessed (R15). It is agreed before phase 3
of the [MVP roadmap](mvp-roadmap.md); field names and values are ADR-0009's.
Terms are the [glossary](../glossary.md)'s.

**The rule:** a field is reported only from something Vox read just now. What
Vox can't read is `unknown`, with a note saying why. What Vox did earlier,
such as the last time it set Command Mode, may be shown as history, never as
the current state.

## The sources

| Part | Field | Read from | Confidence |
|---|---|---|---|
| Dictation | `status`: recording or not | Superwhisper's recordings folder, as `vox command` already reads it | Proven |
| Dictation | running | Whether Superwhisper's process is running | Easy |
| Dictation | Vox Superwhisper mode active | Superwhisper's `activeModeKey` setting | Proven |
| Commands | `status`: Voice Control on or off | The `CommandAndControlEnabled` preference in `com.apple.Accessibility`: 1 on, 0 off | Proven: followed on and off in two watches. Voice Control's processes don't follow it |
| Commands | `mode`: Command Mode or another | Nothing to read: Vox only sees Voice Control's reply to the switch it sends | `unknown`, or "last set by Vox" with the time; never reported as current |
| Commands | asleep or awake | The `CACPersistentSleepState` preference in `com.apple.speech.recognition.AppleSpeechRecognition.prefs`: 1 asleep, 0 awake | Proven: followed sleep and wake in two watches. Read only while Voice Control is on |
| Vox | `status` | Follows from the parts above | Derived |
| Background | `status` | Whether the Vox app is installed and registered for `vox://` | Easy |

## Results

Hands-on results, recorded as each source is checked.

| Source | Date | macOS | Result |
|---|---|---|---|
| `vox status` through every state | 2026-12-12 | 27 | **Pass,** confirming both preferences: Voice Control read on, asleep, on, off and on through sleep, wake, off and on, and Superwhisper's running, recording and mode followed quitting, reopening and a dictation. |
| Voice Control on, off, asleep | 2026-12-12 | 27 | **Readable from preferences.** Watching twice a second while Voice Control was put to sleep, woken, turned off and turned on: `CACPersistentSleepState` went 0 → 1 → 0 with sleep and wake, and `CommandAndControlEnabled` went 1 → 0 → 1 with off and on, each within a few seconds. The `DictationIM` process ran throughout and `VoiceControlUIService` came and went on its own, so processes can't show on or off. An earlier watch of the same steps saw no change at all, unexplained, so both stay to be confirmed by the phase 3 proof. Turned back on, Voice Control came up in Dictation Mode rather than Command Mode; `vox status` can't show that, since the mode can't be read, and `vox command` put it back. A setting for the mode it starts in may prevent it ([voice-control-options.md](voice-control-options.md), option 10), and the sleep preference matches option 11's finding that it reports the state. |
