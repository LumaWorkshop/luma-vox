# Glossary

The words maintainers use for Luma Vox's concepts. Everyday words people say are
mapped onto these later. Use a term in a design, plan or conversation only once
it's in here.

**Agents must not edit this glossary** unless they have first (1) shown the proposed changes and (2) received explicit approval for them. **Approval names what it approves:** "yes, approve the status line" is approval; "yes", "sure" or "ok" alone is not. When the reply doesn't name it, the agent says what it understands is being approved and waits for that to be confirmed. A status changes only when the maintainer names the term and its new status. **A term an agent changes goes back to Draft,** whatever its status was, so it gets reviewed again, unless the maintainer's approval says to keep its status.

Status: **Draft** = proposed, awaiting the maintainer's review. **Provisional** =
in use, but not yet settled: it may still change, and changing it is cheap.
**Stable** = settled: other things depend on it, so changing it is costly and
needs the maintainer's approval. Only the maintainer moves a term to
Provisional or Stable. Names marked *(name open)* may change.

## Components

| Term | Status | Meaning |
|---|---|---|
| **Coordinator** | Provisional | What Vox does: it decides which voice system is active, switches between them, and checks the observed state after every switch. "Vox" is the product and the `vox` command; the coordinator is its role. It never listens to speech itself; its background service listens only for voice systems' state messages. |
| **Voice system** | Provisional | Any speech tool the coordinator controls: a command recognizer or a dictation tool. |
| **Tool** | Provisional | What the command line calls a voice system, by a short name: `voice-control`, `superwhisper`, `talon`. `vox tool` lists them and shows what each can do (ADR-0035). |
| **Command recognizer** | Provisional | A voice system that turns speech into actions on the computer — moving focus, clicking, opening apps: Apple Voice Control, Talon. At most one is active at a time. It acts on what it hears, which is why two at once is a problem. |
| **Native voice control** | Provisional | The command recognizer the operating system ships: Apple Voice Control on macOS, Windows Voice Access on Windows. Linux may have none. `vox role command voice-control` chooses it. Say "native voice control", not bare "native". |
| **Dictation tool** | Provisional | A voice system that turns speech into typed text and does nothing else: Superwhisper, whisper.cpp. Not a command recognizer, even when it has its own hotkeys. Not Voice Control's own dictation, which is part of a command recognizer. |
| **Connector** | Provisional | The coordinator's link to one voice system on one platform, in two halves: the part inside Vox that reads the system's state, makes it active or inactive, and reports its capabilities; and, where needed, its extension. Never the voice system itself. |
| **Connector routine** | Draft | One way a connector does one thing, such as turning Voice Control on: through an Apple Shortcut, or through System Settings' switch. A connector can have several routines for the same thing, tried in order; it uses the first that works, as checked by the observed state. Say "connector routine", or "routine" where the connector is clear; never "workflow", which Apple's Shortcut files use for a Shortcut. |
| **Extension** | Draft | The half of a connector installed inside a voice system: the Talon extension; for Voice Control, the custom commands and any Apple Shortcuts Vox installs; Vox's Superwhisper mode. Vox installs and checks it; it avoids containing Vox's logic. Kept in `extensions/<voice system>/`. |
| **Vox.app** | Provisional | The background macOS app `vox setup` installs, which receives the `vox://` links Vox's phrases open and runs `vox` for each (ADR-0020). The one app a person grants permissions to. |
| **`vox-helper`** | Provisional | The small program `vox` runs for what it needs from the operating system and can't do itself: the clipboard, pressing keys, and later Voice Control's messages and menu. One per platform, under the same name. Not an app: on macOS, when a phrase starts it through Vox.app, it uses Vox.app's permissions (ADR-0028). Written in code style. |

## Vox's model

| Term | Status | Meaning |
|---|---|---|
| **Vox state** | Draft | What Vox is in: which tool fills each role, which role is in use, and whether Vox is on, asleep, suspended, partly on, off or setup incomplete (ADR-0047). Formerly called Vox mode. |
| **Tool mode** | Provisional | A state of a tool's own app, set with `vox mode <tool> <mode>`, such as Voice Control's Spelling Mode or one of Superwhisper's modes. Not the same as **Vox state**, which is Vox's overall state. |
| **Role** | Provisional | A job a tool fills: **command** or **dictate**, the same words as the commands and phrases that use them. One tool can fill both, and each role has one tool at a time. Set with `vox role`, and kept through dictation, sleep and `vox off` (ADR-0035). The command role replaces the former command axis. |
| **In use** | Provisional | The role speech goes to now: command or dictate. `vox use <role>` puts a role in use, and does nothing if it already is; `vox dictate` and `vox command` are its short forms (ADR-0035). Putting dictate in use may make the command role's tool inactive, depending on the dictation guard, but never changes which tool fills the command role. In use replaces the former dictation axis. |
| **Layers** | Provisional | How Vox's commands divide: tool, tool mode, role, in use, and phrases, each answering one question with one command (ADR-0035). |
| **Vox on / asleep / suspended / partly on / off / setup incomplete** | Draft | Vox's overall state. **On:** everything running: the command recognizer active or dictation on. **Asleep:** not listening at all, except for the wake phrase. After `vox sleep`; dictation off, and waking always returns to commands. **Suspended:** listening but not acting, except on the **permitted** commands; every other command is **filtered**, whichever voice system or extension provides it. Filtered means heard, but not acted on; Vox logs a filtered Vox phrase, with the reason. Which commands are permitted is a decision, not a consequence of where a command comes from; today they are `<trigger> resume`, `<trigger> command`, `<trigger> over` and `<trigger> off`. After `vox suspend`; dictation off. `<trigger> resume` or `vox resume` ends it, putting everything back exactly as it was. For pausing on request and for guarding dictation. It applies to voice only: commands typed or run by a program still work. **Off:** after `vox off`; nothing listening, and, ideally, its tools quit; no voice path back. **Partly on:** some of its parts running and some not, such as the dictation tool quit while the command recognizer is on; `vox on` or `vox off` settles it. **Setup incomplete:** the Vox app is missing, so no phrase reaches Vox; `vox setup` fixes it (ADR-0047). Vox asleep is not the same as a voice system being asleep, which is only one way a connector makes it inactive. |
| **Dictation guard** *(name open)* | Draft | How the command recognizer is kept from acting on dictated words while dictation is on: **asleep**, **awake** (in Command Mode), **suspended**, or **switched off** *(name open)*. A setting, limited by the recognizer's capabilities. Talon uses asleep. |
| **Active / inactive** | Draft | Whether a voice system is acting on speech. Inactive promises only that it isn't; each connector chooses how (asleep, stopped or switched off) from what the voice system allows, and `vox status` says which. |
| **Capability** | Provisional | Something a voice system on this machine lets Vox do or read, such as wake it, read whether it's on, or start recording. Vox does only what the capabilities allow and says so; it never fakes the same features on every platform. |

## States and switching

| Term | Status | Meaning |
|---|---|---|
| **Observed state** | Provisional | What Vox reads from the machine right now. Always checked; never assumed from what Vox last asked for. |
| **Desired state** | Provisional | What a command asks for. A switch is done only once the observed state matches it. |
| **Unverifiable** | Provisional | A state Vox cannot read, such as whether Superwhisper is recording. Reported as unverifiable, never guessed. |
| **Switch** *(name open: transition)* | Draft | Changing which tool fills a role, or which role is in use. Between command recognizers, the old one goes inactive first, in a way that still hears its wake phrase. Then the new one becomes active and is checked. If it fails, the old one is woken again. For dictation, start the replacement, check it's working, then stop the old one. `vox use` asks for a role to be in use; a switch is what happens when that means a change. |
| **Voice path back** | Provisional | A way to reach Vox again by voice alone. Every switch must leave one. The only exception is `vox off`, spoken as `<trigger> off`, which says how to get back: `vox on`, typed or run by an agent. |
| **Stranded** | Provisional | Left with no voice path back. The failure Vox exists to prevent. |
| **Voice handoff** | Draft | A switch started by speaking to the command recognizer that is about to give up control, which then runs `vox`. Vox must detach before it stops the recognizer that launched it. |
| **Trigger word** | Provisional | The word every phrase starts with, which marks it as Vox's: "luma" by default, written `<trigger>` in documents, and a setting. Not a wake word: the command recognizer is already listening, and the trigger word only says the phrase is for Vox. Say "trigger word", not "activation word" or "wake word". |
| **Phrase** | Draft | Words spoken to the command recognizer that Vox's extension turns into a `vox` command, such as `<trigger> dictate`. Each phrase begins with the trigger word, "luma" by default and written `<trigger>` in documents, names a `vox` command, and is a setting. A phrase is `<trigger> <action or role>`, and runs one exact command. |
| **Utterance** | Draft | A stretch of speech the command recognizer hears as one, ended by a pause; about half a second to a second for Voice Control. A phrase runs only when it is an utterance of its own, so it needs a pause before it. |
| **Permission handoff** | Draft | Running one step of a command inside the Vox app, so the step has the Vox app's permissions rather than those of the terminal, script or agent that ran `vox`. The command opens a `vox://` link with a handoff ticket and waits for the step's result (ADR-0049). |
| **Handoff ticket** | Draft | A one-time random value that authorizes one permission handoff. Written by `vox` to a file only the person can read, valid for 10 seconds, and deleted when used, so other programs can't open the handoff link (ADR-0049). |
| **`over`** | Draft | Done dictating: `<trigger> over`, or `vox over`. Dictation stops, the text is pasted, and Vox returns to whatever non-dictate mode was in use before. Today that's always Command Mode, so it does the same as **`command`**; the two are kept separate so they can differ. |
| **`command`** | Draft | Done dictating, and into Command Mode: `<trigger> command`, or `vox command`. Dictation stops, the text is pasted, and Voice Control goes to Command Mode whatever was in use before. |
| **Background service** *(name open)* | Draft | The `vox` process macOS starts at login, which listens for voice systems' state messages, for example to notice Voice Control's "Wake up". Started by `vox on`, stopped by `vox off`. |
| **Recover** | Draft | Getting back to a working command recognizer after a failed or confused switch, by `vox recover`. |

## macOS pieces

| Term | Status | Meaning |
|---|---|---|
| **Command Mode** | Stable | Apple Voice Control's state where it acts on commands, as opposed to dictating what it hears. Freshly enabled, Voice Control may be dictating until someone says "Command mode". Only ever Voice Control's: Talon's community grammar also has a "command mode", so say "Talon's command mode" for that one. Apple's term. |
| **Custom command** | Stable | A phrase added to Voice Control that runs an action, such as a Shortcut. How Voice Control reaches Vox. Apple's term. |
| **Apple Shortcut** | Draft | An Apple Shortcuts automation, which a connector routine can run. Capitalised, to keep it apart from a keyboard shortcut (say "hotkey" for those) and from the Accessibility Shortcut. Apple's term. |
| **Accessibility Shortcut** | Draft | macOS's key combination ⌥⌘F5, or a triple press of Touch ID, which switches the accessibility features chosen in System Settings, Voice Control among them. Not an Apple Shortcut. Apple's term. |
| **Vox's Superwhisper mode** | Draft | The Superwhisper mode Vox installs and manages, with the key `vox`: built from the person's default mode, with Superwhisper's pasting off so Vox trims and pastes the text instead (ADR-0027). A tool mode. Not the `hands-free` script. |

## The project

| Term | Status | Meaning |
|---|---|---|
| **`hands-free`** | Stable | A macOS bash script that turns Voice Control and Superwhisper on and off; Vox grew out of it, and what it proved is in `hands-free-learnings.md`. Always written in code style, to keep it apart from the everyday word. Its published name. |
| **Talon extension** | Draft | The extension installed inside Talon (`~/.talon/user/vox/`): it reports Talon's state and runs `vox`. |
| **Platform** | Draft | An operating system Vox supports: macOS, Windows, Linux. |
| **Release** | Draft | Only ever a published version of software: a Talon release, a Vox release. Never used for our own concepts. |

Chain: **Vox** sets which **tool** fills each **role** (a **command recognizer**
for command, a **dictation tool** for dictate) and which role is **in use**, and
checks the **observed state** after every **switch**.

## Rules

- **The glossary is the source of truth for terms, not for design.** An entry
  says what a term means, never where else it's used or what another document
  says. When the design needs a term to mean something different, the glossary
  changes first, with approval, and then everything uses the new meaning.
- **Never say bare "mode".** Say whose: a tool mode, such as Voice Control's
  Command Mode, Vox's Superwhisper mode or Talon's command mode. Vox's overall
  state is **Vox state**, not a mode.
- **Never call Voice Control's dictation "dictation" without saying whose.**
  "Dictation" alone means a dictation tool.
- **Never say a switch worked until the observed state confirms it.** If a state
  is unverifiable, say so: "Voice Control enabled; whether it's in Command Mode
  can't be read".
- **Free-text descriptions never drive tooling logic.** They're for people and
  the agent, at most to help identify what someone means.
