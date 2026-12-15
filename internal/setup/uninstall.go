package setup

import (
	"context"
	"errors"
	"fmt"
	"os"
	"slices"
	"time"

	"github.com/lumaworkshop/luma-vox/internal/backup"
	"github.com/lumaworkshop/luma-vox/internal/connectors/native/macos"
	"github.com/lumaworkshop/luma-vox/internal/helper"
)

// KindItem is a change to something that isn't a file, phrase or backup,
// such as the Vox app's permissions; its Path is shown as written.
const KindItem = "item"

// bundleID is the Vox app's, under which macOS keeps its permissions.
const bundleID = "com.lumaworkshop.vox"

// modeRemover removes the dictation tool's Vox mode.
type modeRemover interface {
	RemoveMode(ctx context.Context, stateDir string, dryRun bool) (path, verb string, switched bool, err error)
}

// Uninstall removes what Install added, only Vox's own: its phrases in
// Voice Control, backed up first; the dictation tool's Vox mode; vox-helper;
// the Vox app; and the app's permissions (ADR-0037). With dryRun it reports
// what it would do and changes nothing. Running it again changes nothing.
func (m MacOS) Uninstall(ctx context.Context, dryRun bool) (Report, error) {
	rep := Report{DryRun: dryRun}

	if err := m.removePhrases(ctx, &rep, dryRun); err != nil {
		return Report{}, err
	}
	// No program can remove Shortcuts, so only note whether any are left.
	if m.Shortcuts != nil {
		if have, err := m.Shortcuts.Installed(ctx, shortcutNames...); err == nil {
			rep.ShortcutsLeft = have[macos.ShortcutOn] || have[macos.ShortcutOff]
		}
	}

	if r, ok := m.Modes.(modeRemover); ok {
		path, verb, switched, err := r.RemoveMode(ctx, m.StateDir, dryRun)
		if err != nil {
			return Report{}, fmt.Errorf("removing the Vox mode: %w", err)
		}
		if switched {
			rep.Changes = append(rep.Changes, Change{Verb: "updated", Kind: KindItem, Path: "Superwhisper's mode, from Vox's back to Default"})
		}
		rep.Changes = append(rep.Changes, Change{Verb: verb, Path: path})
	}

	if m.HelperDir != "" {
		path, verb, err := helper.Remove(m.HelperDir, dryRun)
		if err != nil {
			return Report{}, fmt.Errorf("removing vox-helper: %w", err)
		}
		rep.Changes = append(rep.Changes, Change{Verb: verb, Path: path})
	}

	app := m.AppPath()
	if _, err := os.Stat(app); errors.Is(err, os.ErrNotExist) {
		rep.Changes = append(rep.Changes, Change{Verb: "unchanged", Path: app})
		return rep, nil
	}
	permissions := Change{Verb: "removed", Kind: KindItem, Path: "the Vox app's permissions (Accessibility, called Device Control and Data Access on newer macOS, and Documents)"}
	if !dryRun {
		// Reset its permissions first: tccutil finds the app by its bundle
		// ID only while it's registered. A failure here doesn't stop the
		// rest; the report says how to do it by hand.
		if res, err := m.Run.Run(ctx, "tccutil", "reset", "All", bundleID); err != nil || res.ExitCode != 0 {
			permissions = Change{Verb: "conflict", Kind: KindItem, Optional: true,
				Path: "the Vox app's permissions weren't reset",
				Note: "remove Vox in System Settings > Privacy & Security > Accessibility (called Device Control and Data Access on newer macOS) and Files & Folders"}
		}
		// Unregister it, so no vox:// link finds an app that's gone; a
		// failure here only leaves a stale entry macOS clears itself.
		_, _ = m.Run.Run(ctx, lsregister, "-u", app)
		if err := os.RemoveAll(app); err != nil {
			return Report{}, fmt.Errorf("removing the Vox app: %w", err)
		}
	}
	rep.Changes = append(rep.Changes, Change{Verb: "removed", Path: app}, permissions)
	return rep, nil
}

// removePhrases removes the custom commands that open vox:// links, after
// backing them up, and adds each to rep.
func (m MacOS) removePhrases(ctx context.Context, rep *Report, dryRun bool) error {
	if m.Commands == nil {
		return nil
	}
	existing, err := m.Commands.CustomCommands(ctx)
	if err != nil {
		rep.PhraseError = err.Error()
		return nil //nolint:nilerr // the rest still goes, and the report says to remove the phrases by hand.
	}
	var ours []macos.CustomCommand
	for _, e := range existing {
		if isVoxs(e) {
			ours = append(ours, e)
		}
	}
	// In setup's order: dictate, command, over, then any other.
	order := map[string]int{"vox://dictate": 0, "vox://command": 1, "vox://over": 2}
	rank := func(e macos.CustomCommand) int {
		if len(e.Links) > 0 {
			if r, ok := order[e.Links[0]]; ok {
				return r
			}
		}
		return len(order)
	}
	slices.SortStableFunc(ours, func(a, b macos.CustomCommand) int { return rank(a) - rank(b) })
	if len(ours) == 0 {
		rep.Changes = append(rep.Changes, Change{Verb: "unchanged", Kind: KindItem, Path: "Voice Control's commands: none of Vox's"})
		return nil
	}
	now := time.Now()
	if m.Now != nil {
		now = m.Now()
	}
	b := Change{Verb: "backed up", Kind: KindBackup}
	if !dryRun {
		info := backup.Info{}
		if m.BackupInfo != nil {
			info = m.BackupInfo(ctx)
		}
		info.Reason = "uninstall"
		file := backup.File{Name: "voice-control-commands.plist", From: macos.CommandsDomain,
			Export: func(path string) error { return m.Commands.ExportCommands(ctx, path) }}
		dir, err := backup.Create(m.StateDir, info, []backup.File{file}, now)
		if err != nil {
			return fmt.Errorf("backing up Voice Control's commands, so removing none: %w", err)
		}
		b.Path = dir
	}
	rep.Changes = append(rep.Changes, b)
	for _, e := range ours {
		phrase, link := "", ""
		if len(e.Phrases) > 0 {
			phrase = e.Phrases[0]
		}
		if len(e.Links) > 0 {
			link = e.Links[0]
		}
		rep.Changes = append(rep.Changes, Change{Verb: "removed", Kind: KindPhrase, Path: phrase, Link: link})
		if !dryRun {
			if err := m.Commands.DeleteCommand(ctx, e.Key); err != nil {
				rep.PhraseError = err.Error()
				break
			}
		}
	}
	if !dryRun {
		if err := m.Commands.CommandsChanged(ctx); err != nil && rep.PhraseError == "" {
			rep.PhraseError = err.Error()
		}
	}
	return nil
}
