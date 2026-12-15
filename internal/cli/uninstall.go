package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/lumaworkshop/luma-vox/internal/backup"
	"github.com/lumaworkshop/luma-vox/internal/platform"
	"github.com/lumaworkshop/luma-vox/internal/settings"
	"github.com/lumaworkshop/luma-vox/internal/setup"
)

// uninstaller removes what setup installed.
type uninstaller interface {
	Uninstall(ctx context.Context, dryRun bool) (setup.Report, error)
}

// runUninstall removes what vox setup installed, only Vox's own, and with
// all the settings file and activity log too; backups always stay (ADR-0037).
func runUninstall(ctx context.Context, stderr io.Writer, d deps, dryRun, all, noColor bool) error {
	inst, err := d.installer()
	if err != nil {
		return err
	}
	u, ok := inst.(uninstaller)
	if ok && !dryRun {
		// Put Voice Control's commands back before anything else (ADR-0044).
		if _, err := resumeIfSuspended(ctx, d); err != nil {
			return err
		}
	}
	if !ok {
		message{
			heading: "vox uninstall isn't available on " + string(platform.Current()) + " yet",
			prose:   "Vox supports macOS first; other platforms come later.",
		}.render(stderr)
		return nil
	}
	rep, err := u.Uninstall(ctx, dryRun)
	if err != nil {
		return err
	}

	// The person's own files: kept, or with --all removed. Backups always stay.
	var removable []string
	if d.configDir != nil {
		if dir, err := d.configDir(); err == nil {
			removable = append(removable, filepath.Join(dir, settings.FileName))
		}
	}
	stateDir, err := d.stateDir()
	if err != nil {
		return err
	}
	removable = append(removable, filepath.Join(stateDir, "activity.log"))
	for _, path := range removable {
		if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
			continue
		}
		verb := "kept"
		if all {
			verb = "removed"
			if !dryRun {
				if err := os.Remove(path); err != nil {
					return err
				}
				_ = os.Remove(path + ".1") // the log's previous file, if any
			}
		}
		rep.Changes = append(rep.Changes, setup.Change{Verb: verb, Path: path})
	}
	if list, _ := backup.List(stateDir); len(list) > 0 {
		rep.Changes = append(rep.Changes, setup.Change{Verb: "kept", Kind: setup.KindItem,
			Path: fmt.Sprintf("%s, %s", tilde(filepath.Join(stateDir, "backups"), d.home), plural(len(list), "backup"))})
	}
	if all && !dryRun && d.record != nil {
		d.record.Skip = true // logging this run would bring the log back
	}

	color := !noColor && d.colorErr != nil && d.colorErr()
	heading := "Vox is uninstalled"
	if dryRun {
		heading = "Vox would be uninstalled"
	}
	if color {
		heading = "\x1b[1m" + heading + "\x1b[0m"
	}
	fmt.Fprintf(stderr, "%s\n\n", heading)
	phraseChanged := writeChanges(stderr, rep, d.home, color)

	for _, c := range rep.Changes {
		if c.Kind == setup.KindBackup && c.Path != "" {
			fmt.Fprintf(stderr, "\nTo put Voice Control's commands back as they were:\n  vox restore %s\n", filepath.Base(c.Path))
		}
	}
	if d.voxPath != nil {
		if path, err := d.voxPath(); err == nil {
			fmt.Fprintf(stderr, "\nTo remove vox itself:\n  rm %s\n", tilde(path, d.home))
		}
	}
	if rep.PhraseError != "" {
		fmt.Fprintf(stderr, "\nVox couldn't remove its phrases itself: %s\n", rep.PhraseError)
		fmt.Fprint(stderr, "Remove the ones opening vox:// links in System Settings > Accessibility >\nVoice Control > Commands.\n")
	}
	if phraseChanged && !dryRun {
		fmt.Fprint(stderr, "\nIf Voice Control's Commands window is open, close and reopen it to see the changes.\n")
	}
	if rep.ShortcutsLeft {
		fmt.Fprint(stderr, "\n"+setup.ShortcutHint+"\n")
	}
	if d.record != nil {
		d.record.Outcome = "Vox is uninstalled"
	}
	return nil
}
