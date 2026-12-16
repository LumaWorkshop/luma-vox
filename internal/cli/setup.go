package cli

import (
	"context"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/lumaworkshop/luma-vox/internal/backup"
	"github.com/lumaworkshop/luma-vox/internal/connectors/dictation/superwhisper"
	"github.com/lumaworkshop/luma-vox/internal/connectors/native/macos"
	"github.com/lumaworkshop/luma-vox/internal/core"
	"github.com/lumaworkshop/luma-vox/internal/platform"
	"github.com/lumaworkshop/luma-vox/internal/settings"
	"github.com/lumaworkshop/luma-vox/internal/setup"
	"github.com/lumaworkshop/luma-vox/internal/state"

	"github.com/spf13/cobra"
)

// The trigger word, as a flag on vox setup and a variable (ADR-0004,
// ADR-0022). Both are also read from the settings file (ADR-0030).
const (
	triggerFlag      = "trigger"
	triggerVar       = "VOX_TRIGGER"
	triggerAliasFlag = "trigger-alias"
	triggerAliasVar  = "VOX_TRIGGER_ALIASES"
)

// installer installs what Vox needs on one platform.
type installer interface {
	Install(ctx context.Context, req setup.Request) (setup.Report, error)
}

// realInstaller is the installer for the platform Vox runs on, or nil where
// none is built yet.
func realInstaller() (installer, error) {
	if platform.Current() != platform.MacOS {
		return nil, nil
	}
	exe, err := os.Executable()
	if err != nil {
		return nil, err
	}
	if exe, err = filepath.EvalSymlinks(exe); err != nil {
		return nil, err
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	dirs, err := state.DefaultDirs()
	if err != nil {
		return nil, err
	}
	return setup.MacOS{
		Run:        macRunner,
		AppsDir:    filepath.Join(home, "Applications"),
		VoxPath:    exe,
		HelperDir:  filepath.Join(dirs.Data, "bin"),
		StateDir:   dirs.State,
		Modes:      superwhisper.New(macRunner),
		Commands:   macos.New(macRunner),
		BackupInfo: macBackupInfo,
		Shortcuts:  macos.NewShortcuts(shortcutsRunner),
		Notify:     func(s string) { fmt.Fprintln(os.Stderr, s) },
	}, nil
}

func runSetup(ctx context.Context, stderr io.Writer, d deps, flag string, aliasFlags []string, dryRun, includeAliases, noColor bool) error {
	trigger, err := triggerFor(d, flag)
	if err != nil {
		return err
	}
	aliases, err := aliasesFor(d, aliasFlags)
	if err != nil {
		return err
	}
	inst, err := d.installer()
	if err != nil {
		return err
	}
	if inst == nil {
		message{
			heading: "vox setup isn't available on " + string(platform.Current()) + " yet",
			prose:   "Vox supports macOS first; other platforms come later.",
		}.render(stderr)
		return nil
	}
	rep, err := inst.Install(ctx, setup.Request{Trigger: trigger, Aliases: aliases, DryRun: dryRun, IncludeAliases: includeAliases})
	if err != nil {
		return err
	}
	if d.configDir != nil {
		dir, err := d.configDir()
		if err != nil {
			return err
		}
		path, verb, err := settings.WriteStarter(dir, dryRun)
		if err != nil {
			return fmt.Errorf("writing the settings file: %w", err)
		}
		// Listed with the files, before any backup or phrase.
		at := 0
		for at < len(rep.Changes) && rep.Changes[at].Kind == setup.KindFile {
			at++
		}
		rep.Changes = slices.Insert(rep.Changes, at, setup.Change{Verb: verb, Path: path})
	}
	writeSetupReport(stderr, rep, d.home, !noColor && d.colorErr != nil && d.colorErr())
	for _, c := range rep.Changes {
		if c.Verb == "conflict" && !c.Optional {
			return &refusal{message: message{heading: "A phrase Vox needs is in conflict"}, code: exitNotSetUp, silent: true}
		}
	}
	return nil
}

// triggerFor is the trigger word from the flag, the variable, or the default
// (ADR-0022), refused if it isn't one word of lowercase letters.
func triggerFor(d deps, flag string) (string, error) {
	source, v := "--"+triggerFlag, flag
	if v == "" {
		var err error
		if v, source, err = setting(d, triggerVar); err != nil {
			return "", err
		}
	}
	if v == "" {
		return setup.DefaultTrigger, nil
	}
	if err := setup.CheckTrigger(v); err != nil {
		return "", &refusal{
			message: message{
				heading: source + " isn't a trigger word",
				detail:  []string{fmt.Sprintf("got %q", v)},
				prose:   "Use one word of lowercase letters, such as vox.",
			},
			code: exitCouldNotRun,
		}
	}
	return v, nil
}

// aliasesFor is the trigger word's aliases from the flags, the variable
// (comma-separated), or none (ADR-0022), each refused if it isn't one word of
// lowercase letters.
func aliasesFor(d deps, flags []string) ([]string, error) {
	source, values := "--"+triggerAliasFlag, flags
	if len(values) == 0 {
		list, from, err := setting(d, triggerAliasVar)
		if err != nil {
			return nil, err
		}
		source = from
		for _, v := range strings.Split(list, ",") {
			if v = strings.TrimSpace(v); v != "" {
				values = append(values, v)
			}
		}
	}
	for _, v := range values {
		if err := setup.CheckTrigger(v); err != nil {
			return nil, &refusal{
				message: message{
					heading: source + " isn't a list of trigger words",
					detail:  []string{fmt.Sprintf("got %q", v)},
					prose:   "Use words of lowercase letters, such as looma.",
				},
				code: exitCouldNotRun,
			}
		}
	}
	return values, nil
}

// changeColors are the colours of the words in a report of changes
// (ADR-0036): green for new, blue for changed or information, dim for
// unchanged and skipped.
var changeColors = map[string]string{"added": "32", "updated": "34", "backed up": "34", "restored": "34", "unchanged": "2", "kept": "2", "skipped": "2"}

// changeWord is what a report of changes calls verb (ADR-0036): created is
// added, and a dry run says what would happen.
func changeWord(verb string, dryRun bool) string {
	if verb == "created" {
		verb = "added"
	}
	if would, ok := map[string]string{
		"added": "would add", "updated": "would update", "backed up": "would back up", "removed": "would remove",
		"restored": "would restore",
	}[verb]; ok && dryRun {
		return would
	}
	return verb
}

func writeSetupReport(w io.Writer, rep setup.Report, home string, color bool) {
	heading := "Vox is set up"
	if rep.DryRun {
		heading = "Vox would be set up"
	}
	if color {
		heading = "\x1b[1m" + heading + "\x1b[0m"
	}
	fmt.Fprintf(w, "%s\n\n", heading)

	phraseChanged := writeChanges(w, rep, home, color)

	if phraseChanged && !rep.DryRun {
		fmt.Fprint(w, "\nIf Voice Control's Commands window is open, close and reopen it to see the changes.\n")
	}
	if rep.ManualPhrases {
		if rep.PhraseError != "" {
			fmt.Fprintf(w, "\nVox couldn't add its phrases itself: %s\n", rep.PhraseError)
		}
		fmt.Fprint(w, "\nAdd these custom commands in System Settings > Accessibility > Voice\n")
		fmt.Fprint(w, "Control > Commands, each with When using Any App and Perform Open URL.\n\n")
		writePhraseTable(w, rep.Commands)
	}
	if rep.Prompted {
		fmt.Fprint(w, "\nmacOS may ask two things about Vox. Allow both, once:\n")
		fmt.Fprint(w, "  Documents   Vox reads Superwhisper's recordings there\n")
		fmt.Fprint(w, "  Control     Vox pastes the text you dictate (Open System Settings,\n")
		fmt.Fprint(w, "              then turn on Vox under Accessibility, called Device\n")
		fmt.Fprint(w, "              Control and Data Access on newer macOS)\n")
	}
}

// tilde shortens a path under home to start with ~.
func tilde(path, home string) string {
	if home != "" && strings.HasPrefix(path, home+string(filepath.Separator)) {
		return "~" + path[len(home):]
	}
	return path
}

// linkCommands are the vox:// links the Vox app may pass on, and the switch
// each runs. Any program can open a link, so nothing else is accepted
// (ADR-0020).
var linkCommands = map[string]switchFunc{
	"dictate": dictate,
	"command": commandResuming,
	"over":    command,
	"off":     off,
	"suspend": suspend,
	"resume":  resume,
	"check":   check,
	"doctor":  checkQuietly,
}

// check reads the dictation tool's state and asks whether Vox may press keys,
// switching nothing. vox setup opens it through Vox.app, so macOS asks,
// during setup, for what Vox.app needs: access to the dictation tool's
// recordings, and Accessibility for pasting.
func check(ctx context.Context, d deps, _ core.Await) (core.Report, error) {
	return checkWith(ctx, d, true)
}

// checkQuietly is check without asking for Accessibility: vox doctor opens it
// through Vox.app to see what Vox.app may do, without prompting.
func checkQuietly(ctx context.Context, d deps, _ core.Await) (core.Report, error) {
	return checkWith(ctx, d, false)
}

func checkWith(ctx context.Context, d deps, prompt bool) (core.Report, error) {
	st, err := d.dictation.Recording(ctx)
	if err != nil {
		return core.Report{}, err
	}
	rep := core.Report{Heading: "Vox can read " + d.dictation.Name(), Details: []string{"recording: " + string(st)}}
	if d.helper != nil {
		access := "unknown"
		if ok, err := d.helper.Accessibility(ctx, prompt); err == nil {
			access = map[bool]string{true: "allowed", false: "not allowed"}[ok]
		}
		rep.Details = append(rep.Details, "accessibility: "+access)
	}
	return rep, nil
}

// newLinkCommand is vox link <url>, which the Vox app runs for each vox://
// link it receives. It isn't listed in help: people use the phrases.
func newLinkCommand(ctx context.Context, stderr io.Writer, d deps) *cobra.Command {
	return &cobra.Command{
		Use:    "link <url>",
		Hidden: true,
		Args:   cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			u, err := url.Parse(args[0])
			if err == nil && u.Scheme == "vox" && u.Host == settingsWindowHost && (u.Path == "" || u.Path == "/") {
				return runSettingsWindowLink(ctx, d, u)
			}
			sw, ok := linkCommands[u.Host]
			if err != nil || u.Scheme != "vox" || !ok || (u.Path != "" && u.Path != "/") {
				return &refusal{
					message: message{heading: "Not a link Vox runs", detail: []string{fmt.Sprintf("got %q", args[0])}},
					code:    exitCouldNotRun,
				}
			}
			return runSwitch(ctx, stderr, d, "", false, sw)
		},
	}
}

// writePhraseTable prints each phrase, the link it opens, and its aliases'
// phrases, which open the same link and are optional, or none.
func writePhraseTable(w io.Writer, cmds []setup.CustomCommand) {
	var main []setup.CustomCommand
	aliases := map[string][]string{}
	for _, c := range cmds {
		if c.Alias {
			aliases[c.Link] = append(aliases[c.Link], c.Phrase)
		} else {
			main = append(main, c)
		}
	}
	phraseW, linkW := 16, 14
	for _, c := range main {
		phraseW, linkW = max(phraseW, len([]rune(c.Phrase))+2), max(linkW, len(c.Link)+1)
	}
	fmt.Fprintf(w, "  %-*s%-*s  %s\n", phraseW, "PHRASE", linkW, "OPENS", "OPTIONAL ALIASES")
	for _, c := range main {
		alias := strings.Join(aliases[c.Link], ", ")
		if alias == "" {
			alias = "none"
		}
		fmt.Fprintf(w, "  %-*s%-*s  %s\n", phraseW, c.Phrase, linkW, c.Link, alias)
	}
}

// macBackupInfo is what a backup records about this Mac (ADR-0038).
func macBackupInfo(ctx context.Context) backup.Info {
	read := func(args ...string) string {
		res, err := macRunner.Run(ctx, args[0], args[1:]...)
		if err != nil || res.ExitCode != 0 {
			return "unknown"
		}
		return strings.TrimSpace(string(res.Stdout))
	}
	return backup.Info{
		Vox:   backup.VoxBuild(),
		OS:    backup.OS{Platform: "macos", Version: read("sw_vers", "-productVersion"), Build: read("sw_vers", "-buildVersion")},
		Tools: map[string]string{"superwhisper": superwhisper.New(macRunner).Version(ctx)},
	}
}

// writeChanges prints each change in rep as a bracketed word and what
// changed (ADR-0036), and reports whether any phrase was added, updated or
// removed.
func writeChanges(w io.Writer, rep setup.Report, home string, color bool) bool {
	wordW, phraseW, shortcutW, phraseChanged := 0, 0, 0, false
	for _, c := range rep.Changes {
		wordW = max(wordW, len(changeWord(c.Verb, rep.DryRun))+2)
		if c.Kind == setup.KindShortcut {
			shortcutW = max(shortcutW, len(c.Path)+3)
		}
		if c.Kind == setup.KindPhrase {
			phraseW = max(phraseW, len([]rune(c.Path))+3)
			if c.Verb == "added" || c.Verb == "updated" || c.Verb == "removed" {
				phraseChanged = true
			}
		}
	}
	for _, c := range rep.Changes {
		verb := changeWord(c.Verb, rep.DryRun)
		word := "[" + verb + "]"
		pad := strings.Repeat(" ", wordW-len(word)+2)
		if color {
			code := changeColors[changeWord(c.Verb, false)]
			if c.Verb == "conflict" {
				code = map[bool]string{true: "33", false: "31"}[c.Optional] // yellow if optional, red if needed
			}
			if code != "" {
				word = "\x1b[" + code + "m" + word + "\x1b[0m"
			}
		}
		var what string
		switch c.Kind {
		case setup.KindPhrase:
			what = fmt.Sprintf("%-*s%s", phraseW, c.Path, c.Link)
			if c.Note != "" {
				what += "\n  " + strings.Repeat(" ", wordW+2) + c.Note
			}
		case setup.KindShortcut:
			what = fmt.Sprintf("%-*sApple Shortcut", shortcutW, c.Path)
			if c.Note != "" {
				what += "\n  " + strings.Repeat(" ", wordW+2) + c.Note
			}
		case setup.KindItem:
			what = c.Path
			if c.Note != "" {
				what += "\n  " + strings.Repeat(" ", wordW+2) + c.Note
			}
		case setup.KindBackup:
			what = "Voice Control's commands"
			if c.Path != "" {
				what += ", to " + tilde(c.Path, home)
			}
		default:
			what = tilde(c.Path, home)
		}
		fmt.Fprintf(w, "  %s%s%s\n", word, pad, what)
	}

	return phraseChanged
}
