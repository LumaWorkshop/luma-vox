# Installing Vox's phrases

Vox's phrases reach it through Voice Control custom commands, each opening a
`vox://` link (ADR-0020). This document lists the ways those custom commands
can get into Voice Control, and how `vox doctor` can check them. It records
options, not a choice.

Checked: 2026-12-11, on macOS 27. Terms are the [glossary](../glossary.md)'s;
`<trigger>` is the trigger word, "luma" by default (ADR-0004).

## Installing them

| # | Route | The person does | Status |
|---|---|---|---|
| 1 | **Vox writes them directly** into Voice Control's settings, backing up first, then tells Voice Control its settings changed ([option 9](voice-control-options.md)) | Nothing | **Tested: works,** with no restart. Undocumented, so it could change in any macOS release. |
| 2 | **Vox writes an import file;** the person clicks Import Custom Commands… in Voice Control's settings and picks it | One import | Untested: the file's format, and whether importing adds to or replaces a person's existing commands. |
| 3 | **By hand,** with `vox setup` printing each phrase and its link | Types each one | Works now |

### 1. Vox writes them directly

Voice Control keeps custom commands in the preference domain
`com.apple.speech.recognition.AppleSpeechRecognition.CustomCommands`, one
entry per command: the phrase per language, the scope (any app), the type
(`URL`), the link, and whether it is enabled. After a change, System Settings
posts `DictationIMNotificationClientCommandSettingsChanged`.

- **Would give:** setup with nothing to do by hand, and updates when the
  trigger word changes.
- **Catch:** undocumented, so it could change in any macOS release. Writing
  another program's settings risks a person's own commands, so Vox backs them
  up first, says exactly what it changed, and can undo it (ADR-0016).
- **Test first:** with a backup, write one harmless command, send the message,
  and check that Voice Control runs it and Settings lists it; then restore.

### 2. Vox writes an import file

Voice Control's settings have Import Custom Commands… and Export Custom
Commands… (and the same for vocabulary). `vox setup` would write a file of
Vox's commands for the person to import.

- **Would give:** Voice Control does the installing itself, from one click.
- **Catch:** if importing replaces rather than adds, a person would lose
  their own commands. The format is undocumented.
- **Test first:** export a person's commands to learn the format, then import
  a file of one harmless command and check that their existing commands are
  still there.

### 3. By hand

What `vox setup` does now: it prints each phrase and the link it opens, to add
in Voice Control's Commands settings with When using Any App and Perform Open
URL.

- **Gives:** a route that always works.
- **Catch:** several commands to type, and to retype when the trigger word
  changes.

Whichever route installs them, the others stay as fallbacks: if writing
directly stops working, the import file; if that fails, by hand.

## Checking them

Custom commands can be read from the same preference domain without any
permission, so `vox doctor` can check, for each phrase Vox expects:

- **present and correct:** the right phrase, opening the right `vox://` link,
  enabled;
- **missing:** with the fix for whichever install route is in use;
- **wrong:** opening a different link, turned off, or using an old trigger
  word after it changed;
- **duplicated:** two commands with the same phrase, which can confuse Voice
  Control.

## Results

Hands-on results, recorded as each test is run.

| Test | Date | macOS | Result |
|---|---|---|---|
| 1. Vox writes them directly | 2026-12-12 | 27 | **Pass.** After backing up the domain (ADR-0038), a custom command written with `defaults write` (a `Custom.<time>` key holding the phrase, `CustomType` `URL`, the link, system-wide scope and `Enabled`), then `DictationIMNotificationClientCommandSettingsChanged`, appeared in System Settings exactly as written and ran by voice at once, with no restart. Deleting it and sending the message again left the other commands as backed up, except `CustomModifyDate`, which System Settings re-stamps on every command when the Commands window opens; comparisons with a backup must ignore it. System Settings' Commands window doesn't refresh when the commands change: Voice Control uses them at once, but the window shows the old list until it's closed and reopened, so setup should say so. |
