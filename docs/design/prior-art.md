# Tools to learn from

Projects that have already solved part of what Vox does, and what Vox takes
from each. Learning from one means reading how it works, never copying its
code unless its licence allows and a decision record says so.

## hands-free

A macOS bash script that turns Voice Control and Superwhisper on and off; Vox
grew out of it.

- **Learned:** Shortcuts as the way to turn Voice Control on and off, reading
  its state rather than trusting what was asked, and bounding `shortcuts run`
  with a timeout. Written up in
  [hands-free-learnings.md](hands-free-learnings.md).

## Macrowhisper

<https://github.com/ognistik/macrowhisper>. An open-source companion for
Superwhisper that runs actions on its finished transcripts. Swift, GPL-3.0,
actively maintained, runs as a background service.

- **Learned, for [option 4](clean-text-options.md#4-vox-pastes-the-trimmed-text-itself)
  of keeping phrases out of dictated text:**
  - it watches `recordings/` and each recording's `meta.json` with file-system
    events, re-reading the file on every change;
  - a transcript is final when `result` (or `llmResult` with a language model)
    is non-empty, plus `roundTripTime` when realtime output is on; not when
    `duration` is set;
  - it ignores recordings that existed at start, bursts of several at once,
    and meeting recordings, and treats a recording with no audio after a while
    as cancelled;
  - it pastes by putting text on the clipboard and pressing ⌘V with a
    `CGEvent`, which needs the Accessibility permission;
  - it saves the whole clipboard when recording starts and puts it back after
    pasting, only if it still owns the clipboard;
  - stripping a trailing phrase, it moves the phrase's ending punctuation onto
    the text.
- **Avoid:** relying on people to turn Superwhisper's pasting off by hand, its
  most common cause of double pastes; pressing Escape blindly to close
  Superwhisper's window; restoring only text to the clipboard.
- **Licence:** GPL-3.0, so its ideas only.

## dictation-glow and portbay

<https://github.com/raineorshine/dictation-glow>,
<https://github.com/portbay-app/portbay>. Both observe Voice Control's
dictation messages from an ordinary program.

- **Learned:** that Voice Control's distributed notifications can be heard
  without any permission ([option 8](voice-control-options.md)).

## osx_scripts

<https://github.com/maxfortun/osx_scripts>. Includes a script that writes
Voice Control's custom commands into its preferences.

- **Learned:** where custom commands are stored and their shape
  ([option 9](voice-control-options.md)), for installing Vox's phrases
  automatically later.

## Superwhisper's CLI

<https://github.com/superultrainc/superwhisper-cli-release>. Superwhisper's
own command line, for history, modes and recording.

- **Learned:** that its `start` and `stop` open the record links without
  keeping focus, which breaks the paste; Vox opens them with `open -g`
  ([dictation-tools.md](dictation-tools.md#results)).
