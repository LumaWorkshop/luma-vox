package setup

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/lumaworkshop/luma-vox/internal/connectors/native/macos"
)

// fakeCommands is Voice Control's custom commands in memory.
type fakeCommands struct {
	cmds    map[string]macos.CustomCommand
	readErr error
	writes  []string // keys written, then deleted ("-key")
	changed int
}

func (f *fakeCommands) CustomCommands(context.Context) ([]macos.CustomCommand, error) {
	var out []macos.CustomCommand
	for _, c := range f.cmds {
		out = append(out, c)
	}
	slices.SortFunc(out, func(a, b macos.CustomCommand) int { return compare(a.Key, b.Key) })
	return out, f.readErr
}

func compare(a, b string) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}

func (f *fakeCommands) ExportCommands(_ context.Context, path string) error {
	return os.WriteFile(path, []byte("<plist/>"), 0o600)
}

func (f *fakeCommands) WriteCommand(_ context.Context, key, phrase, link string, _ time.Time) error {
	f.cmds[key] = right(key, phrase, link)
	f.writes = append(f.writes, key)
	return nil
}

func (f *fakeCommands) DeleteCommand(_ context.Context, key string) error {
	delete(f.cmds, key)
	f.writes = append(f.writes, "-"+key)
	return nil
}

func (f *fakeCommands) CommandsChanged(context.Context) error { f.changed++; return nil }

func right(key, phrase, link string) macos.CustomCommand {
	return macos.CustomCommand{Key: key, Phrases: []string{phrase}, Type: "URL", Links: []string{link},
		Scope: macos.SystemWideScope, Enabled: true}
}

func phrasesOf(rep Report) map[string]string {
	got := map[string]string{}
	for _, c := range rep.Changes {
		if c.Kind == KindPhrase {
			got[c.Path] = c.Verb
		}
	}
	return got
}

func backupsOf(t *testing.T, state string) []string {
	t.Helper()
	entries, _ := os.ReadDir(filepath.Join(state, "backups"))
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	return names
}

func TestInstallPhrases(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 12, 12, 21, 5, 0, 0, time.UTC)
	mine := macos.CustomCommand{Key: "Custom.1", Phrases: []string{"Superwhisper"}, Type: "Shortcut"}
	tests := []struct {
		name        string
		cmds        []macos.CustomCommand
		req         Request
		want        map[string]string
		wantBackup  bool
		wantChanged int
	}{
		{"none yet", []macos.CustomCommand{mine}, Request{Trigger: "luma"},
			map[string]string{"luma dictate": "added", "luma command": "added", "luma over": "added", "luma shutdown": "added", "luma suspend": "added", "luma resume": "added"}, true, 1},
		{"all in place", []macos.CustomCommand{right("Custom.2", "luma dictate", "vox://dictate"),
			right("Custom.3", "Luma Command", "vox://command"), right("Custom.4", "luma over", "vox://over"),
			right("Custom.6", "luma shutdown", "vox://shutdown"), right("Custom.7", "luma suspend", "vox://suspend"),
			right("Custom.8", "luma resume", "vox://resume")},
			Request{Trigger: "luma"},
			map[string]string{"luma dictate": "unchanged", "luma command": "unchanged", "luma over": "unchanged", "luma shutdown": "unchanged", "luma suspend": "unchanged", "luma resume": "unchanged"}, false, 0},
		{"wrong link, turned off, and doubled", []macos.CustomCommand{
			right("Custom.2", "luma dictate", "vox://command"),
			{Key: "Custom.3", Phrases: []string{"luma command"}, Type: "URL", Links: []string{"vox://command"}, Scope: macos.SystemWideScope},
			right("Custom.4", "luma over", "vox://over"), right("Custom.5", "luma over", "vox://over")},
			Request{Trigger: "luma"},
			map[string]string{"luma dictate": "updated", "luma command": "updated", "luma over": "updated", "luma shutdown": "added", "luma suspend": "added", "luma resume": "added"}, true, 1},
		{"someone else's command has the phrase", []macos.CustomCommand{
			{Key: "Custom.2", Phrases: []string{"luma dictate"}, Type: "Shortcut"}},
			Request{Trigger: "luma"},
			map[string]string{"luma dictate": "conflict", "luma command": "added", "luma over": "added", "luma shutdown": "added", "luma suspend": "added", "luma resume": "added"}, true, 1},
		{"dry run", nil, Request{Trigger: "luma", DryRun: true},
			map[string]string{"luma dictate": "added", "luma command": "added", "luma over": "added", "luma shutdown": "added", "luma suspend": "added", "luma resume": "added"}, false, 0},
		{"aliases left out", nil, Request{Trigger: "luma", Aliases: []string{"uma"}},
			map[string]string{"luma dictate": "added", "luma command": "added", "luma over": "added", "luma shutdown": "added", "luma suspend": "added", "luma resume": "added"}, true, 1},
		{"aliases included", nil, Request{Trigger: "luma", Aliases: []string{"uma"}, IncludeAliases: true},
			map[string]string{"luma dictate": "added", "luma command": "added", "luma over": "added", "luma shutdown": "added", "luma suspend": "added", "luma resume": "added",
				"uma dictate": "added", "uma command": "added", "uma over": "added", "uma shutdown": "added",
				"uma suspend": "added", "uma resume": "added"}, true, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			f := &fakeCommands{cmds: map[string]macos.CustomCommand{}}
			for _, c := range tt.cmds {
				f.cmds[c.Key] = c
			}
			state := t.TempDir()
			m := MacOS{Commands: f, StateDir: state, Now: func() time.Time { return now }}
			rep := Report{Commands: Commands(tt.req.Trigger, tt.req.Aliases...), DryRun: tt.req.DryRun}
			if err := m.installPhrases(t.Context(), tt.req, &rep); err != nil {
				t.Fatal(err)
			}
			if got := phrasesOf(rep); !mapsEqual(got, tt.want) {
				t.Errorf("phrases = %v, want %v", got, tt.want)
			}
			if got := len(backupsOf(t, state)) == 1; got != tt.wantBackup {
				t.Errorf("backed up: %v, want %v", got, tt.wantBackup)
			}
			if f.changed != tt.wantChanged {
				t.Errorf("settings changed sent %d times, want %d", f.changed, tt.wantChanged)
			}
			if _, ok := f.cmds["Custom.1"]; !ok && len(tt.cmds) > 0 && tt.cmds[0].Key == "Custom.1" {
				t.Error("setup touched a command that isn't Vox's")
			}
			if !tt.req.DryRun {
				again := Report{Commands: rep.Commands}
				if err := m.installPhrases(t.Context(), tt.req, &again); err != nil {
					t.Fatal(err)
				}
				for p, v := range phrasesOf(again) {
					if v != "unchanged" && v != "conflict" {
						t.Errorf("second run: %s %s, want nothing changed", p, v)
					}
				}
			} else if len(f.writes) > 0 {
				t.Errorf("dry run wrote %v", f.writes)
			}
		})
	}
}

func mapsEqual(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}

func TestInstallPhrasesFallsBackWhenItCantRead(t *testing.T) {
	t.Parallel()
	f := &fakeCommands{cmds: map[string]macos.CustomCommand{}, readErr: errors.New("osascript failed")}
	m := MacOS{Commands: f, StateDir: t.TempDir()}
	rep := Report{Commands: Commands("luma")}
	if err := m.installPhrases(t.Context(), Request{Trigger: "luma"}, &rep); err != nil {
		t.Fatal(err)
	}
	if !rep.ManualPhrases || rep.PhraseError != "osascript failed" || len(f.writes) > 0 {
		t.Errorf("report = %+v, writes %v", rep, f.writes)
	}
}
