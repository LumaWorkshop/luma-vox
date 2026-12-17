# Luma Vox

![Luma Vox](assets/brand/luma-vox-intro.png)

Vox is the missing piece that makes a workstation truly hands-free.

Navigate. Dictate. Switch tools. All using only your voice.

## What it is

> **Status: early.** macOS only, with Apple Voice Control and Superwhisper.
> Talon, sleep and wake, and other platforms are on the
> [roadmap](docs/design/mvp-roadmap.md). "luma" is the trigger word for now.

Vox is a small command-line tool that coordinates the voice tools you already
use. It's a control plane, not a speech system: it decides which voice system
is listening, and switches between them when you say so. Say "luma dictate" and
Superwhisper starts recording; say "luma over" and what you said is pasted and
Apple Voice Control is listening for commands again.

## Why

Working hands-free on a Mac takes two voice systems, because neither does both
jobs well. Apple Voice Control is very good at navigating: moving focus,
clicking, scrolling. It's poor at dictation. A dictation tool such as
Superwhisper is the reverse. Switching between them usually means reaching for
the keyboard or mouse, the one thing you were trying not to do. Vox seamlessly
handles the switching for you.

## Examples

> [!NOTE]
> Unmute before watching the demo.

https://github.com/user-attachments/assets/8eabc5b1-9e73-4c83-9ca4-239691c29d28

Speak out loud:

```text
"luma dictate"                 starts dictation recording
"Meet me at noon tomorrow."    you speak
"luma over"                    the sentence is pasted; Voice Control takes commands again
"luma off"                     nothing listens until running: vox on
```

From a terminal:

```bash
vox setup     # install what Vox needs, and add its phrases to Voice Control
vox doctor    # check every part, and say how to fix what's wrong

vox on        # everything on, ready for commands
vox status    # whether Vox is on, partly on or off, and why
vox off       # everything off

vox help      # learn what commands are available and what they do
```

## Getting started

- [Setup](docs/setup.md) — install Vox and start using it
- [Settings](docs/settings.md) — every setting, its default, and where to set it
- [Skills](skills/) — agent skills for working with Vox, such as tuning the trigger word

For contributors:

- [Maintainers](docs/maintainers.md) — build from source and check a change
- [Glossary](docs/glossary.md) — what each term means
- [Roadmap](docs/design/mvp-roadmap.md) — the plan to the MVP
- [Design](docs/design/) and [requirements](docs/requirements.md) — research and the reasoning behind Vox
- [Tools to learn from](docs/design/prior-art.md) — projects that solved part of this already

## License

Licensed under the [Apache License 2.0](LICENSE).
