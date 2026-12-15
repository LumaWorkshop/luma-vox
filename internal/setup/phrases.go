package setup

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/lumaworkshop/luma-vox/internal/backup"
	"github.com/lumaworkshop/luma-vox/internal/connectors/native/macos"
)

// commandStore is what setup needs from Voice Control's custom commands.
type commandStore interface {
	CustomCommands(ctx context.Context) ([]macos.CustomCommand, error)
	ExportCommands(ctx context.Context, path string) error
	WriteCommand(ctx context.Context, key, phrase, link string, now time.Time) error
	DeleteCommand(ctx context.Context, key string) error
	CommandsChanged(ctx context.Context) error
}

// phraseOp is what setup does for one phrase.
type phraseOp struct {
	cmd  CustomCommand
	verb string   // added, updated, unchanged or conflict
	key  string   // the command to write
	drop []string // duplicates to delete
	note string
}

// installPhrases adds or fixes Vox's phrases in Voice Control's custom
// commands, backing them up first, and adds each change to rep (ADR-0039).
// It touches only commands that open vox:// links. If it can't read or
// write them, it leaves the phrases for the person to add by hand.
func (m MacOS) installPhrases(ctx context.Context, req Request, rep *Report) error {
	if m.Commands == nil {
		rep.ManualPhrases = true
		return nil
	}
	existing, err := m.Commands.CustomCommands(ctx)
	if err != nil {
		rep.ManualPhrases, rep.PhraseError = true, err.Error()
		return nil //nolint:nilerr // setup goes on, and lists the phrases to add by hand (ADR-0039).
	}
	now := time.Now()
	if m.Now != nil {
		now = m.Now()
	}

	var ops []phraseOp
	changing := false
	for _, c := range rep.Commands {
		if c.Alias && !req.IncludeAliases {
			continue
		}
		op := planPhrase(c, existing, now, len(ops))
		ops = append(ops, op)
		if op.verb == "added" || op.verb == "updated" {
			changing = true
		}
	}

	if changing {
		b := Change{Verb: "backed up", Kind: KindBackup}
		if !req.DryRun {
			info := backup.Info{Reason: "setup"}
			if m.BackupInfo != nil {
				info = m.BackupInfo(ctx)
				info.Reason = "setup"
			}
			file := backup.File{Name: "voice-control-commands.plist", From: macos.CommandsDomain,
				Export: func(path string) error { return m.Commands.ExportCommands(ctx, path) }}
			dir, err := backup.Create(m.StateDir, info, []backup.File{file}, now)
			if err != nil {
				return fmt.Errorf("backing up Voice Control's commands, so changing none: %w", err)
			}
			b.Path = dir
		}
		rep.Changes = append(rep.Changes, b)
	}
	for _, op := range ops {
		rep.Changes = append(rep.Changes, Change{Verb: op.verb, Path: op.cmd.Phrase, Kind: KindPhrase,
			Link: op.cmd.Link, Note: op.note, Optional: op.cmd.Alias})
	}
	if req.DryRun || !changing {
		return nil
	}

	for _, op := range ops {
		if op.verb != "added" && op.verb != "updated" {
			continue
		}
		err := m.Commands.WriteCommand(ctx, op.key, op.cmd.Phrase, op.cmd.Link, now)
		for _, key := range op.drop {
			if err == nil {
				err = m.Commands.DeleteCommand(ctx, key)
			}
		}
		if err != nil {
			rep.ManualPhrases, rep.PhraseError = true, err.Error()
			break
		}
	}
	if err := m.Commands.CommandsChanged(ctx); err != nil && rep.PhraseError == "" {
		rep.PhraseError = err.Error()
	}
	return nil
}

// planPhrase decides what to do for phrase c, given the commands that exist.
// The nth new command gets a key of its own.
func planPhrase(c CustomCommand, existing []macos.CustomCommand, now time.Time, n int) phraseOp {
	op := phraseOp{cmd: c}
	var ours []macos.CustomCommand
	for _, e := range existing {
		if !hasPhrase(e, c.Phrase) {
			continue
		}
		if !isVoxs(e) {
			op.verb, op.note = "conflict", "another of your commands uses this phrase; rename or remove it, then run vox setup again"
			return op
		}
		ours = append(ours, e)
	}
	switch {
	case len(ours) == 0:
		op.verb, op.key = "added", macos.NewCommandKey(now, n)
	case len(ours) == 1 && isRight(ours[0], c):
		op.verb = "unchanged"
	default:
		op.verb, op.key = "updated", ours[0].Key
		for _, e := range ours[1:] {
			op.drop = append(op.drop, e.Key)
		}
	}
	return op
}

func hasPhrase(e macos.CustomCommand, phrase string) bool {
	for _, p := range e.Phrases {
		if strings.EqualFold(strings.TrimSpace(p), phrase) {
			return true
		}
	}
	return false
}

// isVoxs reports whether a command is Vox's: one that opens a vox:// link.
func isVoxs(e macos.CustomCommand) bool {
	if e.Type != "URL" {
		return false
	}
	for _, l := range e.Links {
		if strings.HasPrefix(l, "vox://") {
			return true
		}
	}
	return false
}

// isRight reports whether a command of Vox's is exactly phrase c: that one
// phrase, in any app, opening c's link, and turned on.
func isRight(e macos.CustomCommand, c CustomCommand) bool {
	return len(e.Phrases) == 1 && len(e.Links) == 1 && e.Links[0] == c.Link &&
		e.Scope == macos.SystemWideScope && e.Enabled
}
