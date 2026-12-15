package helper

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/lumaworkshop/luma-vox/internal/runner"
	"github.com/lumaworkshop/luma-vox/internal/runner/runnertest"
)

func TestInstall(t *testing.T) {
	t.Parallel()
	if len(binary) == 0 {
		t.Skip("no helper built in for this platform")
	}
	dir := filepath.Join(t.TempDir(), "bin")
	for _, want := range []string{"created", "unchanged"} {
		path, verb, err := Install(dir, false)
		if err != nil || verb != want {
			t.Fatalf("Install = %q, %v; want %q", verb, err, want)
		}
		if info, err := os.Stat(path); err != nil || info.Mode().Perm()&0o100 == 0 {
			t.Fatalf("installed helper isn't executable: %v", err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "vox-helper"), []byte("old"), 0o755); err != nil { //nolint:gosec // G306: test.
		t.Fatal(err)
	}
	if _, verb, _ := Install(dir, true); verb != "updated" {
		t.Errorf("dry run over an old helper = %q, want updated", verb)
	}
	if data, _ := os.ReadFile(filepath.Join(dir, "vox-helper")); string(data) != "old" { //nolint:gosec // G304: test.
		t.Error("a dry run replaced the helper")
	}
}

func TestHelperCommands(t *testing.T) {
	t.Parallel()
	fake := &runnertest.Fake{}
	h := Helper{Run: fake, Path: "/h"}
	fake.OnOutput("/h clipboard save /f", "42\n")
	fake.OnOutput("/h clipboard set-text /t", "43\n")
	fake.OnOutput("/h clipboard restore /f 43", "restored\n")
	fake.OnOutput("/h clipboard restore /f 7", "kept\n")
	fake.OnOutput("/h accessibility", "not allowed\n")
	fake.On("/h paste", runner.Result{ExitCode: 3, Stderr: []byte("vox-helper: Accessibility isn't allowed\n")}, nil)

	if n, err := h.SaveClipboard(t.Context(), "/f"); n != 42 || err != nil {
		t.Errorf("SaveClipboard = %d, %v; want 42", n, err)
	}
	if n, err := h.SetText(t.Context(), "/t"); n != 43 || err != nil {
		t.Errorf("SetText = %d, %v; want 43", n, err)
	}
	if ok, err := h.RestoreClipboard(t.Context(), "/f", 43); !ok || err != nil {
		t.Errorf("RestoreClipboard(43) = %v, %v; want restored", ok, err)
	}
	if ok, _ := h.RestoreClipboard(t.Context(), "/f", 7); ok {
		t.Error("RestoreClipboard(7) restored, want kept")
	}
	if ok, _ := h.Accessibility(t.Context(), false); ok {
		t.Error("Accessibility = allowed, want not allowed")
	}
	if err := h.Paste(t.Context()); !errors.Is(err, ErrNotAllowed) {
		t.Errorf("Paste error = %v, want ErrNotAllowed", err)
	}
}

func TestSettingsWindowVoiceControl(t *testing.T) {
	t.Parallel()
	fake := &runnertest.Fake{}
	h := Helper{Run: fake, Path: "/h"}
	fake.OnOutput("/h settings-window voice-control on", "pressed\n")
	fake.OnOutput("/h settings-window voice-control off --on-dialog stop --on-done restore", "stopped\n")
	fake.OnOutput("/h settings-window voice-control on --quit-first", "already\n")
	fake.On("/h settings-window voice-control off", runner.Result{ExitCode: 3, Stderr: []byte("vox-helper: not allowed\n")}, nil)

	if got, err := h.SettingsWindowVoiceControl(t.Context(), true, WindowOptions{}); got != "pressed" || err != nil {
		t.Errorf("on = %q, %v; want pressed", got, err)
	}
	opts := WindowOptions{OnDialog: "stop", OnDone: "restore"}
	if got, err := h.SettingsWindowVoiceControl(t.Context(), false, opts); got != "stopped" || err != nil {
		t.Errorf("off with options = %q, %v; want stopped", got, err)
	}
	if got, err := h.SettingsWindowVoiceControl(t.Context(), true, WindowOptions{QuitFirst: true}); got != "already" || err != nil {
		t.Errorf("on, quit-first = %q, %v; want already", got, err)
	}
	if _, err := h.SettingsWindowVoiceControl(t.Context(), false, WindowOptions{}); !errors.Is(err, ErrNotAllowed) {
		t.Errorf("off without permission error = %v, want ErrNotAllowed", err)
	}
}
