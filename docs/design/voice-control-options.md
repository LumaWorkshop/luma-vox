# Ways to control Voice Control

Apple Voice Control is good at navigation and hard to control from outside.
This document lists every known way a connector could control it, how far each
goes, and what is still untested. It records options, not a choice.

Checked: 2026-12-10, on macOS 27; options 1, 6, 7, 8 and 11 tested hands-on on
2026-12-11. Options 7 to 12 first came from reading Voice Control's program files
without running anything (**static**), plus third-party reports (**claimed**);
each is untested until its result is recorded under [Results](#results).
Terms are the [glossary](../glossary.md)'s. What is already
proven about Voice Control is in [hands-free-learnings.md](hands-free-learnings.md)
and is not repeated here.

## What we know

As of 2026-12-11, on macOS 27, a connector can:

| Need | How | Accessibility permission |
|---|---|---|
| Put it into Command Mode | Send the "set recognizer mode" message (option 7) | Not needed |
| Know when it sleeps or wakes | Listen for its state messages (option 8) | Not needed |
| Read whether it is asleep | The menu bar item's label (option 1) | Needed |
| Put it to sleep and wake it | Press "Stop Listening" or "Start Listening" in its menu bar menu (option 1) | Needed; the menu flashes open |
| Read which mode it is in | The mode toggles in the same menu (option 1) | Needed; the menu flashes open |
| Turn it on and off | Shortcuts (option 3) | Not needed |

There is no way to sleep or wake it without the Accessibility permission:
the setting (option 11), Siri's messages and the private service (option 6) all
failed or are closed. The menu route works, but the menu visibly opens and
closes on every press.

## What a connector would want

- Make Voice Control active and inactive reliably.
- Put it to sleep and wake it, so it stops acting on speech without being
  turned off, and keeps listening for its wake phrase.
- Put it into Command Mode, so that no one has to say "Command mode" after it
  starts.
- Read its state: enabled, asleep, in Command Mode.
- Install its custom commands without the user clicking through Settings.

## Where Voice Control lives

- **`DictationIM`** (`/System/Library/Input Methods/DictationIM.app`, launchd
  label `com.apple.DictationIM`) is Voice Control's host process. It also owns
  the private control service of option 6, and also runs for keyboard
  Dictation, so its presence alone doesn't mean Voice Control is on.
- **The menu bar item** `com.apple.menuextra.voice-control` is hosted by
  `MenuBarAgent`. Its accessibility label reads "Voice Control, Awake" or
  "Voice Control, Sleeping", readable without opening anything.
- **The menu** it opens is drawn by `ControlCenter`. It holds "Stop Listening",
  "Start Listening", the modes (Dictation, Command, Spelling, Swift) as toggles
  whose values show which is on, the language, the microphone, and a link to
  Settings. Its items exist only while the menu is open.
- **`VoiceControlUIService`**, an XPC service inside `DictationIM`, was expected
  to draw a floating window. On macOS 27 it was not running and no such window
  appeared; the menu bar replaced it.

## Voice Control's modes

Voice Control is always in one recognizer mode, which decides what it does
with speech. Each can be set from outside with a "set recognizer mode"
message (option 7); Command Mode and Spelling Mode have been tested, and
each confirmed with a reply. What each mode does
is from Apple's descriptions.

| Mode | Message, after `com.apple.VoiceControl.SetRecognizerMode.` | What it does |
|---|---|---|
| Command Mode | `NoDictation` | Only commands are acted on; nothing is typed. Vox puts Voice Control here when returning to commands |
| Dictation Mode | `NormalDictation` | The default: speech is typed, and commands still work. Voice Control comes back on in this mode |
| Spelling Mode | `SpellingDictation` | Types letter by letter, from letters or the phonetic alphabet ("alpha bravo"), for names, passwords or unusual words |
| Number mode | `NumberDictation` | Types digits rather than words |
| Swift mode | `SwiftCodeDictation` | Apple's mode for dictating Swift code, such as in Xcode: spoken code is written as Swift syntax. It has its own user guide in Voice Control |

The mode can't be read back; Vox sees only Voice Control's reply when it sets
one (option 8). Which mode Voice Control starts in may be a setting
(option 10).

## Options

| # | Option | On/off | Sleep/wake | Command Mode | Status |
|---|---|---|---|---|---|
| 1 | Press the items in Voice Control's menu bar menu | No | **Yes** | Reads it; setting untested | **Tested: works**; menu flashes |
| 2 | Never turn it off | Not needed | By voice only | Once per session | Ready to try |
| 3 | Shortcuts on/off | Yes | No | No | Proven on older macOS; **tested: fails on 27** |
| 4a | The Accessibility Shortcut, switching directly | Yes | No | No | Untested |
| 4b | The Accessibility Shortcut's menu | Yes | No | No | **Tested: works from a program**, on and off; **last resort only**: locks the computer while open |
| 4c | Scripting System Settings' switch | Yes | No | No | **Tested: works, hidden**, on and off; fragile |
| 5 | Speak Voice Control's own commands to it | Yes | Yes | Yes | Last resort |
| 6 | Apple's private control service | Yes | Yes | Yes | Ruled out; confirmed closed |
| 7 | Send the "set recognizer mode" message | No | No | **Yes** | **Tested: works** |
| 8 | Listen for Voice Control's state messages | Reads it | Reads it | Only that it changed | **Tested: works** |
| 9 | Write custom commands, then send "settings changed" | — | — | — | **Tested: works** |
| 10 | Hidden setting for the mode it starts in | No | No | Maybe, at start | Untested; speculative |
| 11 | The `CACPersistentSleepState` setting | No | No | No | **Tested: fails** |
| 12 | System Settings' new Shortcuts actions | Yes | No | No | Not offered in the Shortcuts editor on 27.2.1 |
| 13 | Send Siri's messages | No | No | No | **Tested: no effect** |
| 14 | Suspend: switch off every built-in command | No | **In effect**, woken by a Vox phrase | Stays in it | **Tested for one command: works**; see suspend.md |
| 15 | The Accessibility Shortcuts menu bar item | Yes | No | No | Untested; needs the item added |
| 16 | Control Center's Voice Control control | Yes | No | No | Untested; reported buggy on 26 |
| 17 | Ask Siri | Yes | No | No | Untested by program; visible |

Option 9 doesn't switch anything; it installs custom commands, the half of the
Voice Control connector that lives inside Voice Control.

**Turning Voice Control on and off** is options 3, 4a to 4c, 5, 6, 12 and 15
to 17. Since
option 3 stopped working on macOS 27 (see
[voice-control-shortcut-failure.md](voice-control-shortcut-failure.md)), this
is where new routes for on and off are added as they are found.

### 1. Press the items in Voice Control's menu bar menu

Older macOS showed a small floating window with a Sleep / Wake Up button. On
macOS 27 the same controls are in Voice Control's menu bar menu (see
[Where Voice Control lives](#where-voice-control-lives)). macOS's accessibility
interface lets a program with the Accessibility permission press on-screen
items, so a connector can open the menu and press "Stop Listening" or
"Start Listening".

- **Gives:** sleep and wake, confirmed by option 8's message within a second.
  Reads whether it is asleep from the menu bar item's label, and which mode it
  is in from the menu's toggles.
- **Catch:** needs the Accessibility permission for whatever runs `vox`. The
  menu visibly flashes open and closed on every press, because its items exist
  only while it is open. Breaks if Apple changes the menu. Pressing a mode toggle
  would probably set the mode too, but option 7 already does that without the
  menu.
- **How:** find the menu bar item by its identifier among `MenuBarAgent`'s menu
  bar extras, press it, wait for the item to appear in `ControlCenter`'s
  accessibility tree, and press it.

### 2. Never turn it off

Voice Control stays on all day. The connector never switches it. Pausing it uses
its own spoken commands, "Go to sleep" and "Wake up", which keep it listening for
the wake phrase.

- **Would give:** no on/off to manage at all, and "Command mode" said once per
  session instead of after every start.
- **Catch:** pausing is by voice only, or by option 1 with its menu flash. A command
  recognizer that is awake during dictation can act on dictated words.
- **Test first:** say "Go to sleep", then "Wake up". Do commands work at once, or
  does Voice Control need "Command mode" again?

Options 1 and 2 combine: Voice Control on all day, the connector putting it to
sleep during dictation and waking it afterwards, with Command Mode set once.

### 3. Shortcuts on/off

What the prior art uses: two Shortcuts that turn Voice Control on and off,
installed once by hand, run with `shortcuts run`. See
[hands-free-learnings.md](hands-free-learnings.md).

- **Gives:** on and off, with state read from `CommandAndControlEnabled`.
- **Catch:** on and off only. `shortcuts run` can hang, so it needs a timeout and
  a check of the state afterwards. After every start, Voice Control waits for
  "Command mode" and types what it hears until then.
- **On macOS 27 it fails,** both on and off: the action reports success and
  changes nothing. Why is in
  [voice-control-shortcut-failure.md](voice-control-shortcut-failure.md).

### 4. The Accessibility Shortcut, or scripting System Settings

The Accessibility Shortcut is a key combination, ⌥⌘F5, or a triple press of
Touch ID, that switches accessibility features on and off. Which features it
offers is set in System Settings › Accessibility › Shortcut, and Voice Control
is one of them. On a keyboard whose top row does brightness and volume, it
works with fn held or not.

It is not the Shortcuts app. The key combination is received by
`UniversalAccessControl.app`, and the menu it shows is drawn by `ControlCenter`,
which uses the same `UAShortcutManager` code as option 3's action. Unlike that
action's extension, `ControlCenter` holds both the microphone allowance and
Voice Control's private service entitlement (see
[voice-control-shortcut-failure.md](voice-control-shortcut-failure.md)), which
fits the menu working by hand where option 3 fails. `UniversalAccessControl.app`
holds neither, so if it switches Voice Control itself when only Voice Control
is ticked, option 4a could fail as option 3 does (static; untested).

Vox would read `CommandAndControlEnabled` first and press only when a change is
needed, then check the change took, since every route here toggles rather than
setting on or off.

#### 4a. Switching directly

With only Voice Control ticked, the key combination switches it without showing
anything.

- **Would give:** on and off, with no Shortcuts and no window.
- **Catch:** the person must untick every other feature, which takes the menu
  away from the key combination and from Touch ID for those features. Whether
  macOS honours the key combination when a program sends it, rather than a
  person pressing it, is untested.

#### 4b. Through the menu

With several features ticked, the key combination shows a menu of them. Vox
would send the key combination, then press "Voice Control" in the menu through
the Accessibility API, as option 1 presses items in Voice Control's menu.

- **Would give:** on and off, whatever the person has ticked, as long as Voice
  Control is one of them.
- **Catch:** the menu takes over the computer: every display blurs, leaving
  only the menu, and nothing else can be used until it closes. There are also
  more steps to break. **A last resort only,** never a default routine.
  With the Shortcut page's **Speech** switch on, macOS also says "Accessibility
  Shortcuts" aloud when the menu opens; turning that switch off should silence
  it (untested).
  Needs the Accessibility permission, which Vox.app already has. Whether a sent
  key combination opens the menu, and whether its items can be pressed, are
  untested.

#### 4c. Scripting System Settings' switch

The `system-settings-window` connector routine, designed in
[system-settings-window-routine.md](system-settings-window-routine.md).

Open System Settings at Accessibility › Voice Control, and press its switch
through the Accessibility API.

- **Would give:** on and off, needing nothing set up beforehand.
- **Catch:** the page changes between macOS releases, which breaks the script;
  every published script of this kind for earlier releases broke on a later
  one. Every step can match a fixed identifier rather than a name, which
  doesn't depend on the display language: the sidebar button
  `com.apple.settings.accessibility`, the Accessibility page's button
  `AX_FEATURE_VOICECONTROL`, and the switch `AX_VOICE_CONTROL_ENABLED` (read
  on macOS 27).
  System Settings needn't appear on screen: opened with `open -j`, it stays
  hidden, and its switch can still be read and pressed. If System Settings is
  already open, there is only one window, and the link moves it to the Voice
  Control page, and raises it above other windows, though without taking
  keyboard focus; hiding or minimizing it first doesn't help, since the link
  reveals it. Instead, Vox can hide it and navigate inside the hidden window
  through the Accessibility API, by fixed identifiers: the sidebar button
  `com.apple.settings.accessibility`, then the button `AX_FEATURE_VOICECONTROL`
  on the Accessibility page. That keeps it hidden throughout. Afterwards Vox
  can return it to its page, but unhiding it raises the window above the
  others, so leaving it hidden, as ⌘H would, may be better.

### 5. Speak Voice Control's own commands to it

Voice Control can do everything a connector wants when it hears the right
words: "Command mode", "Go to sleep", "Wake up". A connector could say them, by
playing speech into Voice Control's microphone through a virtual audio device
that mixes the user's voice with Vox's.

- **Would give:** the only known way to set Command Mode from outside.
- **Catch:** needs a virtual microphone installed and selected in Voice Control.
  Failures would be hard to understand. Simulated speech can misfire, and the
  cross-platform concept ruled it out on principle. Revisit that only if nothing
  else reaches Command Mode.

### 6. Apple's private control service

The switch, sleep, wake and Command Mode all live behind a private service that
only code holding entitlements Apple does not issue may call. See
[hands-free-learnings.md](hands-free-learnings.md).

- **Would give:** everything.
- **Catch:** unreachable without weakening macOS security, which Vox will never
  ask its users to do. Ruled out.
- **Confirmed:** the service is `com.apple.speech.CommandAndControl.utility`,
  hosted by `DictationIM`, which requires the Apple-only entitlement
  `com.apple.private.CommandAndControl.utility` of its callers.

### 7. Send the "set recognizer mode" message

`DictationIM` listens on the distributed notification center for five
messages, from any sender:

```text
com.apple.VoiceControl.SetRecognizerMode.NoDictation         commands only: Command Mode
com.apple.VoiceControl.SetRecognizerMode.NormalDictation     Dictation Mode
com.apple.VoiceControl.SetRecognizerMode.NumberDictation
com.apple.VoiceControl.SetRecognizerMode.SpellingDictation
com.apple.VoiceControl.SetRecognizerMode.SwiftCodeDictation
```

Each sets Voice Control's recognizer mode; see
[Voice Control's modes](#voice-controls-modes) for what each does. No other program on the system
contains these names; they appear to exist for Xcode's Swift coding mode.
Distributed notifications need no entitlement.

- **Gives:** Command Mode from outside, with no permission. With it, nobody has
  to say "Command mode" after Voice Control starts.
- **Catch:** undocumented, so it could change in any macOS release. The other
  four messages, including Dictation Mode, are untested.
- **Evidence:** tested. From Dictation Mode, it switched Voice Control to Command
  Mode at once. Sent with:

  ```sh
  osascript -l JavaScript -e 'ObjC.import("Foundation"); $.NSDistributedNotificationCenter.defaultCenter.postNotificationNameObjectUserInfoDeliverImmediately("com.apple.VoiceControl.SetRecognizerMode.NoDictation", $(), $(), true)'
  ```

### 8. Listen for Voice Control's state messages

`DictationIM` posts these on the distributed notification center, delivered
immediately:

```text
com.apple.VoiceControl.RecognizerModeChanged           whenever the mode changes, with no details
DictationIMNotificationListeningStateChanged           on sleep and wake, start and stop
DictationIMNotificationStartedListening                the dictation lifecycle
DictationIMNotificationStoppedListening
DictationIMNotificationWillStartListening
DictationIMNotificationDidEnterDictationMode
DictationIMNotificationDidExitDictationMode
DictationIMNotificationRecognizerDidPreHeat
```

`DictationIMNotificationListeningStateChanged` carries
`DictationIMNotificationListeningStateValueKey`: 1 for awake, 0 for asleep.

- **Gives:** whether Voice Control is asleep or awake, the moment it changes,
  whether by voice, by hand or by option 1, without polling and without the
  Accessibility permission. That the mode changed, but not which mode.
- **Catch:** undocumented. Messages only tell a listener about changes, so a
  connector learns the state only after something changes, or has to keep a
  listener running.
- **Evidence:** tested, by a listener running while Voice Control was turned on,
  put to sleep, woken, and switched between modes. Also claimed: two open-source
  projects observe the dictation-lifecycle messages live from ordinary programs,
  [dictation-glow](https://github.com/raineorshine/dictation-glow) and
  [portbay](https://github.com/portbay-app/portbay).

### 9. Write custom commands, then send "settings changed"

Voice Control keeps custom commands in an ordinary preference domain,
`com.apple.speech.recognition.AppleSpeechRecognition.CustomCommands`. Each is
keyed `Custom.<id>`, with:

- `CustomCommands`: the phrase, per language (`{en_US = (phrase)}`).
- `CustomScope`: `com.apple.speech.SystemWideScope`, or an app scope with
  `CustomAppName`.
- `CustomType`: what it does. A keystroke (`Shortcut`, with
  `CustomShortcutKeyCode` and `CustomShortcutModifierFlags`), an AppleScript
  file, a Shortcuts workflow (`workflow`, `CustomShortcutsWorkflow`), a menu item,
  a URL, or pasted text.
- `CustomModifyDate` and `Enabled`.

Built-in commands are switched on and off in the same domain
(`"System.Find" = {Enabled = 0}`). When System Settings changes these, it posts
`DictationIMNotificationClientCommandSettingsChanged`, which `DictationIM`
listens for.

- **Would give:** `vox init` installing Vox's custom commands (such as "dictate"
  and "stop dictating", each running `vox`) without the user clicking through
  Settings.
- **Catch:** undocumented, and writing a user's preferences risks breaking their
  own commands, so back up first. A custom command can't trigger a built-in one
  like "Command mode"; there is no such `CustomType`.
- **Evidence:** static, plus the domain's contents seen on disk. Claimed: a public
  script, [registerSpeechCommand.sh](https://github.com/maxfortun/osx_scripts),
  writes the domain and then restarts `DictationIM` instead of notifying it.
- **Test first:** with Voice Control on, back up the preference file, write a
  keystroke command with `defaults write`, send the message, say the phrase, and
  check that Settings lists it.

### 10. Hidden setting for the mode it starts in

At start, `DictationIM` reads `DictationIMDefaultRecognizerMode` from
`com.apple.speech.recognition.AppleSpeechRecognition.prefs`. No Settings screen
uses it. If it takes the same values as option 7, where Command Mode is 1, then
setting it before Voice Control starts would start it in Command Mode.

- **Would give:** Command Mode at every start, even without option 7.
- **Catch:** what the values mean is a guess.
- **Evidence:** static for the key; speculative for what it does.
- **Test first:** with Voice Control off,
  `defaults write com.apple.speech.recognition.AppleSpeechRecognition.prefs DictationIMDefaultRecognizerMode -int 1`,
  turn Voice Control on, and see which mode it starts in. Delete the key
  afterwards.

### 11. The `CACPersistentSleepState` setting

The same preference domain holds `CACPersistentSleepState`. The sleep functions
behind it are in the private service of option 6, so the setting is most likely
a reported copy, like `CommandAndControlEnabled`; nothing was found that reacts
to it.

- **Would have given:** sleep and wake, if it were a control.
- **Evidence:** tested; it isn't. Writing 1 did nothing. After a "settings
  changed" message, Voice Control reloaded and wrote 0 back. It is a report of
  the state.

### 13. Send Siri's messages

`DictationIM` listens for Siri's messages (`com.apple.Siri.SiriDidAppear`,
`SiriDidDisappear`, `startedListening` and `stoppedListening`), apparently to
pause while Siri listens.

- **Would have given:** sleep and wake with no permission.
- **Evidence:** tested; no effect. Sent alone, together, awake and asleep, none
  changed Voice Control's state or produced a state message. It may check that
  Siri is really running.

### 12. System Settings' new Shortcuts actions

Current macOS adds System Settings actions to Shortcuts: "Get Voice Control" and
"Update Voice Control", plus the overlay (item numbers, item names, numbered
grid), fading, sounds, hints, and a link that opens Voice Control's settings.
The older "Set Voice Control" action is still there.

- **Would give:** a second route to on and off if option 3's action misbehaves,
  and overlay settings.
- **Catch:** nothing for sleep, wake or Command Mode. Still needs `shortcuts run`
  and an Apple Shortcut installed.
- **Evidence:** seen in the Shortcuts actions index. "Update Voice Control" is
  the intent `UpdateAxFeatureVoicecontrolEntityValueIntent`, hosted by
  `/System/Library/ExtensionKit/Extensions/AccessibilitySettingsWidgetExtension.appex`,
  with parameters `entity` (an `AxFeatureVoicecontrolEntity`) and `property`
  (true or false), and `openAppWhenRun` false. Unlike option 3's extension, this
  one holds both the microphone allowance and Voice Control's private service
  entitlement, so option 3's failure shouldn't apply (static). No reports on the
  web either way.
- **Not offered in the Shortcuts editor** on macOS 27.2.1: searching its
  actions for "Voice Control" finds only "Set Voice Control", option 3's. The
  intent lives in Accessibility's widget extension, which backs Control
  Center's controls, so it is probably meant for option 16's control rather
  than for Shortcuts. Building a Shortcut around it by hand would mean guessing
  an undocumented format; not tried.

### 14. Suspend: switch off every built-in command

First called quiet mode. Designed further, with test results and names, in
[suspend.md](suspend.md).

Voice Control's modes can't be added to, but one can be built from option 9.
Built-in commands are switched on and off in the same preference domain as
custom commands (`"System.Find" = {Enabled = 0}`), and Voice Control reloads
them on `DictationIMNotificationClientCommandSettingsChanged`. So:

1. **Going quiet:** Vox switches off every built-in command and sends the
   message. Voice Control stays awake in Command Mode, but knows only Vox's
   custom commands, so it acts on nothing except `<trigger>` phrases.
2. **Coming back:** `<trigger> wake` is a custom command, so it still works;
   Vox switches the built-in commands back on exactly as they were.

- **Would give:** sleep without Voice Control's "Wake up", which is unreliable
  (see Results): the way back is a Vox phrase like any other. No Accessibility
  permission and no menu flash, unlike option 1. As a dictation guard
  (ADR-0006), Voice Control could stay on during dictation without acting on
  dictated words, except Vox's phrases.
- **Catch:** undocumented, and option 9 itself is untested. It writes the
  person's Voice Control settings, so Vox must back them up first, restore
  their own on and off choices exactly, and never leave them stranded: if Vox
  stopped part way, built-in commands would stay off, so `vox recover` must
  restore them. How fast and how reliably Voice Control reloads is unknown, and
  so is whether its mode phrases, such as "Dictation mode", are built-in
  commands that would be switched off too.
- **Evidence:** static, from option 9's findings.
- **Test first,** reversibly: back up the preference file; switch off one
  built-in command and send the message; check that it no longer works and
  that a Vox phrase still does; restore the backup and send the message
  again. Then time the reload, and try it with every built-in command off.

### 15. The Accessibility Shortcuts menu bar item

Since macOS 26 the Accessibility Shortcuts menu can be added to the menu bar or
Control Center (`com.apple.menuextra.accessibility-shortcuts`): click it, then
choose a feature. Vox would press it, then "Voice Control", as option 1 presses
Voice Control's own menu bar item.

- **Would give:** on and off through `ControlCenter`, with no key combination
  and, likely, a dropdown menu rather than the full-screen menu of option 4b.
- **Catch:** the person must add the item, in System Settings › Control Center.
  Writing `com.apple.controlcenter` to add it is unverified; its format changed
  in macOS 26. Needs the Accessibility permission.
- **Evidence:** Apple's Mac User Guide and third-party guides for macOS 26.
  Pressing it from a program is untested, with no reports either way.

### 16. Control Center's Voice Control control

Control Center has its own Voice Control control
(`com.apple.universalaccess.axFeatureVoicecontrol.toggle`), which could be
pressed through the Accessibility API.

- **Would give:** on and off, through `ControlCenter`.
- **Catch:** reported broken on and off across macOS 26: it toggled Voice Control
  but showed the wrong menu bar icon, and it removed Voice Control's own menu
  bar item (FB20794207), which option 1 needs for sleep and wake. Broken in
  26.0, fixed in 26.2, broken again in 26.4 ([Apple Developer Forums thread
  818500](https://developer.apple.com/forums/thread/818500), 2026). Unreported
  on 27.
- **Evidence:** third-party reports; untested here.

### 17. Ask Siri

Apple documents "Turn on Voice Control" and "Turn off Voice Control" as Siri
requests. On macOS 27 a request can be typed in Spotlight.

- **Would give:** on and off, by Apple's documented route.
- **Catch:** driving it from a program means sending keystrokes and leaves
  visible Siri interface on screen. Needs Siri on, Apple Intelligence for typed
  requests, and a network connection; unavailable in some regions. Unlike
  option 13, this is the request itself, not Siri's messages.
- **Evidence:** Apple's Mac User Guide; one 2026 report of it working by hand
  with the Siri bubble staying on screen. Driving it from a program is
  unreported.

## What this changes about the first six

- **Option 1:** on macOS 27 it targets the menu bar menu, not a window, and it
  is the only way found to sleep and wake Voice Control from outside.
- **Options 3 and 4:** both reach the same private service as option 6, through
  System Settings. Configuration profiles have no Voice Control setting.
- **Option 6:** confirmed. The service is hosted by `DictationIM`, which checks
  the caller's entitlements.

## Dead ends

Checked, so they need not be checked again:

- **AppleScript or URLs:** `DictationIM` has no scripting dictionary and no URL
  scheme.
- **Darwin notifications:** `DictationIM` uses the distributed notification
  center only, not `notify`.
- **Hotkeys:** it registers no global hotkey, so there is no key for sleep or
  wake to configure.
- **A custom command that runs a built-in one:** no `CustomType` does this.
- **The built-in commands catalogue:** recognition weights only; nothing in it
  can be invoked.
- **Configuration profiles:** the accessibility payload has no Voice Control key.
- **Vocal Shortcuts:** voice-triggered only, with no Voice Control actions.
- **Other projects:** none found that drives sleep, wake or Command Mode from
  outside.
- **Importing a `.voicecontrolcommands` file:** probably opens Settings rather than
  importing silently. Untested; option 9 avoids it.
- **Sleep and wake without the Accessibility permission:** the sleep setting
  (option 11), Siri's messages (option 13) and the private service (option 6)
  all fail or are closed. The menu's items can't be pressed while it is closed.
- **Doing what the menu does, without the menu:** "Stop Listening" and "Start
  Listening" call `SRSSControlCenterSupport` (`goToSleep()`, `wakeUp()`) in the
  private `SpeechRecognitionSharedSupport` framework, which sends them to the
  private service of option 6. No message or setting sits behind them.
  `ControlCenter` holds the service's Apple-only entitlement; `MenuBarAgent`
  and `DictationIM` don't. Pressing the menu borrows `ControlCenter`'s
  entitlement, which is why option 1 works and nothing else does. Static;
  calling `goToSleep()` directly from an unentitled program is untested and
  expected to be refused.
- **App Intents or Shortcuts for sleep and wake:** the accessibility settings
  extension exposes only Voice Control on/off.
- **The private setter `_AXSCommandAndControlSetEnabled`** in
  `libAccessibility.dylib`: it writes the preference and posts the Darwin
  notification `com.apple.accessibility.commandandcontrol.status`, but no
  system program involved in Voice Control imports either, so it should do no
  more than `defaults write`. Static; not called.
- **Starting or stopping `DictationIM`** through its LaunchAgent: it hosts
  dictation too, and doesn't switch Voice Control (a 2023 MacRumors report).
- **Configuration profiles, again:** the `com.apple.universalaccess` payload has
  no Voice Control key, and declarative accessibility covers vision features
  only.
- **The other Shortcuts actions in option 3's extension:** all 29 share its
  missing entitlements; none toggles Voice Control except the broken one.

## Results

Hands-on results on macOS, recorded as each test is run.

| Option | Date | macOS | Result |
|---|---|---|---|
| 7 | 2026-12-11 | 27 | **Pass.** From Dictation Mode, sending `SetRecognizerMode.NoDictation` switched Voice Control to Command Mode; `RecognizerModeChanged` followed 7 ms later. Sent while asleep, it still posted `RecognizerModeChanged`, but the result couldn't be seen. |
| 8 | 2026-12-11 | 27 | **Pass for sleep and wake; partial for mode.** `DictationIMNotificationListeningStateChanged` came on start, sleep and wake, with `DictationIMNotificationListeningStateValueKey` 1 for awake and 0 for asleep, whether woken by voice or by hand. `RecognizerModeChanged` came on every mode change, but with no details, so it says that the mode changed, not which mode. Turning Voice Control on also posted `RecognizerDidPreHeat` and `StartedListening`. |
| 1 | 2026-12-11 | 27 | **Pass, through the menu bar rather than a window.** On macOS 27 Voice Control's controls are in its menu bar menu: the item `com.apple.menuextra.voice-control`, hosted by `MenuBarAgent`, whose label reads "Voice Control, Awake" or "Voice Control, Sleeping". Pressing it opens a menu, drawn by `ControlCenter`, with "Stop Listening", "Start Listening", and the four modes as toggles whose values show the current mode. Pressing "Stop Listening" and "Start Listening" through the Accessibility API slept and woke Voice Control, each confirmed by option 8's message within a second. Needs the Accessibility permission. The menu visibly flashed open each time. |
| 11 | 2026-12-11 | 27 | **Fail.** Writing `CACPersistentSleepState` 1 did nothing; after a "settings changed" message, Voice Control reloaded and wrote back 0. It reports the state rather than controlling it. |
| 6 | 2026-12-11 | 27 | **Closed.** The service is `com.apple.speech.CommandAndControl.utility`, hosted by `DictationIM`, which requires the Apple-only entitlement `com.apple.private.CommandAndControl.utility`. Not attempted further. |
| 13 | 2026-12-11 | 27 | **No effect.** `SiriDidAppear`, `startedListening`, `stoppedListening` and `SiriDidDisappear`, sent alone and together, awake and asleep, produced no change and no state message. |
| Custom command opening a link | 2026-12-11 | 27 | **Pass.** Voice Control's custom commands can't run an AppleScript; their actions are a keystroke, a Shortcut, a URL, opening a file or app, pasting, or a menu item. A custom command opening a `voxtest://` link, handled by a background-only AppleScript app (`LSBackgroundOnly`), delivered every link it was triggered for, and the focused editor stayed in front throughout, checked every 50 ms. On the first attempts Voice Control showed "Try: 'vox test'" instead of running it; in the last round it ran 3 times in 4. Too few tries to judge how well "vox" is recognised; to be tested properly later. The link handler isn't registered by macOS while the app lives in a temporary folder. |
| Link handler in `~/.local/share` | 2026-12-11 | 27 | **Pass.** The same background app, registered from `~/.local/share/<dir>/`, received a link opened with `open -g`. |
| Recognition of the trigger word | 2026-12-11 | 27 | **First try, one person, one session; not conclusive.** With custom commands "vox dictate" and "vox command", Voice Control mostly showed "Suggested Commands" instead of running them, roughly 1 in 5 to 10 registering, with "vox" in the Vocabulary list (since removed). With the phrases changed to "luma dictate" and "luma command", and no vocabulary entry, they registered much more often, though not every time. Needs proper testing before a default is settled. |
| Stop phrase typed with dictation | 2026-12-11 | 27 | With the awake guard, the phrase that ends dictation is recorded and typed: dictating a sentence then saying "luma command" typed the sentence followed by "Luma Command." Phase 2's problem (R5). |
| "Wake up" by voice | 2026-12-12 | 27 | **Unreliable.** Waking Voice Control with "Wake up" took six tries during phase 3's proof. While asleep it hears only that phrase, so custom commands can't wake it; a more reliable way back needs another listener. |
| 3. Shortcuts off | 2026-12-12 | 27 | **Fails for off.** A Shortcut with the "Set Voice Control" action (`UAToggleVoiceControlIntent`, `state: 0`), whether built from a file and signed or made in the Shortcuts editor, ran with `shortcuts run` and in the app, reported success, and left Voice Control on (`CommandAndControlEnabled` stayed 1 for 10 s). The editor stores exactly those parameters, so the contents are right; turning Voice Control off this way no longer works on this macOS. Shortcuts shows the run as completed, and the system log shows the action's service starting, checking with the privacy service, and finishing in about 100 ms with no error. Turning it on fails the same way. The likely cause is a missing microphone entitlement in Apple's extension; see [voice-control-shortcut-failure.md](voice-control-shortcut-failure.md). |
| Phrases over ~20 round trips | 2026-12-11 | 27 | **One person, one session.** "luma command" ran on roughly 7 attempts in 10; misses were misheard as similar-sounding words or shown as suggestions, even when said clearly, and careful enunciation helped. Every phrase Voice Control ran, Vox switched and confirmed. When a dictated sentence mentioned the phrase, it ran by accident. |
| 4b, by hand | 2026-12-12 | 27 | **Pass for on.** With every feature ticked, pressing ⌥⌘F5 by hand showed the menu, and choosing Voice Control turned it on (`CommandAndControlEnabled` 1). Option 7 then set Command Mode. The same `UAShortcutManager` code as option 3, which fails, so the failure is specific to the Shortcuts extension. Off by this route, and the key combination and menu driven by a program, are untested. |
| 4c, reading while hidden | 2026-12-12 | 27 | **Pass for reading.** `open -j -g "x-apple.systempreferences:com.apple.Accessibility-Settings.extension?VoiceControl"` opened System Settings hidden (not frontmost, not visible) with its window already on the Voice Control page. Through the Accessibility API, the page's switch was found by name: role `AXCheckBox`, subrole `AXSwitch`, name "Voice Control", value 0, matching `CommandAndControlEnabled` 0. Nothing was pressed. |
| 4c, pressing while hidden | 2026-12-12 | 27 | **Pass, on and off.** With System Settings opened hidden as above, pressing the "Voice Control" switch with the Accessibility action `AXPress` turned Voice Control on, off, then on again; each time `CommandAndControlEnabled` changed within 250 ms. System Settings stayed hidden (not frontmost, not visible) throughout, and no dialog or sheet appeared. Option 7 then set Command Mode. Run from a terminal holding the Accessibility permission; from Vox.app, untested. |
| 4c, with System Settings already open | 2026-12-12 | 27 | **Pass, on and off; the page changes.** With System Settings open on another page, visible but behind another app, the same link moved its one window to the Voice Control page, and the window was raised above the others, as seen on screen. System Settings didn't become the active app: the app in front kept keyboard focus, checked before and after each step. Pressing the switch turned Voice Control off, then on, each within 250 ms, with no dialog. System Settings was left open. |
| 4c, hiding or minimizing it first | 2026-12-12 | 27 | **Neither helps.** With System Settings already open, hiding the app first, then opening the link, made it visible again; minimizing its window first, then opening the link, restored the window. Either way the switch then worked, off and on, each within 250 ms, and the app in front kept keyboard focus. Only a System Settings that wasn't running stayed hidden. |
| 4c, navigating while hidden | 2026-12-12 | 27 | **Pass, on and off, never shown.** With System Settings already open and visible, hiding the app, then pressing sidebar buttons through the Accessibility API, kept it hidden while it moved between pages: `com.apple.settings.general`, then `com.apple.settings.accessibility`, then `AX_FEATURE_VOICECONTROL` on the Accessibility page, which opened the Voice Control page. The sidebar rows have no readable text; their buttons carry these identifiers, which don't depend on language. Pressing the switch turned Voice Control off, then on, each within 250 ms. The app in front kept keyboard focus throughout; unhiding afterwards brought the window back on the same page without taking focus, but on top of the other windows, where before it had been below them. |
| 4b, from a program | 2026-12-12 | 27 | **Pass, on and off.** ⌥⌘F5 sent through System Events (key code 96 with Command and Option) opened the menu, which belongs to `UniversalAccessControl`, not `ControlCenter`. Its Voice Control item is a checkbox with the fixed identifier `FEATURE_CHECKBOX_com.apple.accessibilityShortcutFeature.feature.voiceControl`, and its value is Voice Control's state. Pressing it with `AXPress`, then sending Escape, turned Voice Control off, then on, read in `CommandAndControlEnabled` within 3 to 5 seconds, most of it spent searching the menu's elements. The screen blurred and "Accessibility Shortcuts" was spoken each time, as by hand. While the menu was open, the computer couldn't be used for anything else, so it is a last resort only. |
