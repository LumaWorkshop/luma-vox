package macos

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lumaworkshop/luma-vox/internal/runner"
	"github.com/lumaworkshop/luma-vox/internal/runner/runnertest"
)

func TestShortcutsInstalled(t *testing.T) {
	t.Parallel()
	fake := &runnertest.Fake{}
	fake.OnOutput("shortcuts list", "Something Else\nVox Voice Control On\n")
	got, err := NewShortcuts(fake).Installed(t.Context(), ShortcutOn, ShortcutOff)
	if err != nil || !got[ShortcutOn] || got[ShortcutOff] {
		t.Errorf("Installed = %v, %v; want only On", got, err)
	}
}

func TestShortcutsOpenSignsThenOpens(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	unsigned := filepath.Join(dir, ShortcutOff+".unsigned.shortcut")
	signed := filepath.Join(dir, ShortcutOff+".shortcut")
	sign := "shortcuts sign --mode anyone --input " + unsigned + " --output " + signed
	fake := &runnertest.Fake{}
	fake.On(sign, runner.Result{ExitCode: 1, Stderr: []byte("busy\n")}, nil) // fails once, then works
	fake.On(sign, runner.Result{}, nil)
	fake.On("open "+signed, runner.Result{}, nil)
	if err := NewShortcuts(fake).Open(t.Context(), ShortcutOff, dir); err != nil {
		t.Fatalf("Open error = %v", err)
	}
	data, _ := os.ReadFile(unsigned) //nolint:gosec // G304: test file.
	if !strings.Contains(string(data), toggleAction) || !strings.Contains(string(data), "<key>state</key><integer>0</integer>") {
		t.Errorf("the Off Shortcut doesn't set Voice Control off:\n%s", data)
	}
}

func TestShortcutsRoutineIgnoresHangsAndExitStatus(t *testing.T) {
	t.Parallel()
	fake := &runnertest.Fake{}
	fake.On("shortcuts run "+ShortcutOn, runner.Result{ExitCode: 1}, nil)
	fake.On("shortcuts run "+ShortcutOff, runner.Result{}, runner.ErrTimeout)
	r := ShortcutsRoutine{Shortcuts: NewShortcuts(fake)}
	if _, err := r.Switch(t.Context(), true); err != nil {
		t.Errorf("Switch on error = %v, want nil", err)
	}
	if _, err := r.Switch(t.Context(), false); err != nil {
		t.Errorf("Switch off error = %v, want nil", err)
	}
	missing := &runnertest.Fake{}
	missing.On("shortcuts run "+ShortcutOn, runner.Result{}, runner.ErrNotFound)
	if _, err := (ShortcutsRoutine{Shortcuts: NewShortcuts(missing)}).Switch(t.Context(), true); !errors.Is(err, runner.ErrNotFound) {
		t.Errorf("Switch without shortcuts error = %v, want ErrNotFound", err)
	}
}
