package macos

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/lumaworkshop/luma-vox/internal/runner"
)

// Vox's Apple Shortcuts, which turn Voice Control on and off with Apple's
// "Set Voice Control" action (ADR-0043).
const (
	ShortcutOn  = "Vox Voice Control On"
	ShortcutOff = "Vox Voice Control Off"
)

// toggleAction is Apple's "Set Voice Control" action.
const toggleAction = "com.apple.UniversalAccess.UASettingsShortcuts.UAToggleVoiceControlIntent"

// shortcutPlist is an unsigned Shortcut holding one "Set Voice Control"
// action, with %s for its parameters: none for on, state 0 for off.
const shortcutPlist = `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>WFWorkflowActions</key>
	<array>
		<dict>
			<key>WFWorkflowActionIdentifier</key>
			<string>` + toggleAction + `</string>
			<key>WFWorkflowActionParameters</key>
			<dict>%s</dict>
		</dict>
	</array>
	<key>WFWorkflowClientVersion</key>
	<string>2607.0.1</string>
	<key>WFWorkflowHasShortcutInputVariables</key>
	<false/>
	<key>WFWorkflowIcon</key>
	<dict>
		<key>WFWorkflowIconGlyphNumber</key>
		<integer>59511</integer>
		<key>WFWorkflowIconStartColor</key>
		<integer>4282601983</integer>
	</dict>
	<key>WFWorkflowImportQuestions</key>
	<array/>
	<key>WFWorkflowInputContentItemClasses</key>
	<array/>
	<key>WFWorkflowMinimumClientVersion</key>
	<integer>900</integer>
	<key>WFWorkflowMinimumClientVersionString</key>
	<string>900</string>
	<key>WFQuickActionSurfaces</key>
	<array/>
	<key>WFWorkflowTypes</key>
	<array/>
</dict>
</plist>
`

// signTries is how many times signing is tried: shortcuts sign sometimes
// fails and then works.
const signTries = 3

// Shortcuts lists, installs and runs Vox's Apple Shortcuts. Its runner's
// deadline bounds shortcuts run, which can hang.
type Shortcuts struct {
	run commandRunner
}

// NewShortcuts returns Shortcuts that run commands with r.
func NewShortcuts(r commandRunner) *Shortcuts { return &Shortcuts{run: r} }

// Installed reports which of names are in the Shortcuts app.
func (s *Shortcuts) Installed(ctx context.Context, names ...string) (map[string]bool, error) {
	res, err := s.run.Run(ctx, "shortcuts", "list")
	if err == nil && res.ExitCode != 0 {
		err = fmt.Errorf("shortcuts list exited %d: %s", res.ExitCode, strings.TrimSpace(string(res.Stderr)))
	}
	if err != nil {
		return nil, fmt.Errorf("listing Shortcuts: %w", err)
	}
	have := map[string]bool{}
	for line := range strings.Lines(string(res.Stdout)) {
		have[strings.TrimSpace(line)] = true
	}
	got := map[string]bool{}
	for _, n := range names {
		got[n] = have[n]
	}
	return got, nil
}

// Open builds the Shortcut named name, signs it and opens it, so the
// Shortcuts app offers to add it; only the person can click Add. dir holds
// the files.
func (s *Shortcuts) Open(ctx context.Context, name, dir string) error {
	params := ""
	if name == ShortcutOff {
		params = "<key>state</key><integer>0</integer>"
	}
	unsigned := filepath.Join(dir, name+".unsigned.shortcut")
	signed := filepath.Join(dir, name+".shortcut")
	if err := os.WriteFile(unsigned, fmt.Appendf(nil, shortcutPlist, params), 0o600); err != nil {
		return fmt.Errorf("writing the %s Shortcut: %w", name, err)
	}
	var err error
	for range signTries {
		var res runner.Result
		res, err = s.run.Run(ctx, "shortcuts", "sign", "--mode", "anyone", "--input", unsigned, "--output", signed)
		if err == nil && res.ExitCode != 0 {
			err = fmt.Errorf("shortcuts sign exited %d: %s", res.ExitCode, strings.TrimSpace(string(res.Stderr)))
		}
		if err == nil {
			break
		}
	}
	if err != nil {
		return fmt.Errorf("signing the %s Shortcut: %w", name, err)
	}
	res, err := s.run.Run(ctx, "open", signed)
	if err == nil && res.ExitCode != 0 {
		err = fmt.Errorf("open exited %d: %s", res.ExitCode, strings.TrimSpace(string(res.Stderr)))
	}
	if err != nil {
		return fmt.Errorf("opening the %s Shortcut: %w", name, err)
	}
	return nil
}

// Run runs the Shortcut named name. Its exit status says nothing about
// whether Voice Control changed, so it is ignored, and so is a run that hangs
// past the deadline; the observed state decides (ADR-0043).
func (s *Shortcuts) Run(ctx context.Context, name string) error {
	if _, err := s.run.Run(ctx, "shortcuts", "run", name); err != nil && !errors.Is(err, runner.ErrTimeout) {
		return fmt.Errorf("running the %s Shortcut: %w", name, err)
	}
	return nil
}

// shortcutRunner is what the shortcuts routine needs: a way to run one.
type shortcutRunner interface {
	Run(ctx context.Context, name string) error
}

// ShortcutsRoutine is the shortcuts routine: it runs Vox's Shortcut for on or
// off (ADR-0043).
type ShortcutsRoutine struct {
	Shortcuts shortcutRunner
}

// Name is the routine's name in settings and reports.
func (ShortcutsRoutine) Name() string { return "shortcuts" }

// Switch runs the Shortcut for on or off. It can't tell what it saw.
func (r ShortcutsRoutine) Switch(ctx context.Context, on bool) (string, error) {
	if on {
		return "", r.Shortcuts.Run(ctx, ShortcutOn)
	}
	return "", r.Shortcuts.Run(ctx, ShortcutOff)
}
