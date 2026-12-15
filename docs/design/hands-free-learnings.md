# Prior art — what `hands-free` already proved

Vox supersedes an existing working tool. Everything below is **verified on a real
machine**, not inferred, and should be treated as settled constraint rather than
something to rediscover during Phase 5 and Phase 9.

Source: the `hands-free` script, a bash script of about 14 KB, with its design notes.

---

## Scope of the prior art

```text
enable    Superwhisper running in its hands-free mode  +  Voice Control on
disable   Voice Control off; Superwhisper deliberately left alone
status    state of both, plus whether init has been run
init      sign and install two Voice Control shortcuts (one click each)
```

macOS only. Off macOS every command warns and exits 0 so provisioning does not break.

The script doesn't use Talon.

---

## Apple Voice Control

### Reading state works. Writing it does not.

```sh
defaults read com.apple.Accessibility CommandAndControlEnabled   # "1" | "0" | absent
```

Absent means off. This key is **reported state, not a control** — writing it has no
effect on the running service.

The switch lives behind the private Mach service
`com.apple.speech.CommandAndControl.utility`, callable only by code holding
entitlements Apple does not issue:

```text
com.apple.private.security.storage.universalaccess
com.apple.private.tcc.allow
com.apple.security.temporary-exception.mach-lookup.global-name
```

### Shortcuts.app is the only workaround

Shortcuts runs Apple's own entitled accessibility extension on our behalf, and
`shortcuts run` works headlessly **once the shortcut exists**.

Installing one cannot be headless: `open foo.shortcut` raises an *Add Shortcut*
confirmation sheet, and `shortcuts list` stays empty until a human clicks it.
`~/Library/Shortcuts/Shortcuts.sqlite` is a CloudKit-synced Core Data store behind
a live daemon — readable, but not safe to write.

This is why `vox init` must exist, must be interactive, and must be run once per
machine. It cannot be folded into non-interactive provisioning.

### The shortcut serialization is load-bearing

Both shortcuts drive one action:

```text
com.apple.UniversalAccess.UASettingsShortcuts.UAToggleVoiceControlIntent
```

Verified parameters:

| Shortcut | `WFWorkflowActionParameters` |
| --- | --- |
| Voice Control On | *empty* — no `state`, no `operation` |
| Voice Control Off | `state: 0` |

The intent's own enum definitions (`operation: turn=1, toggle=2`, `state: on=1, off=2`)
**fail at run time** with a bare "An unknown error occurred" when used. The table above
is what the Shortcuts editor emits and what actually works. Do not "correct" it.

Because the on-case carries no parameters, it is unknown whether it means *turn on* or
*toggle*. The prior art never depends on the answer: it reads current state first and
only runs a shortcut when a change is genuinely needed. **Vox must preserve that
discipline** — check-then-act, never fire-and-assume.

### Both tools are flaky and must be bounded

- `shortcuts run` **can hang**, sometimes after the shortcut has already taken
  effect. Bound it with a watchdog, discard the exit status, and poll
  `CommandAndControlEnabled` as the only trustworthy signal. Turning Voice Control
  back on this way is reliable; the unreliable part is triggering it by voice.
- `shortcuts sign` intermittently returns "Failed to modify some records". Retry ~3×.
- `shortcuts sign` **rejects any input not named `*.shortcut`** regardless of content,
  and the output filename becomes the installed shortcut's name. Stage a copy under the
  desired name before signing.

### Command Mode is permanently unavailable

`startCommandMode` and `setPersistentSleepState:` sit behind the same entitled service.
The accessibility Shortcuts extension publishes exactly one Voice Control tool:

```console
$ sqlite3 ~/Library/Shortcuts/ToolKit/Tools-prod.*.sqlite \
    "select id from Tools where id like '%oiceControl%';"
com.apple.UniversalAccess.UASettingsShortcuts.UAToggleVoiceControlIntent
```

On/off only. **No Command Mode action, and no sleep/wake action.**

Consequences for Vox:

- `MacNativeVoiceProvider` has `can_sleep = false` and `can_wake = false`. Its only
  lifecycle is on/off. This is a hard capability boundary, not a gap to close.
- Until the user says "Command mode", Voice Control **types what it hears** into the
  focused window. Vox must instruct the user, exactly as `hands-free` does.

---

## Superwhisper

### Detection and lifecycle

```sh
pgrep -qf "/superwhisper.app/Contents/MacOS/"     # running?
open -gj -a superwhisper                          # launch: -g no focus steal, -j hidden
osascript -e 'quit app "superwhisper"'            # quit
```

Bundle id `com.superduper.superwhisper`. It is a menu-bar app with no CLI.

### Modes are the real control surface

```sh
defaults read com.superduper.superwhisper activeModeKey        # e.g. "long form"
defaults read com.superduper.superwhisper appFolderDirectory   # e.g. ~/Documents
```

Modes live in `<appFolderDirectory>/superwhisper/modes/*.json`. Read them with
`plutil -extract name raw -o - <file>` — `plutil` parses JSON, so no extra interpreter
is needed.

**Display name and key are unrelated strings.** A mode's file, its `name` and its `key` can all differ:

| File | `name` | `key` |
| --- | --- | --- |
| `long form.json` | Dictation | `long form` |
| `default.json` | Default | `default` |

Always resolve by display name. Never hardcode a key.

### The URL scheme has a space bug

```sh
open "superwhisper://mode?key=<key>"
```

Preferred, but superwhisper **does not decode the query value** — `%20`, `+`, and a
literal space all fail silently for keys containing spaces. A mode keyed with a space,
such as `long form`, can't be reached this way, so the fallback runs every time.

Fallback, and the order is required:

```text
1. quit superwhisper
2. wait until it is no longer running
3. defaults write activeModeKey / lastSelectedModeKey
4. relaunch
5. verify activeModeKey
```

A running superwhisper **rewrites its own defaults on quit**, so writing before it exits
is silently discarded.

---

## The finding that bears on Decision 2

A setup that starts and stops dictation *through Voice Control*, such as a custom
command that presses Superwhisper's recording shortcut, needs **Voice Control
listening while dictation is active**: it is the thing that ends the dictation. On
macOS with this topology, sleeping the native recognizer during dictate mode does not
merely lose convenience, it removes the only hands-free way to stop dictating.

The two run at once by design: the stop phrase reaches Superwhisper's microphone
before recording ends, so the dictation needs the phrase removed afterwards, which a
Superwhisper mode's instructions can do.

This is the "scrub the activation keywords from the dictation output" item in Phase 6 —
already solved, via mode instructions rather than post-processing.

Decision 2 therefore has a strong default on macOS: **ignore/ignore**, i.e. `vox dictate`
leaves the command recognizer alone and `vox native` leaves dictation alone. A different
answer is only viable with a different handoff mechanism, such as a Talon wake word or a
hardware hotkey that does not depend on the command recognizer.

---

## Capability mapping this implies

```text
MacNativeVoiceProvider (Apple Voice Control)
    can_detect_state          yes    defaults read, cheap and reliable
    can_activate              yes    after init; via shortcuts run
    can_deactivate            yes    after init; via shortcuts run
    can_sleep / can_wake      no     no action published
    supports_custom_commands  yes    this is how Voice Control invokes vox
    requires_setup            yes    vox init, interactive, once per machine

SuperwhisperProvider
    can_detect_state          yes    pgrep + activeModeKey
    can_activate              yes    launch + select mode
    can_deactivate            partial  quit only; there is no "listening off" state
    can_start/stop_recording  unverified  Option+Space is a hotkey, not an API
    requires_setup            yes    mode must exist and carry scrub instructions
```

`vox doctor` must be able to report, distinctly:

```text
shortcuts not installed          → run vox init
shortcut installed but run hung  → state unverifiable, not necessarily failed
mode named X not found           → dictation provider misconfigured
Command Mode not active          → Voice Control is typing, tell the user to say it
```

---

## Carried-forward unknowns

```text
Does superwhisper:// expose record/stop, or only mode?
    Info.plist registers superwhisper and superwhisper-debug schemes.
    The prior art only ever uses ?mode=. Worth probing before assuming hotkey-only.

Can the space bug be avoided by renaming a mode's key rather than its name?
    Would restore the fast path and remove the quit/relaunch cycle entirely.

Everything about Talon.
    The prior art doesn't cover it. No prior art exists for wake, sleep, or status.

Whether "Voice Control On" is turn-on or toggle.
    Unresolved and deliberately un-depended-upon. Keep check-then-act.
```
