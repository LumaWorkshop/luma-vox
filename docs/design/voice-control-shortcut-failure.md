# Why the Voice Control Shortcut stopped working

On macOS 27, the Shortcuts action that turns Voice Control on and off reports
success and changes nothing. This records what was found, so it need not be
found again. It is the evidence behind the "Shortcuts off" result in
[voice-control-options.md](voice-control-options.md#results), whose option 3
the prior art relied on ([hands-free-learnings.md](hands-free-learnings.md)).

Checked: 2026-12-12, on macOS 27.0.1, and again on 27.2.1, where it still
fails the same way, with the same refusal in the privacy log.

## What happens

- **The action:** "Set Voice Control", identifier
  `com.apple.UniversalAccess.UASettingsShortcuts.UAToggleVoiceControlIntent`,
  with `state: 0` for off and no parameters for on.
- **Off:** run with `shortcuts run` or from the Shortcuts app, it reported
  success every time (a tick in the app, exit status 0), and
  `CommandAndControlEnabled` stayed 1.
- **On:** the same, run while Voice Control was off: success reported, and
  Voice Control stayed off.
- **The contents are right.** A Shortcut built in the Shortcuts editor is stored
  with exactly the same action and parameters as one Vox generates, signs and
  imports, and fails the same way.
- **The prior art's Shortcuts did work,** on an earlier macOS, with the same
  action and parameters.

## What the system log shows

On each run, the action is carried out by Apple's extension
`UASettingsShortcuts.appex`, in
`/System/Library/PrivateFrameworks/UniversalAccess.framework/PlugIns/`, which:

1. starts;
2. asks the privacy service, `tccd`, for the microphone (`kTCCServiceMicrophone`,
   as a preflight, so without prompting);
3. is answered `authValue=1` (unknown), with `tccd` logging *"Platform binary
   prompting is 'Deny' because: is Platform Binary"*: macOS doesn't show a
   consent prompt on behalf of its own programs;
4. finishes in about 100 ms, logging no error.

To read these again: `/usr/bin/log show` with `--predicate 'process ==
"UASettingsShortcuts"'` or `'process == "tccd"'`. In zsh, plain `log` is a shell
builtin, so give the full path.

## The extension's entitlements

Read with `codesign -d --entitlements` and `plutil`, without running anything:

- It is sandboxed (`com.apple.security.app-sandbox`).
- `com.apple.private.tcc.allow` lists only `kTCCServiceCamera`, for Head
  Pointer, which the same extension provides.
- It has no `com.apple.security.device.audio-input`, no microphone in its TCC
  allow list, and no `NSMicrophoneUsageDescription`.
- It may write the preferences `com.apple.Accessibility`,
  `com.apple.universalaccess` and
  `com.apple.speech.recognition.AppleSpeechRecognition.prefs`.
- Its `LSMinimumSystemVersion` is 27.0.
- It also lacks `com.apple.private.CommandAndControl.utility`, the Apple-only
  entitlement for Voice Control's private service (option 6 in
  [voice-control-options.md](voice-control-options.md)), so this gap may be the
  decisive one rather than the microphone.

Which system programs hold the two, read the same way:

| Program | Voice Control's service | Microphone allowance |
|---|---|---|
| `ControlCenter.app` | yes | yes |
| `AccessibilitySettingsWidgetExtension.appex` (the "Update Voice Control" action) | yes | yes |
| `AccessibilitySettingsSearchExtension.appex` | yes | yes |
| `AccessibilitySettingsExtension.appex` (the System Settings page) | no | yes |
| `UASettingsShortcuts.appex` (the "Set Voice Control" action) | **no** | **no** |
| `UniversalAccessControl.app` (receives ⌥⌘F5) | no | no |
| `universalaccessd` | no | no |

Every route seen working runs in a program with at least the microphone
allowance; the broken one runs in the only one with neither.

## Why it fails

**Inference, not stated by any source:** the extension checks for the microphone
before changing Voice Control, and may also need Voice Control's private
service, which it isn't entitled to. It has no microphone entitlement and no record in
the privacy database, and macOS won't prompt for a platform binary, so the check
fails. The extension then skips the change but still reports success.

It looks like an oversight in Apple's extension rather than a deliberate policy:
the camera is explicitly allowed while the microphone is not, and a policy
against turning accessibility features off by automation would more likely
remove "off" or refuse it with an error. Also, on is affected as well as off.

## No fix from outside

- **Granting Shortcuts.app the microphone** doesn't help: the privacy service
  checks the extension, not Shortcuts.app.
- **The extension can't be granted the microphone:** Privacy & Security lists
  only apps that ask for themselves, and macOS won't prompt for its own
  programs.
- **A configuration profile can't do it either:** privacy profiles may only deny
  the microphone, never allow it.
- **Only Apple can fix it,** by giving the extension the entitlement or changing
  its check. Worth reporting through Feedback Assistant; not yet reported.

## What the web says

Searched 2026-12-12: Apple Developer Forums, Apple Community, MacRumors, Mac
Power Users, MacScripter, AppleVis, Reddit, GitHub, and Apple's release notes
and security notes.

- **Nobody else has reported this failure** on macOS 26 or 27.
- **Apple has said nothing** about restricting automation from turning
  accessibility features on or off, in release notes, security notes or help
  pages. No update is reported to fix it.
- **Programmatic Voice Control toggling has broken before.** The Control Center
  Voice Control toggle broke in 26.0, was fixed in 26.2 and broke again in 26.4
  (FB20794207), per [Apple Developer Forums thread
  818500](https://developer.apple.com/forums/thread/818500). A different
  control, but the same area.
- **The action has wobbled before:** on macOS 15.3 it was reported missing from
  the Mac's action list while existing Shortcuts kept working ([Apple Community
  thread 255999000](https://discussions.apple.com/thread/255999000), 2025).
- **On TCC and platform binaries:** macOS excludes platform binaries from
  consent prompts ([TCC and the platform sandbox
  policy](https://bdash.net.nz/posts/tcc-and-the-platform-sandbox-policy/),
  2024), and microphone access under a sandbox needs the audio-input
  entitlement, otherwise it is silently denied ([Apple Developer Forums thread
  835256](https://developer.apple.com/forums/thread/835256), 2026).

## Ways still open

Other routes for turning Voice Control on and off are kept with the rest of the
options, in [voice-control-options.md](voice-control-options.md), starting with
option 4.
