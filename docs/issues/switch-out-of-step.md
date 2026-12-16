# Voice Control's switch out of step with Voice Control

**Status:** open, being tracked. Cause not yet known; a second try is in
place to recover from it (attempt 1), and has recovered one occurrence.

Sometimes the [`system-settings-window`](../design/system-settings-window-routine.md)
routine presses System Settings' Voice Control switch to turn Voice Control
on, the switch moves to on, and Voice Control doesn't start. After that, the
switch and Voice Control disagree, and Vox can't recover on its own. This
records what is known, so we understand the problem before fixing it.

Terms are the [glossary](../glossary.md)'s.

## What happens

1. `vox on` presses the switch. System Settings receives the press, and its
   switch shows on, but macOS never turns Voice Control on:
   `CommandAndControlEnabled` stays 0.
2. Vox waits 2 s, sees Voice Control still off, and reports that it wasn't
   turned on. That much is right: Vox doesn't claim success.
3. **From then on, Vox is stuck.** The switch keeps showing on while Voice
   Control is off, even with the window visible and many seconds later. So:
   - `vox on` reads the switch, takes it as already on, and doesn't press;
   - `vox off` reads `CommandAndControlEnabled` as already off, and doesn't
     press either.

   Pressing the switch twice, off and then on, gets Voice Control back on.

## What the system log shows

macOS logs `Set Voice Control enabled: 1` (or `0`) each time it really
switches Voice Control, and System Settings' Accessibility extension logs
`sendAction:` each time its switch is pressed. Both are kept in the persistent
log, so past failures can be looked at with:

```bash
/usr/bin/log show --last 3d --style compact --predicate \
  '(eventMessage CONTAINS "Set Voice Control enabled") OR
   (process == "AccessibilitySettingsExtension" AND eventMessage CONTAINS "sendAction")'
```

In zsh, `log` alone is a built-in command; use `/usr/bin/log`.

- **Every press that worked** is followed by `Set Voice Control enabled`
  within about 10 ms.
- **Each failure** is a press with no `Set Voice Control enabled: 1` after it.
- **Turning off logs `Set Voice Control enabled: 0` twice,** the second about
  0.2 s after the first. What the second one is, isn't known.

## Occurrences

All found by Vox's own testing, on macOS 27.2.1 with Superwhisper running.

| Date | During | Press came after the off | Notes |
|---|---|---|---|
| 2026-12-13 | `scripts/system-check`, starting with System Settings not running | 0.4 s after the second "enabled: 0" | The checks after it failed too, as "already on" |
| 2026-12-14 | `vox off` then `vox on -v` | 0.1 s after the second "enabled: 0" | |
| 2026-12-16 | `vox off` then `vox on -v`, the press made through a permission handoff (ADR-0049) | 0.45 s after the second "enabled: 0" | Recovered: the second try, after reopening System Settings, turned Voice Control on 3 s after the first press |

## What has been ruled out

Each tried on 2026-12-14, and worked every time:

- **Pressing on soon after off,** with the helper alone: 0, 0.5, 1 and 2 s
  after Voice Control read off.
- **Superwhisper starting** 0.3 s before the press.
- **`vox off` then `vox on`,** five times in a row, and three times earlier.
- **Timing alone:** in the log, presses that worked came as little as 0.15 s
  after the second "enabled: 0", sooner than one of the failures.

## Ideas not yet tested

- **System Settings keeps its own idea of the switch.** It may flip the switch
  when pressed and not look at the real setting afterwards. Test: turn Voice
  Control on another way, such as the Accessibility Shortcut, with System
  Settings open, and see whether the switch follows. If it doesn't, the switch
  can also go stale whenever something else switches Voice Control.
- **Something in Voice Control's start-up refuses the request.** Its detailed
  log isn't kept, so the next failure needs a live `log stream` running to see
  it.
- **Keys pressed at the wrong moment:** keys go to whatever has focus while
  System Settings opens, hides and quits, so a particular key, such as
  Backspace or Command-Tab, pressed at exactly the wrong moment might
  interfere. Not tested yet: it would need the right key at the right time,
  so it is hard to provoke on purpose.
- **What System Settings had been doing beforehand:** in one failure it had
  just been started, in the other it had been running hidden for a day.

## Resolution attempts

Each attempt, newest last: what changed, and what has been seen since.

### 1. A second try with System Settings quit first, 2026-12-15

**Changed:** when the `system-settings-window` routine's press takes no
effect, Vox tries once more, with vox-helper's `--quit-first` option: it quits
a running System Settings and opens it again, hidden, so the page reads Voice
Control's real state, then presses if the switch needs it. A failure now says
what the helper saw, such as "pressed, but Voice Control wasn't on within 2s"
or "the switch showed on, but Voice Control was off"; a second try that works
is reported as "with system-settings-window, after reopening System Settings".

This works around the stuck state rather than its cause, which is still
unknown. If the reopened page still shows on while Voice Control is off, the
failure says so, which tells us System Settings isn't the only thing out of
step.

**Seen since:** two runs of `scripts/system-check`, with a live log running:
20 presses, each followed by `Set Voice Control enabled`, so the failure
didn't happen and the second try wasn't needed. On 2026-12-16 it recovered
a real occurrence (see [Occurrences](#occurrences)); the system check that
followed made 8 presses, and each took.

## Other fixes considered

- Pressing twice, off and then on, when the switch and Voice Control
  disagree. Not chosen: it relies on a press that changes nothing, and
  quitting and reopening System Settings is something the routine already
  does, for minimized windows and dialogs.

## Next

- Keep a live log running during `scripts/system-check` and tests, to catch
  the next failure in detail.
- Run the System Settings test above.
- Add each new occurrence to the table, and say whether the second try
  recovered it.
