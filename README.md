# Luma Vox

![Luma Vox](assets/brand/luma-vox-intro.png)

Switch your voice-control systems with spoken commands — from Talon, to the operating system's own voice control, to dictation and back — without touching anything.

> **Status: early.** On macOS, Vox switches between Apple Voice Control and
> Superwhisper by voice, and pastes dictation with its phrases removed. Talon,
> sleep and wake, and other platforms are on the
> [roadmap](docs/design/mvp-roadmap.md).

`vox` coordinates the voice tools already installed on a machine. It is a
control plane, not a speech system: it decides which voice system owns command
interpretation at any moment and moves between them deterministically. It is not
a speech recognizer, a dictation engine, or a replacement for anything it drives.

## Why it exists

Working hands-free on a Mac takes two voice systems, because no single one does
both jobs well. Apple Voice Control is very good at navigation (moving focus,
clicking, scrolling) and poor at dictation. A dictation tool such as Superwhisper
is the reverse. Using both means switching between them - typically using a mouse or keyboard -
... something something hands free.

## Example

Say "luma dictate", say what you want typed, then "luma over": Superwhisper
records, Vox pastes the text without the phrase, and Voice Control is back in
Command Mode. The same from a terminal:

```bash
vox setup                         # install what Vox needs, and print the phrases to add
vox dictate                       # dictation on
vox command                       # dictation off: paste, and back to commands
vox status                        # whether Vox is on, partly on or off, and why
vox mode voice-control spelling   # put Voice Control in Spelling Mode
vox suspend                       # Voice Control acts only on Vox's phrases
vox resume                        # Voice Control's own commands back
vox off                           # everything off; "luma off" by voice
vox on                            # Voice Control back on, ready for commands
```

## Where to go next

- [Setup](docs/setup.md) — install Vox and start using it
- [Maintainers](docs/maintainers.md) — build from source and check a change
- [Glossary](docs/glossary.md) — what each term means. It is the source of
  truth for terms, and changes when the design does.
- [Requirements](docs/requirements.md) - project requirements
- [Settings](docs/settings.md) — every setting, its default, and where to set it
- [Skills](skills/) — agent skills for working with Vox, such as tuning the trigger word
- [MVP roadmap](docs/design/mvp-roadmap.md) — the plan to the MVP, through the first release
- [Design](docs/design/) — research and earlier concepts behind it
- [Tools to learn from](docs/design/prior-art.md) — projects that solved part of this already

## License

Licensed under the [Apache License 2.0](LICENSE).
