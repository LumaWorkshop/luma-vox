package setup

import (
	"context"
	"os"
	"slices"
	"time"

	"github.com/lumaworkshop/luma-vox/internal/connectors/native/macos"
)

// KindShortcut is an Apple Shortcut Vox installs (ADR-0043).
const KindShortcut = "shortcut"

// shortcutStore is what setup needs from the Shortcuts app.
type shortcutStore interface {
	Installed(ctx context.Context, names ...string) (map[string]bool, error)
	Open(ctx context.Context, name, dir string) error
}

// defaultAddWait is how long setup waits for the person to click Add for
// each Shortcut it opens.
const defaultAddWait = time.Minute

// shortcutNames are Vox's Shortcuts, in the order setup reports them.
var shortcutNames = []string{macos.ShortcutOn, macos.ShortcutOff}

// installShortcuts installs Vox's Shortcuts that are missing: it opens each
// in the Shortcuts app, then waits for the person to click Add, since only
// they can (ADR-0043). Ones already there are left alone, and ones not added
// in time are skipped, not failed: nothing depends on them yet.
func (m MacOS) installShortcuts(ctx context.Context, rep *Report) error {
	have, err := m.Shortcuts.Installed(ctx, shortcutNames...)
	if err != nil {
		return err
	}
	var missing []string
	for _, n := range shortcutNames {
		if !have[n] {
			missing = append(missing, n)
		}
	}
	if len(missing) > 0 && !rep.DryRun {
		if err := m.openShortcuts(ctx, missing); err != nil {
			return err
		}
		have = m.waitForShortcuts(ctx, missing, have)
	}
	for _, n := range shortcutNames {
		c := Change{Verb: "unchanged", Kind: KindShortcut, Path: n}
		switch {
		case rep.DryRun && !have[n]:
			c.Verb = "added"
		case !have[n]:
			c.Verb, c.Note = "skipped", "not added; run vox setup again to retry"
		case slices.Contains(missing, n):
			c.Verb = "added"
		}
		rep.Changes = append(rep.Changes, c)
	}
	return nil
}

// openShortcuts builds and opens each of names, after saying what to click.
func (m MacOS) openShortcuts(ctx context.Context, names []string) error {
	dir, err := os.MkdirTemp("", "vox-shortcuts-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(dir) }()
	if m.Notify != nil {
		if len(names) == len(shortcutNames) {
			m.Notify("Click Add Shortcut in Shortcuts for each of Vox's two Shortcuts.")
		} else {
			m.Notify("Click Add Shortcut in Shortcuts for Vox's Shortcut.")
		}
	}
	for _, n := range names {
		if err := m.Shortcuts.Open(ctx, n, dir); err != nil {
			return err
		}
	}
	return nil
}

// waitForShortcuts checks the Shortcuts app until every one of names is
// there, or the wait runs out, and returns what is installed.
func (m MacOS) waitForShortcuts(ctx context.Context, names []string, have map[string]bool) map[string]bool {
	wait := m.AddWait
	if wait == 0 {
		wait = defaultAddWait
	}
	end := time.Now().Add(wait)
	for {
		if now, err := m.Shortcuts.Installed(ctx, shortcutNames...); err == nil {
			have = now
		}
		done := true
		for _, n := range names {
			done = done && have[n]
		}
		if done || time.Now().After(end) {
			return have
		}
		select {
		case <-ctx.Done():
			return have
		case <-time.After(min(time.Second, wait)):
		}
	}
}

// ShortcutHint is what vox uninstall says about Vox's Shortcuts, which no
// program can remove.
const ShortcutHint = "Remove Vox's two Shortcuts, \"" + macos.ShortcutOn + "\" and \"Vox Voice Control\n" +
	"Off\", in the Shortcuts app: no program can."
