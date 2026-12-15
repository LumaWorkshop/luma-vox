// Package setup installs what Vox needs on a platform, and says exactly what
// it changed (ADR-0016). Each platform has its own installer; only macOS is
// built so far.
package setup

import (
	"fmt"
	"regexp"
)

// Change is one thing setup did, or would do with a dry run.
type Change struct {
	Verb string // created, updated, unchanged; for a phrase, added, updated,
	// unchanged or conflict; for a backup, backed up
	Path string // the file, the phrase, or the backup's folder
	Kind string // KindFile, KindPhrase, KindBackup, KindItem or KindShortcut
	Link string // for a phrase, the link it opens
	Note string // why, for a phrase in conflict
	// Optional marks an alias's phrase, which Vox can work without.
	Optional bool
}

// The kinds of change setup reports.
const (
	KindFile   = ""
	KindPhrase = "phrase"
	KindBackup = "backup"
)

// Request is what setup is asked to do.
type Request struct {
	Trigger        string
	Aliases        []string
	DryRun         bool
	IncludeAliases bool // also add the aliases' phrases (ADR-0039)
}

// Report is what setup changed, and the custom commands a person must still
// add by hand.
type Report struct {
	Changes  []Change
	Commands []CustomCommand
	DryRun   bool
	// Prompted is set when setup made macOS ask for a permission the Vox
	// app needs, so the person knows to allow it.
	Prompted bool
	// ManualPhrases is set when setup couldn't add the phrases itself, so
	// the person must add Commands by hand; PhraseError says why.
	ManualPhrases bool
	PhraseError   string
	// ShortcutsLeft is set by uninstall when Vox's Shortcuts are still in
	// the Shortcuts app, which only the person can remove (ADR-0043).
	ShortcutsLeft bool
}

// CustomCommand is a phrase to add to the command recognizer, and the link it
// opens.
type CustomCommand struct {
	Phrase string
	Link   string
	Alias  bool // an alias's phrase, needed only if the trigger word is misheard
}

// DefaultTrigger is the word every phrase starts with unless set otherwise
// (ADR-0004).
const DefaultTrigger = "luma"

var triggerPattern = regexp.MustCompile(`^[a-z]+$`)

// CheckTrigger reports whether word can be a trigger word: one word of
// lowercase letters.
func CheckTrigger(word string) error {
	if !triggerPattern.MatchString(word) {
		return fmt.Errorf("%q isn't one word of lowercase letters", word)
	}
	return nil
}

// Commands are the phrases phase 1 installs, built from the trigger word and
// then from each of its aliases.
func Commands(trigger string, aliases ...string) []CustomCommand {
	var cmds []CustomCommand
	for i, word := range append([]string{trigger}, aliases...) {
		alias := i > 0
		cmds = append(cmds,
			CustomCommand{Phrase: word + " dictate", Link: "vox://dictate", Alias: alias},
			CustomCommand{Phrase: word + " command", Link: "vox://command", Alias: alias},
			CustomCommand{Phrase: word + " over", Link: "vox://over", Alias: alias},
			CustomCommand{Phrase: word + " shutdown", Link: "vox://shutdown", Alias: alias},
			CustomCommand{Phrase: word + " suspend", Link: "vox://suspend", Alias: alias},
			CustomCommand{Phrase: word + " resume", Link: "vox://resume", Alias: alias},
		)
	}
	return cmds
}
