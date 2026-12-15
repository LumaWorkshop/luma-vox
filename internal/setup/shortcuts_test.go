package setup

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/lumaworkshop/luma-vox/internal/connectors/native/macos"
)

// fakeShortcuts is the Shortcuts app: have is what's installed, and an opened
// Shortcut is added only if the person clicks Add, which clicks says.
type fakeShortcuts struct {
	have   map[string]bool
	clicks bool
	opened []string
}

func (f *fakeShortcuts) Installed(_ context.Context, names ...string) (map[string]bool, error) {
	got := map[string]bool{}
	for _, n := range names {
		got[n] = f.have[n]
	}
	return got, nil
}

func (f *fakeShortcuts) Open(_ context.Context, name, _ string) error {
	f.opened = append(f.opened, name)
	if f.clicks {
		f.have[name] = true
	}
	return nil
}

func TestInstallShortcuts(t *testing.T) {
	t.Parallel()
	on, off := macos.ShortcutOn, macos.ShortcutOff
	tests := []struct {
		name    string
		have    map[string]bool
		clicks  bool
		dryRun  bool
		want    []string // verbs for On, then Off
		opened  []string
		notice  string
		skipped bool
	}{
		{"both there", map[string]bool{on: true, off: true}, false, false, []string{"unchanged", "unchanged"}, nil, "", false},
		{"both added", map[string]bool{}, true, false, []string{"added", "added"}, []string{on, off},
			"Click Add Shortcut in Shortcuts for each of Vox's two Shortcuts.", false},
		{"one missing", map[string]bool{on: true}, true, false, []string{"unchanged", "added"}, []string{off},
			"Click Add Shortcut in Shortcuts for Vox's Shortcut.", false},
		{"never added", map[string]bool{}, false, false, []string{"skipped", "skipped"}, []string{on, off},
			"Click Add Shortcut in Shortcuts for each of Vox's two Shortcuts.", true},
		{"dry run", map[string]bool{}, false, true, []string{"added", "added"}, nil, "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			f := &fakeShortcuts{have: tt.have, clicks: tt.clicks}
			var notices []string
			m := MacOS{Shortcuts: f, AddWait: 10 * time.Millisecond, Notify: func(s string) { notices = append(notices, s) }}
			rep := Report{DryRun: tt.dryRun}
			if err := m.installShortcuts(t.Context(), &rep); err != nil {
				t.Fatalf("installShortcuts error = %v", err)
			}
			var verbs []string
			for _, c := range rep.Changes {
				verbs = append(verbs, c.Verb)
				if c.Kind != KindShortcut {
					t.Errorf("change %+v isn't a Shortcut", c)
				}
				if (c.Verb == "skipped") != (c.Note != "") {
					t.Errorf("change %+v: a note goes with skipped, and only with it", c)
				}
			}
			if !slices.Equal(verbs, tt.want) {
				t.Errorf("verbs = %v, want %v", verbs, tt.want)
			}
			if !slices.Equal(f.opened, tt.opened) {
				t.Errorf("opened %v, want %v", f.opened, tt.opened)
			}
			if (tt.notice == "") != (len(notices) == 0) || (tt.notice != "" && notices[0] != tt.notice) {
				t.Errorf("notices = %q, want %q", notices, tt.notice)
			}
		})
	}
}
