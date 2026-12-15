package cli

import (
	"context"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/lumaworkshop/luma-vox/internal/backup"
	"github.com/lumaworkshop/luma-vox/internal/connectors/native/macos"
	"github.com/lumaworkshop/luma-vox/internal/state"
)

// restorer puts backed-up settings back (ADR-0040).
type restorer interface {
	ExportCommands(ctx context.Context, path string) error
	ImportCommands(ctx context.Context, path string) error
	CommandsChanged(ctx context.Context) error
}

// holdsNames are the plain names of the settings a backup can hold.
var holdsNames = map[string]string{macos.CommandsDomain: "Voice Control's commands"}

func holds(files []backup.Saved) string {
	var names []string
	for _, f := range files {
		name := holdsNames[f.From]
		if name == "" {
			name = f.From
		}
		names = append(names, name)
	}
	return strings.Join(names, ", ")
}

// runRestore lists the backups, or puts one back (ADR-0040).
func runRestore(ctx context.Context, stderr io.Writer, d deps, args []string, latest, dryRun, noColor bool) error {
	dir, err := d.stateDir()
	if err != nil {
		return err
	}
	list, err := backup.List(dir)
	if err != nil {
		return err
	}
	if len(args) == 0 && !latest {
		writeBackupList(d.stdout, list)
		return nil
	}
	if len(args) > 0 && latest {
		return &refusal{message: message{heading: "Name a backup or use --latest, not both", leadIn: "See the backups with", command: "vox restore"}, code: exitCouldNotRun}
	}
	if d.restorer == nil {
		return &refusal{message: message{heading: "vox restore isn't available on this platform yet"}, code: exitCouldNotRun}
	}

	var b backup.Backup
	switch {
	case latest && len(list) == 0:
		return &refusal{message: message{heading: "There are no backups yet", prose: "Vox makes one before it changes another program's settings."}, code: exitCouldNotRun}
	case latest:
		b = list[0]
	default:
		found := false
		for _, l := range list {
			if l.Name == args[0] {
				b, found = l, true
			}
		}
		if !found {
			return &refusal{message: message{heading: "There's no backup named " + args[0], leadIn: "See the backups with", command: "vox restore"}, code: exitCouldNotRun}
		}
	}

	cantRestore := func(why string) error {
		return &refusal{message: message{heading: "Backup " + b.Name + " can't be restored", detail: []string{why}, prose: "Nothing was changed."}, code: exitCouldNotRun}
	}
	if err := b.Verify(); err != nil {
		return cantRestore(err.Error())
	}
	if b.OS.Platform != "macos" {
		return cantRestore("it was made on " + b.OS.Platform + ", and this is macos")
	}
	for _, f := range b.Files {
		if f.From != macos.CommandsDomain {
			return cantRestore("this Vox doesn't know how to restore " + f.From)
		}
	}
	var warnings []string
	if d.backupInfo != nil {
		now := d.backupInfo(ctx)
		if b.OS.Version != now.OS.Version {
			warnings = append(warnings, fmt.Sprintf("made with macOS %s; this Mac has %s, so it may not fit", b.OS.Version, now.OS.Version))
		}
		for tool, v := range b.Tools {
			if cur, ok := now.Tools[tool]; ok && cur != v {
				warnings = append(warnings, fmt.Sprintf("made with %s %s; this Mac has %s", tool, v, cur))
			}
		}
	}

	lock, err := state.Acquire(dir)
	if err != nil {
		return err
	}
	defer func() { _ = lock.Release() }()

	saved := ""
	if !dryRun {
		info := backup.Info{}
		if d.backupInfo != nil {
			info = d.backupInfo(ctx)
		}
		info.Reason = "restore"
		file := backup.File{Name: "voice-control-commands.plist", From: macos.CommandsDomain,
			Export: func(path string) error { return d.restorer.ExportCommands(ctx, path) }}
		if saved, err = backup.Create(dir, info, []backup.File{file}, time.Now()); err != nil {
			return fmt.Errorf("backing up the current settings, so restoring nothing: %w", err)
		}
		for _, f := range b.Files {
			if err := d.restorer.ImportCommands(ctx, b.Dir+"/"+f.Name); err != nil {
				return fmt.Errorf("restoring %s (the settings from before are in %s): %w", holdsNames[f.From], tilde(saved, d.home), err)
			}
		}
		if err := d.restorer.CommandsChanged(ctx); err != nil {
			return err
		}
	}
	writeRestoreReport(stderr, b, saved, warnings, d.home, dryRun, !noColor && d.colorErr != nil && d.colorErr())
	if d.record != nil {
		d.record.Outcome = "Restored " + b.Name
	}
	return nil
}

func writeBackupList(w io.Writer, list []backup.Backup) {
	if len(list) == 0 {
		fmt.Fprintln(w, "There are no backups yet. Vox makes one before it changes another program's settings.")
		return
	}
	fmt.Fprintf(w, "%-20s%-20s%-12s%s\n", "BACKUP", "MADE", "REASON", "HOLDS")
	for _, b := range list {
		fmt.Fprintf(w, "%-20s%-20s%-12s%s\n", b.Name, b.Created.Local().Format("2 Jan 2006 15:04"), b.Reason, holds(b.Files))
	}
	fmt.Fprintln(w, "\nPut one back with: vox restore <backup>, or vox restore --latest")
}

func writeRestoreReport(w io.Writer, b backup.Backup, saved string, warnings []string, home string, dryRun, color bool) {
	heading := "Vox restored a backup"
	if dryRun {
		heading = "Vox would restore a backup"
	}
	if color {
		heading = "\x1b[1m" + heading + "\x1b[0m"
	}
	fmt.Fprintf(w, "%s\n\n", heading)
	type row struct{ verb, what string }
	var rows []row
	for _, warn := range warnings {
		rows = append(rows, row{"warning", warn})
	}
	what := holds(b.Files)
	backedUp := what
	if saved != "" {
		backedUp += ", to " + tilde(saved, home)
	}
	rows = append(rows, row{"backed up", backedUp}, row{"restored", what + ", from " + tilde(b.Dir, home)})
	width := 0
	for _, r := range rows {
		width = max(width, len(changeWord(r.verb, dryRun))+2)
	}
	for _, r := range rows {
		word := "[" + changeWord(r.verb, dryRun) + "]"
		pad := strings.Repeat(" ", width-len(word)+2)
		if color {
			code := changeColors[r.verb]
			if r.verb == "warning" {
				code = "33"
			}
			word = "\x1b[" + code + "m" + word + "\x1b[0m"
		}
		fmt.Fprintf(w, "  %s%s%s\n", word, pad, r.what)
	}
	if !dryRun {
		fmt.Fprint(w, "\nIf Voice Control's Commands window is open, close and reopen it to see the changes.\n")
	}
}
