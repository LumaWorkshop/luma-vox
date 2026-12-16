# Setting up Vox

How to install Vox on a Mac and start using it by voice. Terms are the
[glossary](glossary.md)'s.

## What you need

- **macOS 27.** Vox is tested on macOS 27; earlier versions may work, but
  aren't tested.
- **[Superwhisper](https://superwhisper.com),** installed and working.
- **[Go](https://go.dev/dl/) 1.27 or later,** to install Vox.

## 1. Install vox

```bash
go install github.com/lumaworkshop/luma-vox/cmd/vox@v0.1.0
```

This puts `vox` in Go's bin folder, `$(go env GOPATH)/bin` unless you've set
`GOBIN`. Check it's on your `PATH`:

```bash
vox --version
```

## 2. Set it up

```bash
vox setup
```

This installs the Vox app, its helper and Vox's Superwhisper mode, and adds
Vox's phrases to Voice Control's commands, backing up your commands first.
Run it again at any time: it changes only what's missing or out of date.

macOS then asks two things about the Vox app. Allow both, once:

- **Documents:** Vox reads Superwhisper's recordings there.
- **Accessibility,** called Device Control and Data Access on newer macOS:
  Vox pastes the text you dictate. Open System Settings and turn on Vox
  under Accessibility.

## 3. Check it

```bash
vox doctor
```

Each row is `[ok]`, or says what's wrong and how to fix it.

## 4. Turn it on

```bash
vox on
```

This starts Superwhisper and turns on Voice Control in Command Mode. From
here on, everything works by voice:

| Say | What happens |
|---|---|
| "luma dictate" | Superwhisper starts recording |
| "luma over", or "luma command" | Vox pastes what you said, without the phrase, and returns to commands |
| "luma suspend" / "luma resume" | Voice Control acts on Vox's phrases alone, then on everything again |
| "luma off" | Everything off. Nothing listens until you type `vox on` |

"luma" is the trigger word for now; it may change in a later release.

## Tips

- **Pause before a phrase.** Voice Control runs a phrase only when it's
  said on its own, so pause about half a second to a second after you stop
  speaking before you say "luma over".
- **"Wake up" is unreliable.** If you say "Go to sleep" to Voice Control,
  it may take several tries to wake it by voice. Clicking "Wake Up" on Voice
  Control's panel works at once.
- **`vox status`** says whether Vox is on, partly on or off. Partly on means
  some of it is running and some isn't, such as Superwhisper quit while Voice
  Control listens: `vox on` brings up the rest, and `vox off` stops it all.

## Removing Vox

```bash
vox uninstall
```

This removes what setup added, backing up Voice Control's commands first,
and says how to remove `vox` itself.
