package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/lumaworkshop/luma-vox/internal/connectors/native/macos"
	"github.com/lumaworkshop/luma-vox/internal/core"
	"github.com/lumaworkshop/luma-vox/internal/settings"
	"github.com/lumaworkshop/luma-vox/internal/setup"
)

// phraseReader reads the command recognizer's custom commands.
type phraseReader interface {
	CustomCommands(ctx context.Context) ([]macos.CustomCommand, error)
}

// linkAnswer is what the Vox app's run of vox://doctor logged.
type linkAnswer struct {
	Exit    int
	Outcome string
	Details []string
}

// What a check found, each shown as a bracketed word (ADR-0036).
const (
	checkOK      = "ok"
	checkWarning = "warning" // matters, but Vox still works
	checkProblem = "problem" // Vox can't work properly
	checkSkipped = "skipped" // couldn't be checked, with why; not a bad result
)

// checkColors are the ANSI colours for each result's word: green, yellow,
// red and dim.
var checkColors = map[string]string{checkOK: "32", checkWarning: "33", checkProblem: "31", checkSkipped: "2"}

// checkResult is one thing vox doctor checked.
type checkResult struct {
	Name   string `json:"name"`
	Status string `json:"status"`
	Detail string `json:"detail"`
	Fix    string `json:"fix,omitempty"` // a command that runs as written
}

// doctorReport is what vox doctor prints, as text or JSON.
type doctorReport struct {
	Ready    bool          `json:"ready"`
	Problems int           `json:"problems"`
	Warnings int           `json:"warnings"`
	Checks   []checkResult `json:"checks"`
}

// Commands that fix what vox doctor finds.
const (
	fixSetup         = "vox setup"
	fixSetupAliases  = "vox setup --include-aliases"
	fixAccessibility = `open "x-apple.systempreferences:com.apple.preference.security?Privacy_Accessibility"`
	fixFiles         = `open "x-apple.systempreferences:com.apple.preference.security?Privacy_FilesAndFolders"`
)

// runDoctor checks everything Vox needs and says how to fix what's wrong.
// It exits 3 when something needs fixing.
func runDoctor(ctx context.Context, d deps, asJSON, noColor bool) error {
	r, err := doctor(ctx, d)
	if err != nil {
		return err
	}
	if asJSON {
		enc := json.NewEncoder(d.stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(r); err != nil {
			return err
		}
	} else {
		writeDoctor(d.stdout, r, !noColor && d.color != nil && d.color())
	}
	if d.record != nil {
		d.record.Outcome = map[bool]string{true: "Vox is ready", false: "Vox needs attention"}[r.Ready]
	}
	if !r.Ready {
		return &refusal{message: message{heading: "Vox needs attention"}, code: exitNotSetUp, silent: true}
	}
	return nil
}

func doctor(ctx context.Context, d deps) (doctorReport, error) {
	var r doctorReport
	add := func(c checkResult) { r.Checks = append(r.Checks, c) }

	trigger, err := triggerFor(d, "")
	if err != nil {
		return r, err
	}
	aliases, err := aliasesFor(d, nil)
	if err != nil {
		return r, err
	}

	// Vox's own pieces: what vox setup would change is what's missing or
	// out of date, so the two never disagree.
	inst, err := d.installer()
	if err != nil {
		return r, err
	}
	var phrases []setupPhrase
	if inst != nil {
		rep, err := inst.Install(ctx, setup.Request{Trigger: trigger, Aliases: aliases, DryRun: true})
		if err != nil {
			return r, err
		}
		for _, c := range rep.Changes {
			if c.Kind == setup.KindFile {
				add(pieceCheck(c.Path, c.Verb))
			}
		}
		for _, c := range rep.Commands {
			phrases = append(phrases, setupPhrase{c.Phrase, c.Link, !strings.HasPrefix(c.Phrase, trigger+" ")})
		}
	}
	add(settingsCheck(d))

	// The Vox app, end to end.
	if d.probeLink != nil {
		ans, err := d.probeLink(ctx)
		for _, c := range linkChecks(ans, err) {
			add(c)
		}
	}

	// The voice systems.
	if d.commandState != nil {
		add(commandCheck(ctx, d))
	}
	if d.dictationApp != nil {
		add(dictationCheck(ctx, d))
	}

	// The phrases: each of the trigger word's, each followed by one row for
	// its alias phrases, which are optional.
	if d.phrases != nil && len(phrases) > 0 {
		cmds, err := d.phrases.CustomCommands(ctx)
		for _, p := range phrases {
			if p.alias {
				continue
			}
			c := phraseCheck(p.phrase, p.link, cmds, err)
			c.Name = linkName(p.link) + " trigger"
			add(c)
			if c, ok := aliasCheck(linkName(p.link), phrases, cmds, err, trigger); ok {
				add(c)
			}
		}
	}

	if d.shortcuts != nil {
		r.Checks = append(r.Checks, shortcutChecks(ctx, d)...)
	}
	if d.suspender != nil {
		r.Checks = append(r.Checks, catalogueCheck(ctx, d))
	}
	if isSuspended(d) {
		r.Checks = append(r.Checks, checkResult{Name: "Vox", Status: checkWarning,
			Detail: "suspended: " + d.recognizer.Name() + "'s own commands are off", Fix: "vox resume"})
	}

	for _, c := range r.Checks {
		switch c.Status {
		case checkProblem:
			r.Problems++
		case checkWarning:
			r.Warnings++
		}
	}
	r.Ready = r.Problems == 0
	return r, nil
}

// setupPhrase is a phrase vox setup lists, and whether it's an alias's.
type setupPhrase struct {
	phrase, link string
	alias        bool
}

// linkName is a vox:// link's command, such as dictate.
func linkName(link string) string { return strings.TrimPrefix(link, "vox://") }

// aliasCheck reports the alias phrases for one command, such as over, as one
// row: ok when all are in
// the command recognizer's commands and right, a warning when any is
// missing or wrong, since they're optional. ok is false when there are none.
func aliasCheck(name string, phrases []setupPhrase, cmds []macos.CustomCommand, err error, trigger string) (checkResult, bool) {
	c := checkResult{Name: name + " aliases"}
	var all, missing, wrong []string
	for _, p := range phrases {
		if !p.alias || linkName(p.link) != name {
			continue
		}
		all = append(all, p.phrase)
		if err != nil {
			continue
		}
		pc := phraseCheck(p.phrase, p.link, cmds, nil)
		switch {
		case pc.Status == checkOK:
		case strings.HasPrefix(pc.Detail, "not in"):
			missing = append(missing, p.phrase)
		default:
			wrong = append(wrong, p.phrase+": "+pc.Detail)
		}
	}
	if len(all) == 0 {
		return c, false
	}
	switch {
	case err != nil:
		c.Status, c.Detail = checkSkipped, err.Error()
	case len(missing) == 0 && len(wrong) == 0:
		c.Status, c.Detail = checkOK, strings.Join(all, ", ")+": in Voice Control"
	default:
		var parts []string
		parts = append(parts, wrong...)
		if len(missing) > 0 {
			parts = append(parts, strings.Join(missing, ", ")+": not in Voice Control (optional, only if it mishears "+trigger+")")
			c.Fix = fixSetupAliases
		}
		c.Status, c.Detail = checkWarning, strings.Join(parts, "; ")
	}
	return c, true
}

// pieceCheck turns what vox setup would do to a path into a check.
func pieceCheck(path, verb string) checkResult {
	name := map[string]string{"Vox.app": "Vox app", "vox-helper": "vox-helper", "vox.json": "Vox's Superwhisper mode"}[filepath.Base(path)]
	if name == "" {
		name = filepath.Base(path)
	}
	switch verb {
	case "unchanged":
		return checkResult{Name: name, Status: checkOK, Detail: "installed and up to date"}
	case "created":
		return checkResult{Name: name, Status: checkProblem, Detail: "not installed", Fix: fixSetup}
	}
	return checkResult{Name: name, Status: checkProblem, Detail: "out of date", Fix: fixSetup}
}

func settingsCheck(d deps) checkResult {
	c := checkResult{Name: "settings file"}
	if d.configDir == nil {
		c.Status, c.Detail = checkSkipped, "no settings directory on this platform"
		return c
	}
	dir, err := d.configDir()
	if err != nil {
		c.Status, c.Detail = checkSkipped, err.Error()
		return c
	}
	path := filepath.Join(dir, settings.FileName)
	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		c.Status, c.Detail, c.Fix = checkWarning, "none yet; every setting is at its default", fixSetup
		return c
	}
	if _, err := settings.Read(dir); err != nil {
		c.Status, c.Detail, c.Fix = checkProblem, err.Error(), "open "+strconv.Quote(path)
		return c
	}
	c.Status, c.Detail = checkOK, "reads cleanly"
	return c
}

// linkChecks reads what the Vox app logged when it ran vox://doctor: that it
// answered, whether it could read the dictation tool's recordings, and
// whether it may press keys.
func linkChecks(ans linkAnswer, err error) []checkResult {
	link := checkResult{Name: "vox:// links"}
	recordings := checkResult{Name: "recordings access"}
	access := checkResult{Name: "Accessibility"}
	if err != nil {
		link.Status, link.Detail, link.Fix = checkProblem, "the Vox app didn't answer vox://doctor: "+err.Error(), fixSetup
		recordings.Status, recordings.Detail = checkSkipped, "needs the Vox app to answer"
		access.Status, access.Detail = checkSkipped, "needs the Vox app to answer"
		return []checkResult{link, recordings, access}
	}
	link.Status, link.Detail = checkOK, "the Vox app answered vox://doctor"
	if ans.Exit != 0 {
		recordings.Status, recordings.Detail, recordings.Fix = checkProblem, "the Vox app can't read them: "+ans.Outcome, fixFiles
	} else {
		recordings.Status, recordings.Detail = checkOK, "the Vox app can read the dictation tool's recordings"
	}
	access.Status, access.Detail = checkSkipped, "the Vox app didn't say"
	for _, dt := range ans.Details {
		switch dt {
		case "accessibility: allowed":
			access.Status, access.Detail = checkOK, "allowed for the Vox app, so it can paste"
		case "accessibility: not allowed":
			access.Status, access.Detail, access.Fix = checkProblem, "not allowed for the Vox app, so it can't paste; turn on Vox under Accessibility, called Device Control and Data Access on newer macOS", fixAccessibility
		}
	}
	return []checkResult{link, recordings, access}
}

// catalogueCheck reports whether the command recognizer's built-in commands
// can be read, as vox suspend reads them, since a macOS update could move or
// reshape them (ADR-0044).
func catalogueCheck(ctx context.Context, d deps) checkResult {
	c := checkResult{Name: "built-in commands"}
	n, err := d.suspender.CatalogueCount(ctx)
	switch {
	case err != nil:
		c.Status, c.Detail = checkProblem, "can't be read, so vox suspend can't work: "+err.Error()
	case n == 0:
		c.Status, c.Detail = checkProblem, "none found; vox suspend can't work on this macOS"
	default:
		c.Status, c.Detail = checkOK, fmt.Sprintf("%d found, so vox suspend works", n)
	}
	return c
}

// shortcutChecks reports whether each of Vox's Apple Shortcuts is installed.
// A missing one is a warning: nothing depends on them yet (ADR-0043).
func shortcutChecks(ctx context.Context, d deps) []checkResult {
	names := []struct{ name, row string }{{macos.ShortcutOn, "Shortcut on"}, {macos.ShortcutOff, "Shortcut off"}}
	have, err := d.shortcuts.Installed(ctx, macos.ShortcutOn, macos.ShortcutOff)
	var out []checkResult
	for _, n := range names {
		c := checkResult{Name: n.row}
		switch {
		case err != nil:
			c.Status, c.Detail = checkSkipped, err.Error()
		case have[n.name]:
			c.Status, c.Detail = checkOK, "installed"
		default:
			c.Status, c.Detail, c.Fix = checkWarning, "not installed", fixSetup
		}
		out = append(out, c)
	}
	return out
}

func commandCheck(ctx context.Context, d deps) checkResult {
	c := checkResult{Name: d.recognizer.Name()}
	st, err := d.commandState.Status(ctx)
	switch {
	case err != nil:
		c.Status, c.Detail = checkSkipped, err.Error()
	case st == core.StatusOn:
		c.Status, c.Detail = checkOK, "on"
	case st == core.StatusAsleep:
		c.Status, c.Detail = checkOK, "on, asleep"
	case st == core.StatusOff:
		c.Status, c.Detail, c.Fix = checkProblem, "off", "vox on"
	default:
		c.Status, c.Detail = checkSkipped, "whether it's on can't be read"
	}
	return c
}

func dictationCheck(ctx context.Context, d deps) checkResult {
	c := checkResult{Name: d.dictation.Name()}
	running, err := d.dictationApp.Running(ctx)
	switch {
	case err != nil:
		c.Status, c.Detail = checkSkipped, err.Error()
	case running:
		c.Status, c.Detail = checkOK, "running"
	default:
		c.Status, c.Detail, c.Fix = checkProblem, "not running", "open -a "+d.dictation.Name()
	}
	return c
}

// phraseCheck checks one phrase among the command recognizer's custom
// commands: present once, opening link, and turned on.
func phraseCheck(phrase, link string, cmds []macos.CustomCommand, err error) checkResult {
	c := checkResult{Name: phrase}
	if err != nil {
		c.Status, c.Detail = checkSkipped, err.Error()
		return c
	}
	var found []macos.CustomCommand
	for _, cmd := range cmds {
		for _, p := range cmd.Phrases {
			if strings.EqualFold(strings.TrimSpace(p), phrase) {
				found = append(found, cmd)
				break
			}
		}
	}
	switch {
	case len(found) == 0:
		c.Status, c.Detail, c.Fix = checkProblem, "not in Voice Control's commands; vox setup adds it", fixSetup
	case len(found) > 1:
		c.Status, c.Detail = checkProblem, fmt.Sprintf("in Voice Control's commands %d times; delete all but one", len(found))
	case found[0].Type != "URL" || len(found[0].Links) != 1 || found[0].Links[0] != link:
		c.Status, c.Detail = checkProblem, "doesn't open "+link+"; set it to Open URL "+link
	case !found[0].Enabled:
		c.Status, c.Detail = checkProblem, "turned off in Voice Control's commands"
	default:
		c.Status, c.Detail = checkOK, "opens "+link
	}
	return c
}

func writeDoctor(w io.Writer, r doctorReport, color bool) {
	fmt.Fprintf(w, "%-10s %-25s %s\n", "RESULT", "CHECK", "FOUND")
	for _, c := range r.Checks {
		word := "[" + c.Status + "]"
		pad := strings.Repeat(" ", max(10-len(word), 0))
		if color {
			word = "\x1b[" + checkColors[c.Status] + "m" + word + "\x1b[0m"
		}
		fmt.Fprintf(w, "%s%s %-25s %s\n", word, pad, c.Name, c.Detail)
		if c.Fix != "" && (c.Status == checkProblem || c.Status == checkWarning) {
			fmt.Fprintf(w, "%37sFix it with: %s\n", "", c.Fix)
		}
	}
	fmt.Fprintln(w)
	switch {
	case r.Problems > 0:
		fmt.Fprintf(w, "%s found, and %s.\n", plural(r.Problems, "problem"), plural(r.Warnings, "warning"))
	case r.Warnings > 0:
		fmt.Fprintf(w, "All checks passed, with %s.\n", plural(r.Warnings, "warning"))
	default:
		fmt.Fprintln(w, "All checks passed.")
	}
}

// plural is n and noun, with an s unless n is 1.
func plural(n int, noun string) string {
	if n == 1 {
		return "1 " + noun
	}
	return strconv.Itoa(n) + " " + noun + "s"
}

// probeVoxApp opens vox://doctor through the Vox app and waits up to wait
// for its line in the activity log in stateDir.
func probeVoxApp(ctx context.Context, open func(context.Context) error, stateDir string, wait time.Duration) (linkAnswer, error) {
	start := time.Now().Add(-time.Second) // the log's times are to the millisecond
	if err := open(ctx); err != nil {
		return linkAnswer{}, err
	}
	deadline := time.Now().Add(wait)
	for time.Now().Before(deadline) {
		if ans, ok := findLinkAnswer(filepath.Join(stateDir, "activity.log"), start); ok {
			return ans, nil
		}
		select {
		case <-ctx.Done():
			return linkAnswer{}, ctx.Err()
		case <-time.After(200 * time.Millisecond):
		}
	}
	return linkAnswer{}, fmt.Errorf("no answer within %s", wait)
}

var (
	logTime    = regexp.MustCompile(`^time=(\S+)`)
	logExit    = regexp.MustCompile(` exit=(\d+)`)
	logOutcome = regexp.MustCompile(` outcome=("(?:[^"\\]|\\.)*"|\S+)`)
	logDetails = regexp.MustCompile(` details=("(?:[^"\\]|\\.)*"|\S+)`)
)

// findLinkAnswer finds the last vox://doctor run logged after since.
func findLinkAnswer(path string, since time.Time) (linkAnswer, bool) {
	data, err := os.ReadFile(path) //nolint:gosec // G304: Vox's own log.
	if err != nil {
		return linkAnswer{}, false
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		line := lines[i]
		if !strings.Contains(line, `cmd="vox link vox://doctor"`) {
			continue
		}
		m := logTime.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		t, err := time.ParseInLocation("2006-01-02T15:04:05.000", m[1], time.Local)
		if err != nil || t.Before(since) {
			return linkAnswer{}, false
		}
		var ans linkAnswer
		if m := logExit.FindStringSubmatch(line); m != nil {
			ans.Exit, _ = strconv.Atoi(m[1])
		}
		ans.Outcome = unquoteLog(logOutcome.FindStringSubmatch(line))
		if dt := unquoteLog(logDetails.FindStringSubmatch(line)); dt != "" {
			ans.Details = strings.Split(dt, "; ")
		}
		return ans, true
	}
	return linkAnswer{}, false
}

func unquoteLog(m []string) string {
	if m == nil {
		return ""
	}
	if s, err := strconv.Unquote(m[1]); err == nil {
		return s
	}
	return m[1]
}
