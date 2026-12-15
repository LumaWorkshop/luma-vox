package cli

import (
	"fmt"

	"github.com/lumaworkshop/luma-vox/internal/core"
	"github.com/lumaworkshop/luma-vox/internal/setup"
)

// group is a heading in the top-level help. Groups print in this order.
type group int

const (
	groupCore group = iota
	groupOnOff
	groupText
	groupGettingStarted
)

var groupTitles = map[group]string{
	groupCore:           "CORE COMMANDS",
	groupOnOff:          "ON AND OFF",
	groupText:           "TEXT",
	groupGettingStarted: "GETTING STARTED",
}

// spec describes one command: what help says about it and when it arrives.
// Commands are listed in the order help shows them, most frequent first.
type spec struct {
	name   string
	args   string // shown after the name, such as "<tool>"
	group  group
	short  string // the row in the top-level help: a verb, no full stop
	long   string // the first line of the command's own help
	spoken string // the words after the trigger word in the phrase that runs it, if any
	phase  int    // the roadmap phase that builds it
	tools  []string

	// choice names what tools holds, when it isn't tools, such as "role".
	choice string
	codes  []int // exit codes it can return, once built; unbuilt commands return 2

	// isSwitch marks a command that switches a voice system and waits to
	// see the result, so it takes --switch-timeout.
	isSwitch bool

	// verbose marks a command that prints one line when it succeeds, and
	// every step with --verbose.
	verbose bool

	flags [][2]string // help rows for the command's own flags
	notes []string

	// aliases are other names that run the same command, each also spoken
	// after the trigger word.
	aliases []string
}

// switchNote tells people how to tune how long a switch waits.
var switchNote = fmt.Sprintf("Waits up to %d ms to see the switch; change it with --%s or %s, in ms.",
	core.DefaultSwitchTimeoutMs, switchTimeoutFlag, switchTimeoutVar)

// routineFlagHelp is --routine's help row (ADR-0043).
var routineFlagHelp = [2]string{"--routine <name>", "Use only this routine: system-settings-window or shortcuts"}

var specs = []spec{
	{
		name:     "dictate",
		group:    groupCore,
		short:    "Turn dictation on",
		long:     "Turn dictation on, with the chosen dictation tool.",
		spoken:   "dictate",
		phase:    1,
		codes:    []int{exitDone, exitFailed, exitCouldNotRun, exitNotSetUp, exitUnverifiable, exitBusy},
		isSwitch: true,
		verbose:  true,
	},
	{
		name:     "command",
		group:    groupCore,
		short:    "Turn dictation off and return to commands",
		long:     "Turn dictation off and return to commands, with the chosen command recognizer.",
		spoken:   "command",
		aliases:  []string{"over"},
		phase:    1,
		codes:    []int{exitDone, exitFailed, exitCouldNotRun, exitNotSetUp, exitUnverifiable, exitBusy},
		isSwitch: true,
		verbose:  true,
	},
	{
		name:  "status",
		group: groupCore,
		short: "Show what is on, asleep or off",
		long:  "Show what is on, asleep or off: Vox, the command recognizer, dictation and the background service.",
		phase: 3,
		codes: []int{exitDone, exitCouldNotRun},
		flags: [][2]string{{"--json", "Print it as JSON, for programs"}},
		notes: []string{"Shows only what it can read now; anything else is unknown, with the reason."},
	},
	{
		name:     "suspend",
		group:    groupCore,
		short:    "Switch off the command recognizer's own commands; Vox's phrases still work",
		long:     "Switch off every one of the command recognizer's own commands, so it acts only on Vox's phrases, after stopping dictation and pasting its text (ADR-0044).",
		spoken:   "suspend",
		phase:    9,
		codes:    []int{exitDone, exitFailed, exitCouldNotRun, exitNotSetUp, exitUnverifiable, exitBusy},
		isSwitch: true,
		verbose:  true,
		notes: []string{
			"While suspended, only the resume, command, over and shutdown phrases work; command and shutdown resume first.",
		},
	},
	{
		name:     "resume",
		group:    groupCore,
		short:    "Put the command recognizer's own commands back",
		long:     "Put the command recognizer's own commands back exactly as they were before vox suspend, and return to Command Mode (ADR-0044).",
		spoken:   "resume",
		phase:    9,
		codes:    []int{exitDone, exitFailed, exitCouldNotRun, exitNotSetUp, exitUnverifiable, exitBusy},
		isSwitch: true,
		verbose:  true,
	},
	{
		name:   "sleep",
		group:  groupCore,
		short:  "Ignore speech until woken",
		long:   "Ignore speech until woken. Dictation stops first, keeping what was dictated.",
		spoken: "sleep",
		phase:  10,
	},
	{
		name:   "wake",
		group:  groupCore,
		short:  "Return to commands from sleep",
		long:   "Return to commands from sleep, never to dictation.",
		spoken: "wake",
		phase:  10,
	},
	{
		name:     "mode",
		args:     "<tool> [<mode>]",
		group:    groupCore,
		short:    "Put a voice system in one of its modes",
		long:     "Put a voice system in one of its own modes, such as Voice Control's Spelling Mode.",
		phase:    3,
		tools:    []string{voiceControlTool},
		codes:    []int{exitDone, exitFailed, exitCouldNotRun, exitNotSetUp, exitUnverifiable, exitBusy},
		isSwitch: true,
		notes: []string{
			"Leave out the mode to list them.",
			"Dictation stops, and its text is pasted, before a mode that types, so only one types at a time.",
			"vox mode voice-control command is the same as vox command.",
		},
	},
	{
		name:   "use",
		args:   "<role>",
		group:  groupCore,
		short:  "Put a role in use",
		long:   "Put a role in use, so your voice goes to the tool that fills it (ADR-0035).",
		phase:  8,
		tools:  []string{"command", "dictate"},
		choice: "role",
		notes:  []string{"vox command and vox dictate are short forms of vox use command and vox use dictate."},
	},
	{
		name:  "role",
		args:  "[<role> [<tool>]]",
		group: groupCore,
		short: "Choose which tool fills a role",
		long:  "Choose which tool fills the command or dictate role, or show who fills each (ADR-0035).",
		phase: 8,
	},
	{
		name:  "tool",
		args:  "[<tool>]",
		group: groupCore,
		short: "Show the tools Vox knows and what each can do",
		long:  "Show the tools Vox knows, or one tool: installed, running, the roles it can fill, and its modes (ADR-0035).",
		phase: 8,
	},
	{
		name:     "on",
		group:    groupOnOff,
		short:    "Start Vox, ready for commands",
		long:     "Start Vox: the dictation tool's app running, and the command recognizer on and in Command Mode.",
		phase:    5,
		codes:    []int{exitDone, exitFailed, exitCouldNotRun, exitNotSetUp, exitUnverifiable, exitBusy},
		isSwitch: true,
		verbose:  true,
		flags:    [][2]string{routineFlagHelp},
		notes: []string{
			"Turns Voice Control on with System Settings, out of sight; docs/settings.md says how to change that.",
		},
	},
	{
		name:     "off",
		group:    groupOnOff,
		short:    "Stop everything; nothing listens until vox on",
		long:     "Stop everything: dictation stopped, its text pasted, the dictation tool's app quit, and the command recognizer off. Nothing listens for speech until vox on.",
		spoken:   "shutdown",
		phase:    5,
		codes:    []int{exitDone, exitFailed, exitCouldNotRun, exitNotSetUp, exitUnverifiable, exitBusy},
		isSwitch: true,
		verbose:  true,
		flags:    [][2]string{routineFlagHelp},
		notes: []string{
			"Turns Voice Control off with System Settings, out of sight; docs/settings.md says how to change that.",
		},
	},
	{
		name:  "trim",
		group: groupText,
		short: "Remove Vox's phrases from the end of dictated text",
		long:  "Remove Vox's phrases from the end of dictated text, read on standard input.",
		phase: 2,
		codes: []int{exitDone, exitCouldNotRun},
		flags: [][2]string{
			{"--trigger <word>", "The word every phrase starts with"},
			{"--trigger-alias <word>", "Another word heard for it; repeat for more"},
			{"--ended-by-phrase", "A spoken phrase ended the dictation, so the last one is removed however its first word was heard"},
		},
		notes: []string{
			"Reads text on standard input and writes it, trimmed, to standard output.",
			"Removes only phrases at the very end, such as a final \"" + setup.DefaultTrigger + " over\",",
			"keeping the punctuation that ended the sentence; never changes the rest.",
		},
	},
	{
		name:  "setup",
		group: groupGettingStarted,
		short: "Install what Vox needs, such as its voice commands",
		long:  "Install what Vox needs, such as its voice commands, listing every change it makes.",
		phase: 4,
		codes: []int{exitDone, exitCouldNotRun},
		flags: [][2]string{
			{"-n, --dry-run", "Show what would change, and change nothing"},
			{"--trigger <word>", "The word every phrase starts with"},
			{"--trigger-alias <word>", "Another word heard for it; repeat for more"},
		},
		notes: []string{
			"Installs the Vox app in ~/Applications, rebuilding it only when it changed.",
			"Prints the custom commands to add by hand; adding them for you comes later.",
			"The trigger word is " + setup.DefaultTrigger + " unless set with --trigger or VOX_TRIGGER;",
			"aliases, which get their own phrases, are set with --trigger-alias or VOX_TRIGGER_ALIASES.",
		},
	},
	{
		name:  "uninstall",
		group: groupGettingStarted,
		short: "Remove what vox setup installed",
		long:  "Remove what vox setup installed: only Vox's own commands, mode, helper and app, backing up Voice Control's commands first (ADR-0037).",
		phase: 4,
		codes: []int{exitDone, exitCouldNotRun},
		flags: [][2]string{
			{"--all", "Also remove the settings file and activity log"},
			{"-n, --dry-run", "Show what would change, and change nothing"},
			{"--no-color", "Don't colour the report"},
		},
		notes: []string{
			"Backups are always kept, so vox restore can put Voice Control's commands back.",
			"It can't remove vox itself while it runs, so it says how.",
		},
	},
	{
		name:  "restore",
		args:  "[<backup>]",
		group: groupGettingStarted,
		short: "List Vox's backups, or put one back",
		long:  "List Vox's backups, or put one back after checking it and backing up the current state (ADR-0040).",
		phase: 4,
		codes: []int{exitDone, exitCouldNotRun, exitBusy},
		flags: [][2]string{
			{"--latest", "Put the newest backup back"},
			{"-n, --dry-run", "Show what would change, and change nothing"},
			{"--no-color", "Don't colour the report"},
		},
		notes: []string{"A restore puts everything in the backup back as it was, including anything changed since."},
	},
	{
		name:  "doctor",
		group: groupGettingStarted,
		short: "Show what is missing or broken, and how to fix it",
		long:  "Show what is missing or broken, and the command that fixes each.",
		phase: 3,
		codes: []int{exitDone, exitCouldNotRun, exitNotSetUp},
		flags: [][2]string{{"--json", "Print it as JSON, for programs"}, {"--no-color", "Don't colour the results"}},
		notes: []string{
			"Checks Vox's own pieces, opens vox://doctor to see what the Vox app may do, and checks Voice Control, Superwhisper and each phrase.",
			"Each result is ok, warning (Vox still works), problem (it can't work properly) or skipped, with why.",
			"Exits 3 when there's a problem; warnings alone exit 0.",
		},
	},
}
