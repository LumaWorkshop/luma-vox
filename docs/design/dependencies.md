# What Vox relies on but doesn't own

Every undocumented detail of other software Vox depends on, and what checks
each (ADR-0045): **doctor**, `vox doctor`, which avoids changing things; the **system
check**, `scripts/system-check`, which maintainers run after each update and
which may open apps and switch things; or the **test run**, the spoken steps
of the `vox-test-run` skill, for what only a person can check. When an update breaks Vox, one of these
changed; doctor should say which. Add a row with every new dependency, in the
same change.

Checked on macOS 27.2.1, 2026-12-13.

## Voice Control

| Dependency | Used by | Checked by |
|---|---|---|
| `com.apple.Accessibility CommandAndControlEnabled` says whether Voice Control is on | `vox status`, `vox on`, `vox off`, every routine's check | **Doctor:** the Voice Control row reads it, and says when it can't |
| `CACPersistentSleepState` says whether it is asleep | `vox status` | **Test run:** say "Go to sleep", and `vox status` shows asleep |
| Custom commands live in `com.apple.speech.recognition.AppleSpeechRecognition.CustomCommands`, as `Custom.<time>` entries opening a URL | `vox setup`, `vox restore`, `vox uninstall`, suspend | **Doctor:** a row per phrase reads them |
| The message `DictationIMNotificationClientCommandSettingsChanged` makes Voice Control reload its commands | setup, restore, uninstall, suspend | **Test run:** after `vox suspend`, built-in commands do nothing |
| `SetRecognizerMode.*` messages set its mode, and `RecognizerModeChanged` confirms | every return to Command Mode | **System check:** `vox mode voice-control command` gets its reply |
| The catalogue of built-in commands, `CommandStrings*.strings` in SpeechRecognitionCommandServices' `.lproj` folders, and the `_OSX` convention | suspend | **Doctor:** the built-in commands row counts them |
| A built-in command is switched off by `{Enabled = 0}` under its id | suspend | **Test run:** while suspended, nothing is ticked in the Commands window |

## System Settings

| Dependency | Used by | Checked by |
|---|---|---|
| The link `x-apple.systempreferences:com.apple.Accessibility-Settings.extension?VoiceControl` opens the Voice Control page | `system-settings-window` | **System check:** `vox off` and `vox on` with System Settings not running |
| The identifiers `com.apple.settings.general`, `com.apple.settings.accessibility`, `AX_FEATURE_VOICECONTROL` and `AX_VOICE_CONTROL_ENABLED` | `system-settings-window` | **System check:** `vox off` and `vox on` from each starting point: not running, hidden, visible, minimized |
| The Accessibility permission (Device Control and Data Access) lets Vox's app press keys and switches | pasting, `system-settings-window` | **Doctor:** the Accessibility row |

## Superwhisper

| Dependency | Used by | Checked by |
|---|---|---|
| `superwhisper://record/start` and `stop` links | `vox dictate`, `vox command` | **Test run:** dictating by voice |
| Recordings in its recordings folder, with a duration that is set when recording stops | knowing whether it is recording | **Doctor:** the recordings access row |
| Modes as JSON files in its modes folder | Vox's Superwhisper mode | **Doctor:** the mode row |
| Its bundle id, `com.superduper.superwhisper` | `vox on`, `vox off` | **Doctor:** the running row |

## Apple Shortcuts

| Dependency | Used by | Checked by |
|---|---|---|
| The action `UAToggleVoiceControlIntent` switches Voice Control | the `shortcuts` routine | **System check:** `vox off --routine shortcuts`; it fails on macOS 27 |
| `shortcuts list`, `run` and `sign` | setup, the `shortcuts` routine | **Doctor:** the two Shortcut rows use `list` |

## macOS tools

| Dependency | Used by | Checked by |
|---|---|---|
| `defaults import` merges rather than replaces | `vox restore`, which deletes what the backup lacks | **System check:** `vox restore` leaves the commands exactly as backed up |
| `osacompile`, `codesign`, `lsregister`, `tccutil` | `vox setup`, `vox uninstall` | **Test run:** `vox setup` at the start |
