---
name: vox-test-run
description: Test that everything Vox does still works, for maintainers, after a new macOS, Superwhisper or Vox version, or before a release. Runs every vox-walkthrough step briskly plus the edge cases, and records the result.
---

# Test run

Checks that Vox still works with the versions installed now: after a macOS
or Superwhisper update, after a change to Vox, and before a release. It runs
every step of `skills/vox-walkthrough/SKILL.md`, without the explanations,
then the edge cases below, and records the result.

**Report, don't fix.** This skill finds out what works and records it. It
doesn't change Vox, its settings, or the Mac to make a check pass, even
when the fix looks obvious. For each failure, say what it means and what to
do about it, so whoever fixes it starts from a diagnosis; the fix happens
outside the test run, as its own change.

Checks come from `vox status --json` and the activity log
(`~/.local/state/vox/activity.log`), not from "it worked". Ask the person
only for what Vox can't see, such as what was pasted.

## 1. Record what is being tested

```bash
sw_vers -productVersion
defaults read /Applications/superwhisper.app/Contents/Info.plist CFBundleShortVersionString
git rev-parse --short HEAD
```

Then install this build and check it: `go install ./cmd/vox`, `vox setup`
(everything unchanged, or changed only as this version intends),
`scripts/check`, and `vox doctor`, which should end "All checks passed".

## 2. The system check

Run `scripts/system-check`. It switches Voice Control off and on, shows
System Settings briefly, and puts everything back at the end, so say so
before running it. Read its full report in `docs/reports/`, not only the
summary, and for each result say what it means using the table below.

| Check | If it fails, it means | Why it matters | Recommend |
|---|---|---|---|
| `vox doctor` | One of the dependencies doctor reads changed, or Vox isn't set up | Everything else relies on these | Follow doctor's own fix line; if the fix line is wrong or missing, doctor needs fixing too (ADR-0045) |
| Command Mode message | Voice Control no longer answers the message that sets its mode | Vox can't return Voice Control to Command Mode after dictating | Check the message names in `docs/design/dependencies.md` against Voice Control's log |
| `system-settings-window`, each starting point | System Settings changed: a page, an identifier, or how it opens | `vox on` and `vox off` stop working, and with them "luma shutdown" | Read the report's detail for the step that failed; see `docs/design/system-settings-window-routine.md`. "The switch showed on, but Voice Control was off" is the open issue in `docs/issues/switch-out-of-step.md`: add the occurrence there |
| System Settings comes to the front | The routine no longer stays out of sight | It interrupts whoever is working | Same design doc, under Cases |
| Suspend and resume | The catalogue of built-in commands, or how one is switched off, changed; or resume no longer puts things back exactly | Commands may still work while suspended, or settings may not come back as they were | `docs/design/suspend.md`, under How it could break |
| `defaults import` merges | macOS now replaces instead of merging | `vox restore` deletes entries it no longer needs to; harmless, but its extra step can go | Simplify `vox restore` |
| Shortcuts routine | Expected to fail on macOS 27, where Apple's "Set Voice Control" action does nothing | — | Nothing, while it fails as expected |

**If the Shortcuts routine passes,** Apple's action works again. That
matters: ADR-0041 keeps `system-settings-window` first only until a better
routine exists, and a Shortcut switches Voice Control without touching
System Settings at all. Run `vox on --routine shortcuts -v` as well; if both
pass, report that it's time to revisit ADR-0043 and put the Shortcuts
routine first, with `system-settings-window` as the fallback. Don't change
the order in the test run.

**Every second try** (a result saying "after reopening System Settings") is
an occurrence of `docs/issues/switch-out-of-step.md`, even when the check
passed: record it there, with whether the second try recovered it.

## 3. The walkthrough

Run each of its steps as a check, skipping the explanations. Note any step
that fails, and keep going unless the rest depend on it.

## 4. Edge cases

- **Repeated phrases:** "luma dictate" twice gives one recording (the second
  logs "was already recording"); "luma over" twice pastes once.
- **Superwhisper quit:** with Superwhisper quit, `vox status` says how to fix
  it; then say "luma dictate" and record what happens (it may open
  Superwhisper), checking the log's outcome says clearly what went wrong if it
  didn't start.
- **Voice Control off:** `vox command` from the terminal says Voice Control
  didn't confirm Command Mode, after pasting.
- **An image on the clipboard:** copy an image, dictate, then ⌘V pastes the
  image.
- **Where it pastes:** dictate into TextEdit, a browser's text field, a
  terminal and a code editor; each gets the text once.
- **Each trimming setting:** with `VOX_TRIM_NEAR_MISSES=off`,
  `VOX_TRIM_MISHEARD_ENDING=off` and `VOX_SMART_TRIM=off` in turn,
  `vox trim --ended-by-phrase` keeps what that setting would remove.
- **Settings file:** a mistyped key, such as `trigger_alias`, makes `vox status`
  or `vox trim` refuse with its name.
- **Logging:** with `log_phrases` on, pastes log `removed=` or `kept=`; with
  it off, the log holds no text at all.
- **On and off:** `vox off -v` and `vox on -v` each switch Voice Control with
  `system-settings-window`, and System Settings never appears.
- **Suspend** (ADR-0044): `vox suspend -v`, then in System Settings' Voice
  Control Commands window (reopened) every built-in command is unticked;
  "Show numbers once" does nothing and "luma over" runs; then `vox resume -v`,
  and the Commands window is as before. Anything still ticked while suspended
  means the catalogue or its conventions changed (docs/design/suspend.md).

## 5. Record the result

Add a row to `docs/test-runs.md`, creating it if this is the first run:
the date, the macOS, Superwhisper and Vox versions, the system check's
summary line, and pass or fail for the walkthrough and each edge case, with
a short note for each failure and the recommendation given. Record
results only, in general terms: never dictated text, app content, or anything
about the person or their computer beyond the versions. Propose the row and
commit it once agreed.
