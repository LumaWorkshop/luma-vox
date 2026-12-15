package setup

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/lumaworkshop/luma-vox/internal/connectors/native/macos"
	"github.com/lumaworkshop/luma-vox/internal/runner"
	"github.com/lumaworkshop/luma-vox/internal/runner/runnertest"
)

type fakeRemovableModes struct{ present, active bool }

func (f *fakeRemovableModes) InstallMode(context.Context, string, bool) (string, string, error) {
	return "/modes/vox.json", "unchanged", nil
}

func (f *fakeRemovableModes) RemoveMode(_ context.Context, _ string, dryRun bool) (string, string, bool, error) {
	if !f.present {
		return "/modes/vox.json", "unchanged", false, nil
	}
	switched := f.active
	if !dryRun {
		f.present, f.active = false, false
	}
	return "/modes/vox.json", "removed", switched, nil
}

func uninstallSetup(t *testing.T) (MacOS, *fakeCommands, *runnertest.Fake) {
	t.Helper()
	apps, helpers := t.TempDir(), t.TempDir()
	if err := os.MkdirAll(filepath.Join(apps, "Vox.app", "Contents"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(helpers, "vox-helper"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	f := &fakeCommands{cmds: map[string]macos.CustomCommand{
		"Custom.1": {Key: "Custom.1", Phrases: []string{"Superwhisper"}, Type: "Shortcut"},
		"Custom.2": right("Custom.2", "luma over", "vox://over"),
		"Custom.3": right("Custom.3", "luma dictate", "vox://dictate"),
	}}
	run := &runnertest.Fake{}
	run.On(lsregister+" -u "+filepath.Join(apps, "Vox.app"), runner.Result{}, nil)
	run.On("tccutil reset All com.lumaworkshop.vox", runner.Result{}, nil)
	m := MacOS{Run: run, AppsDir: apps, HelperDir: helpers, StateDir: t.TempDir(), Commands: f,
		Modes: &fakeRemovableModes{present: true, active: true}, Now: time.Now}
	return m, f, run
}

func verbs(rep Report) string {
	var out []string
	for _, c := range rep.Changes {
		out = append(out, c.Verb+" "+filepath.Base(c.Path))
	}
	return strings.Join(out, ", ")
}

func TestUninstall(t *testing.T) {
	t.Parallel()
	m, f, run := uninstallSetup(t)
	rep, err := m.Uninstall(t.Context(), false)
	if err != nil {
		t.Fatal(err)
	}
	want := "backed up " + filepath.Base(rep.Changes[0].Path) + ", removed luma dictate, removed luma over, " +
		"updated Superwhisper's mode, from Vox's back to Default, removed vox.json, removed vox-helper, " +
		"removed Vox.app, removed the Vox app's permissions (Accessibility, called Device Control and Data Access on newer macOS, and Documents)"
	if got := verbs(rep); got != want {
		t.Errorf("Uninstall changes = %s\nwant %s", got, want)
	}
	if _, ok := f.cmds["Custom.1"]; !ok || len(f.cmds) != 1 || f.changed != 1 {
		t.Errorf("commands left %v, settings changed %d; want only the person's own, and one reload", f.cmds, f.changed)
	}
	if _, err := os.Stat(m.AppPath()); !os.IsNotExist(err) {
		t.Error("the Vox app is still there")
	}
	if calls := run.Calls(); len(calls) != 2 || !strings.HasPrefix(calls[0], "tccutil reset All com.lumaworkshop.vox") || !strings.Contains(calls[1], " -u ") {
		t.Errorf("calls = %v; want the permissions reset before the app is unregistered", calls)
	}

	again, err := m.Uninstall(t.Context(), false)
	if err != nil {
		t.Fatal(err)
	}
	if got := verbs(again); got != "unchanged Voice Control's commands: none of Vox's, unchanged vox.json, unchanged vox-helper, unchanged Vox.app" {
		t.Errorf("a second Uninstall = %s, want everything unchanged", got)
	}
}

func TestUninstallDryRunChangesNothing(t *testing.T) {
	t.Parallel()
	m, f, run := uninstallSetup(t)
	rep, err := m.Uninstall(t.Context(), true)
	if err != nil {
		t.Fatal(err)
	}
	if len(f.writes) != 0 || f.changed != 0 || len(run.Calls()) != 0 || len(f.cmds) != 3 {
		t.Errorf("a dry run changed things: writes %v, calls %v", f.writes, run.Calls())
	}
	if _, err := os.Stat(m.AppPath()); err != nil {
		t.Error("a dry run removed the Vox app")
	}
	if !strings.HasPrefix(verbs(rep), "backed up .") {
		t.Errorf("dry run = %s", verbs(rep))
	}
}

func TestUninstallGoesOnWhenThePermissionsResetFails(t *testing.T) {
	t.Parallel()
	m, _, _ := uninstallSetup(t)
	run := &runnertest.Fake{}
	run.On("tccutil reset All com.lumaworkshop.vox", runner.Result{ExitCode: 64}, nil)
	run.On(lsregister+" -u "+m.AppPath(), runner.Result{}, nil)
	m.Run = run
	rep, err := m.Uninstall(t.Context(), false)
	if err != nil {
		t.Fatalf("Uninstall error = %v, want it to finish", err)
	}
	last := rep.Changes[len(rep.Changes)-1]
	if last.Verb != "conflict" || !last.Optional || !strings.Contains(last.Note, "Privacy & Security") {
		t.Errorf("last change = %+v", last)
	}
	if _, err := os.Stat(m.AppPath()); !os.IsNotExist(err) {
		t.Error("the Vox app wasn't removed")
	}
}
