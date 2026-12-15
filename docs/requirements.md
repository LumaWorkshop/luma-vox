# Requirements

What has to be true for Vox to have done its job, without choosing how. Designs
are judged against these; when a design shows one is wrong, change it here first.

Terms are the [glossary](glossary.md)'s. `<trigger>` is the trigger word that
starts every spoken phrase, "luma" by default.

Priority: **Must**, **Should**, **Later**. Requirements marked *(proposed)* were
inferred rather than stated by the maintainer, and await the maintainer's review.

## Working hands-free

| # | Requirement | Priority | Check |
|---|---|---|---|
| R1 | Navigate by voice: move focus, click, scroll, open apps. | Must | A day's navigation with no keyboard or mouse. |
| R2 | Dictate text by voice into whatever has focus. | Must | Dictate a paragraph into a text field and into a terminal. |
| R3 | Switch from navigation to dictation and back by voice alone. | Must | 20 round trips, no keyboard or mouse. |
| R4 | Navigation and dictation never collide: dictated words never trigger commands, and commands are never typed as text. | Must | Dictate text full of command words ("click", "scroll down", "open"); nothing happens but typing. |
| R5 | Words used to start, stop or switch never appear in the typed text. | Must | Over the 20 round trips in R3, no trigger word is typed. |
| R6 | Switching works the first time. | Must | At least 19 of 20 switches work on the first try. (Proposed threshold.) |
| R7 | Switching needs no configuration in between: once you've switched, you can start working. | Must | After each switch in R3, start working straight away, without changing a setting, choosing a mode, or saying anything first. |
| R8 | Dictation can type correctly for code: in a terminal or code editor, it types what a command line or code needs. | Should | Dictate a shell command into a terminal; it runs as intended once you press Return. |

## Control and trust

| # | Requirement | Priority | Check |
|---|---|---|---|
| R9 | Every voice system Vox drives can also be controlled from the command line, so voice commands, scripts and a person typing all use the same commands. | Should | Each switch in R3 can be done by typing a `vox` command. |
| R10 | The dictation tool is swappable without changing how Vox is used. | Must | Replacing the dictation tool changes configuration, not commands. |
| R11 | Both native voice control and Talon are supported as command recognizers, and you can choose either, for maximum flexibility. | Must, MVP open | Every switch in R3 works with either command recognizer. |
| R12 | Never stranded: after any switch there is still a way back by voice. Turning everything off deliberately is the one exception, and says how to get back. *(proposed)* | Must | After each command, a voice command can still reach Vox, except after `vox off`. |
| R13 | You always know which voice system is active - either through visual or auditory cues, or both. *(proposed)* | Should | A icon in the top bar, or sound/spoken cue on every switch. |
| R14 | Stray audio (a video, a podcast, someone else talking) never submits text or runs a command. *(proposed)* | Should | 10 minutes of a podcast playing: nothing submitted, nothing run. |
| R15 | Vox reports what is actually running, and says when it can't tell rather than guessing. *(proposed)* | Must | `vox status` matches reality in every state, and says "unknown" where it can't read. |
| R16 | Speech is processed on the machine, not sent to a cloud service. *(proposed)* | Should | No network traffic while dictating. |
| R21 | Only one command recognizer is ever active, never two at once, including while switching between them. | Must | Over 20 switches between Voice Control and Talon by voice, no command is ever acted on by both. |
| R22 | If a command recognizer fails to become active, Vox returns to the previous one. | Should | With Talon quit, `vox role command talon` leaves Voice Control active and says Talon failed. |

## Scope

| # | Requirement | Priority | Check |
|---|---|---|---|
| R17 | Works on macOS. | Must | — |
| R18 | Works on Windows and Linux. Not part of the MVP. | Later | — |
| R19 | Vox does not do navigation or dictation itself; it coordinates tools that do. Whether it listens for a few phrases of its own is open. *(proposed)* | Must | — |
| R20 | Nothing in the MVP's design rules out Windows and Linux: a choice that only works on macOS is made knowingly and kept behind a connector. | Must | Each design choice names what it would be on Windows and Linux, or why that's not known yet. |

## Open questions

- **Does the command recognizer need turning off at all?** If it could stay on
  all day, R3 and R4 may be mostly about dictation, not navigation.
- **Is R6's 19-of-20 the right bar,** or does seamless mean higher?
- **How fast must a switch be?** No requirement yet; a few seconds may be fine,
  or may not.
