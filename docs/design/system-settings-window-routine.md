# The `system-settings-window` routine

A connector routine that turns Voice Control on or off by pressing the switch on
System Settings' Voice Control page, through the Accessibility API, as a person
would. It is option 4c in [voice-control-options.md](voice-control-options.md),
where its hands-on results are recorded. This document is its design and the
cases it must handle; ADR-0041 records the decision.

Terms are the [glossary](../glossary.md)'s.

## Why this routine

On macOS 27 the Shortcuts action that turned Voice Control on and off reports
success and does nothing ([voice-control-shortcut-failure.md](voice-control-shortcut-failure.md)).
This routine works on 27, on and off, and stays useful as a fallback even if a
better routine is found.

## How it works

1. **Check first.** Read `CommandAndControlEnabled`. If Voice Control is already
   in the wanted state, do nothing: don't open System Settings.
2. **Get to the page without showing it.**
   With `system_settings_window_on_start` set to `show`, the same steps run
   without hiding.
   - If System Settings isn't running, open it hidden at the Voice Control page:
     `open -j -g "x-apple.systempreferences:com.apple.Accessibility-Settings.extension?VoiceControl"`.
   - If it is running, hide it first, then navigate inside its hidden window by
     pressing buttons through the Accessibility API. Don't use the link: it
     un-hides the app and restores a minimized window.
3. **Press the switch** with the Accessibility action `AXPress`.
4. **Check after.** Poll `CommandAndControlEnabled` until it reads the wanted
   state, up to a time limit. The switch has done its part only once it does.
5. **Leave System Settings hidden,** by default. It is one ⌘-Tab or Dock click
   away, on the Voice Control page. See [Settings](#settings) for the
   alternatives.

Every step matches a fixed identifier rather than a name, so the routine
doesn't depend on the display language:

| Element | Where | Identifier |
|---|---|---|
| Accessibility | sidebar button | `com.apple.settings.accessibility` |
| Voice Control | button on the Accessibility page | `AX_FEATURE_VOICECONTROL` |
| Voice Control's switch | the Voice Control page | `AX_VOICE_CONTROL_ENABLED` |

The sidebar's rows have no readable text; their buttons carry the identifiers.

The prototype found elements by walking the window's whole element tree,
which took most of its 3 to 4 seconds. `vox-helper`, searching the tree
directly through the Accessibility API, took 0.6 to 0.9 seconds with System
Settings already running and 1.7 seconds from a cold start, run from a
terminal. It also reads the switch's value, and presses only if it differs.

### What we learned getting here

- **The link reveals System Settings** when it's already running, whether it was
  hidden or minimized, and raises its window above the others, though without
  taking keyboard focus.
- **Pressing through the Accessibility API never reveals it.** Navigating and
  pressing inside a hidden window kept it hidden throughout.
- **Unhiding raises the window** above the others, wherever it was before, and
  no program can put it back at its old depth. Hence leaving it hidden.
- **Each press took effect within 250 ms,** with no dialog, on and off.

## Cases

| # | Case | Expected | Status |
|---|---|---|---|
| 1 | System Settings not running | Open hidden, switch, then follow `system_settings_window_on_done` | Passed, leaving it hidden; about 4 s in the prototype |
| 2 | Open and visible, on another page | Hide, navigate by identifiers, switch, leave hidden | Passed |
| 3 | Open but already hidden | Same as 2, with nothing to hide | Passed; about 3 s in the prototype |
| 4 | Open and minimized, by the person | Quit System Settings, then carry on as in case 1; see [Minimized windows](#minimized-windows) | Passed; about 4 s in the prototype |
| 5 | A dialog or sheet open in System Settings | Quit System Settings, then carry on as in case 1; with `system_settings_window_on_dialog` set to `stop`, change nothing and say why | Passed both ways, with Keyboard Shortcuts' sheet open: quitting switched Voice Control in about 4 s; stopping changed nothing, in about 0.1 s |
| 6 | Voice Control already in the wanted state | Do nothing at all, not even open System Settings | Passed |
| 7 | Accessibility permission missing | Fail clearly, and `vox doctor` says how to fix it | To test |
| 8 | Run from a phrase, through Vox.app and `vox-helper`, not a terminal | Same results | Passed: "luma shutdown" ran `vox off` through Vox.app in 1.2 s; Voice Control took a few tries to recognize the phrase |
| 9 | Slow start, such as a first launch after login | Wait for each element, up to a time limit, instead of fixed pauses | Design only |
| 10 | The window settings other than `hide` | Show the window while working, or afterwards show it, quit it, or restore it | Passed: `close` and `restore` quit a System Settings Vox opened, `restore` left a hidden one hidden, `show` left it visible, and a bad value is refused |

## Results from `vox on` and `vox off`

Run from a terminal on macOS 27, with the routine built into `vox-helper`:

- `vox off`: quit Superwhisper and turned Voice Control off in 0.7 s; System
  Settings stayed hidden.
- `vox on`: started Superwhisper, turned Voice Control on and put it in Command
  Mode in 1.6 s; System Settings stayed hidden and never took focus.
- `vox on` when already on: changed nothing, in 0.1 s.
- The activity log recorded which routine switched Voice Control, though the
  screen showed one line.

## Navigating from any page

The first build failed from two starting points, and the helper named the step
each time:

- **Already on, or inside, Accessibility:** pressing the Accessibility sidebar
  button does nothing when it is already selected, so the Voice Control button
  never appeared. The routine now presses General first, waits until nothing
  from inside Accessibility is showing, then presses Accessibility.
- **A press made as soon as its button appears can be ignored.** Each press is
  now repeated, up to three times, until the next page's element appears.
- **Hiding a visible window briefly rebuilds what the Accessibility API
  sees,** so the switch on a page that is showing may not be found at once. When
  the window's title says it is on the Voice Control page, the routine waits up
  to 2 seconds for the switch before navigating. The title is a name, so in
  another language it navigates instead, which works, only slower.
- **A cold start can take longer than 5 seconds** to show the switch, so it
  gets 10, and navigates if the link didn't land on the page.
- **Quitting a visible System Settings showed its window closing,** so the
  routine now hides it before quitting.

Afterwards, every starting point worked, and System Settings never came to the
front:

| Starting point | Off | On |
|---|---|---|
| Hidden, on the Voice Control page | 0.6 s | 0.6 s |
| Not running | 1.2 s | 1.0 s |
| Visible, on the Voice Control page | 2.9 s | 2.9 s |
| Hidden, on another page | 4.0 s | 3.8 s |

## After updating to macOS 27.2.1

Vox's permission survived the update, and Voice Control came back off after
the restart. `vox on` turned it on in 4.5 s, the first start of System
Settings after a restart being slow; then `vox off` took 0.4 s and `vox on`
1.4 s. System Settings stayed hidden throughout.

## Minimized windows

A minimized System Settings window exposes only its sidebar through the
Accessibility API, not the page, so the switch can't be found or pressed. Vox
never minimizes the window; this is about a person having minimized it. A first
prototype pressed the sidebar button, waited 10 seconds for the Voice Control
button, gave up and changed nothing.

Un-minimizing the window while the app is hidden doesn't help: it made System
Settings visible and the active app, taking keyboard focus. The link restores a
minimized window too. So a minimized window can't be used without showing it.

**Decided:** the routine quits System Settings and carries on as if it hadn't
been running, opening it as `system_settings_window_on_start` says. The person
loses only a window they weren't using. With `system_settings_window_on_done`
set to `restore`, Vox can't put the window back minimized without showing it,
so it treats it as a System Settings Vox opened.

## Dialogs

A dialog or sheet open in System Settings covers the page. **Decided:** by
default the routine quits System Settings and carries on, so switching just
works. What can be lost is only what was typed into a dialog that saves on OK,
such as a Wi-Fi password or a new user's details; most System Settings changes
take effect at once. Someone who would rather keep it can set
`system_settings_window_on_dialog` to `stop`.

## Settings

Three settings: when the routine starts using the window, when it finds a
dialog, and when it's done. The names are proposed and may change.

| Setting | Values | Default |
|---|---|---|
| `system_settings_window_on_start` | `hide`: work out of sight<br>`show`: work where the person can see it | `hide` |
| `system_settings_window_on_dialog` | `quit`: quit System Settings and carry on<br>`stop`: change nothing, and say why | `quit` |
| `system_settings_window_on_done` | `hide`: leave it hidden<br>`show`: leave it visible, which raises it above other windows<br>`close`: quit System Settings<br>`restore`: put it back as it was: quit it if Vox opened it, hidden if it was hidden, visible if it was visible | `hide` |

With the defaults, System Settings is never seen, and stays running afterwards,
hidden, which makes the next switch faster; `restore` or `close` leave nothing
running that the person didn't start.

## Risks

- **System Settings changes between macOS releases,** which breaks scripts like
  this one; every published script of this kind for earlier releases broke on
  a later one. `vox doctor` should check the identifiers still resolve.
- **It needs the Accessibility permission,** which Vox.app already holds.
- **A person working in System Settings at that moment** would see it disappear.
- **The switch can get out of step with Voice Control,** leaving Vox unable to
  switch it; being tracked in
  [switch-out-of-step.md](../issues/switch-out-of-step.md).

## Next

1. Prototype it as one script handling cases 1 to 6 and 9, and test 3, 4 and 5.
2. Write the ADR: connector routines tried in order, this one first until a
   better one is proven, and the settings above.
3. Build it in Go, in `vox-helper`, and test cases 7 and 8.
