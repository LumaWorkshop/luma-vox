# Typed vox on and vox off need the terminal's Accessibility permission

**Status:** fixed by a permission handoff (ADR-0049), for v0.1.1. Found
while setting Vox up on a Mac where the terminal hadn't been allowed
Accessibility.

Terms are the [glossary](../glossary.md)'s.

## What happens

Typed in a terminal that isn't allowed Accessibility, `vox on` and `vox off`
fail to switch Voice Control:

```text
Voice Control wasn't turned off
  system-settings-window: vox-helper settings-window: vox-helper: Accessibility isn't allowed, so it can't use System Settings: not allowed
```

The same switches work when spoken: "luma off" turns everything off.

## Why

The [`system-settings-window`](../design/system-settings-window-routine.md)
routine presses System Settings' switch through `vox-helper`, which needs
Accessibility. macOS grants that permission to the app that started the
helper (ADR-0028):

- **Spoken:** the phrase opens a `vox://` link, the Vox app runs `vox`, and
  the Vox app's permission applies. `vox setup` asks for it.
- **Typed:** the terminal runs `vox`, and the terminal's permission applies.
  Nothing asks for it.

A terminal that already had Accessibility for another reason hides the
problem, which is why it wasn't seen earlier.

## Impact

- `docs/setup.md` step 4, `vox on`, fails for a newcomer whose terminal isn't
  allowed.
- `vox doctor` checks the Vox app's permission, not the terminal's, so it
  reports nothing wrong.
- Whether a switch works depends on where it was started, and on which
  terminal.

## Workaround

Allow the terminal under System Settings > Privacy & Security >
Accessibility, then quit and reopen it. Or switch by voice.

The workaround is broader than Vox needs: Accessibility lets an app control
the Mac, and granted to a terminal, it covers every program run in it, such
as scripts, installers and agents. The Vox app runs only `vox`, which accepts
a short list of links, so granting it alone is narrower.

## Proposed fix: the Vox app runs the step

A typed `vox on` or `vox off` hands the System Settings step to the Vox app,
the way a spoken phrase already does, so the Vox app is the only app ever
granted Accessibility, whichever terminal is used.

Open questions:

- **How the step is handed over:** the typed command opens a `vox://` link
  that the Vox app passes back to `vox`, which runs the helper with the Vox
  app's permission.
- **How the result comes back:** the typed command waits for the step's
  result, success or the exact failure, and reports it as its own.
- **Who may open the link:** any program can open a `vox://` link, and
  turning Voice Control on starts listening, so the link must only work when
  `vox` itself asked for it.
- **Always, or only when the terminal isn't allowed:** always is the same for
  everyone; only when needed is a little faster.

**Time it adds:** opening a link the Vox app handles took about 100 ms, and
about 300 ms the first time, while the app started (2026-12-16, three tries).
Switching Voice Control itself takes 0.5 to 3 s.

## Resolution

ADR-0049 answered the open questions: every `vox on` and `vox off` not
started by a link makes a permission handoff, with a handoff ticket.

Tested on 2026-12-16:

- Typed in a terminal **not** allowed Accessibility, `vox off` and `vox on`
  worked.
- `scripts/system-check` passed; each of its 8 switches went through the Vox
  app.
- Neither `docs/setup.md` nor `vox doctor` needed a change: the Vox app's
  permission, which setup already asks for, now covers typed switches too.
