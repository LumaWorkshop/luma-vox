package setup

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/lumaworkshop/luma-vox/internal/runner"
	"github.com/lumaworkshop/luma-vox/internal/runner/runnertest"
)

const voxPath = "/Users/you/go/bin/vox"

// newInstaller returns an installer whose fake runner acts out the build:
// osacompile creates the app, and every other build step succeeds.
func newInstaller(t *testing.T) (MacOS, *runnertest.Fake) {
	t.Helper()
	fake := &runnertest.Fake{}
	fake.Fallback = func(line string) (runner.Result, error) {
		if strings.HasPrefix(line, "osacompile -o ") {
			built := strings.Fields(line)[2]
			if err := os.MkdirAll(filepath.Join(built, "Contents"), 0o700); err != nil {
				return runner.Result{}, err
			}
			return runner.Result{}, os.WriteFile(filepath.Join(built, "Contents", "Info.plist"), []byte("<plist/>"), 0o600)
		}
		for _, ok := range []string{"plutil -replace ", "codesign ", lsregister + " -f ", "open -g vox://check"} {
			if strings.HasPrefix(line, ok) {
				return runner.Result{}, nil
			}
		}
		return runner.Result{}, fmt.Errorf("unexpected command %q", line)
	}
	return MacOS{Run: fake, AppsDir: filepath.Join(t.TempDir(), "Applications"), VoxPath: voxPath}, fake
}

// installed puts an app in place that reports version and path.
func installed(t *testing.T, m MacOS, fake *runnertest.Fake, version, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(m.AppPath(), "Contents"), 0o700); err != nil {
		t.Fatal(err)
	}
	plist := filepath.Join(m.AppPath(), "Contents", "Info.plist")
	fake.OnOutput("plutil -extract CFBundleVersion raw -o - "+plist, version+"\n")
	fake.OnOutput("plutil -extract VoxPath raw -o - "+plist, path+"\n")
}

func built(fake *runnertest.Fake) bool {
	return slices.ContainsFunc(fake.Calls(), func(c string) bool { return strings.HasPrefix(c, "osacompile") })
}

func TestInstall(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name      string
		version   string // installed app's version; "" for no app
		path      string
		wantVerb  string
		wantBuilt bool
	}{
		{"no app yet", "", "", "created", true},
		{"same version and vox", AppVersion, voxPath, "unchanged", false},
		{"older version", "0", voxPath, "updated", true},
		{"vox moved", AppVersion, "/old/vox", "updated", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			m, fake := newInstaller(t)
			if tt.version != "" {
				installed(t, m, fake, tt.version, tt.path)
			}
			rep, err := m.Install(t.Context(), Request{Trigger: "vox"})
			if err != nil {
				t.Fatalf("Install error = %v, want nil", err)
			}
			if got := rep.Changes[0].Verb; got != tt.wantVerb {
				t.Errorf("Install change = %q, want %q", got, tt.wantVerb)
			}
			if got := built(fake); got != tt.wantBuilt {
				t.Errorf("Install built the app = %v, want %v; calls %q", got, tt.wantBuilt, fake.Calls())
			}
			if _, err := os.Stat(m.AppPath()); err != nil {
				t.Errorf("no app at %s after Install: %v", m.AppPath(), err)
			}
		})
	}
}

func TestInstallBuildsTheAppWithItsVersionAndVox(t *testing.T) {
	t.Parallel()
	m, fake := newInstaller(t)
	if _, err := m.Install(t.Context(), Request{Trigger: "vox"}); err != nil {
		t.Fatalf("Install error = %v", err)
	}
	calls := strings.Join(fake.Calls(), "\n")
	for _, want := range []string{
		"plutil -replace CFBundleVersion -string " + AppVersion,
		"plutil -replace VoxPath -string " + voxPath,
		"plutil -replace LSBackgroundOnly -bool YES",
		"codesign --force --sign -",
		lsregister + " -f " + m.AppPath(),
	} {
		if !strings.Contains(calls, want) {
			t.Errorf("Install didn't run %q; calls:\n%s", want, calls)
		}
	}
	if leftovers, _ := filepath.Glob(filepath.Join(m.AppsDir, ".vox-build-*")); len(leftovers) > 0 {
		t.Errorf("Install left its build folder behind: %v", leftovers)
	}
}

func TestInstallHasTheAppAskForPermissionsNow(t *testing.T) {
	t.Parallel()
	m, fake := newInstaller(t)
	installed(t, m, fake, AppVersion, voxPath)
	rep, err := m.Install(t.Context(), Request{Trigger: "vox"})
	if err != nil {
		t.Fatalf("Install error = %v", err)
	}
	if !rep.Prompted || !slices.Contains(fake.Calls(), "open -g vox://check") {
		t.Errorf("Install didn't open vox://check; calls %q", fake.Calls())
	}
}

func TestDryRunChangesNothing(t *testing.T) {
	t.Parallel()
	m, fake := newInstaller(t)
	rep, err := m.Install(t.Context(), Request{Trigger: "vox", DryRun: true})
	if err != nil {
		t.Fatalf("Install error = %v", err)
	}
	if !rep.DryRun || rep.Changes[0].Verb != "created" {
		t.Errorf("dry run report = %+v, want a dry run that would create the app", rep)
	}
	if built(fake) || slices.Contains(fake.Calls(), "open -g vox://check") {
		t.Errorf("dry run built or opened the app; calls %q", fake.Calls())
	}
	if _, err := os.Stat(m.AppPath()); !os.IsNotExist(err) {
		t.Errorf("dry run created %s", m.AppPath())
	}
}

func TestFailedBuildLeavesTheInstalledAppAlone(t *testing.T) {
	t.Parallel()
	m, fake := newInstaller(t)
	installed(t, m, fake, "0", voxPath)
	marker := filepath.Join(m.AppPath(), "Contents", "old")
	if err := os.WriteFile(marker, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	next := fake.Fallback
	fake.Fallback = func(line string) (runner.Result, error) {
		if strings.HasPrefix(line, "codesign ") {
			return runner.Result{ExitCode: 1, Stderr: []byte("signing failed\n")}, nil
		}
		return next(line)
	}
	if _, err := m.Install(t.Context(), Request{Trigger: "vox"}); err == nil {
		t.Fatal("Install error = nil, want the signing failure")
	}
	if _, err := os.Stat(marker); err != nil {
		t.Errorf("a failed build replaced the installed app")
	}
	if leftovers, _ := filepath.Glob(filepath.Join(m.AppsDir, ".vox-build-*")); len(leftovers) > 0 {
		t.Errorf("a failed build left its folder behind: %v", leftovers)
	}
}

func TestCommandsUseTheTriggerWord(t *testing.T) {
	t.Parallel()
	got := Commands("zebra", "zebrah")
	want := []CustomCommand{
		{"zebra dictate", "vox://dictate", false}, {"zebra command", "vox://command", false}, {"zebra over", "vox://over", false},
		{"zebra shutdown", "vox://shutdown", false}, {"zebra suspend", "vox://suspend", false}, {"zebra resume", "vox://resume", false},
		{"zebrah dictate", "vox://dictate", true}, {"zebrah command", "vox://command", true}, {"zebrah over", "vox://over", true},
		{"zebrah shutdown", "vox://shutdown", true}, {"zebrah suspend", "vox://suspend", true}, {"zebrah resume", "vox://resume", true},
	}
	if !slices.Equal(got, want) {
		t.Errorf("Commands(zebra) = %v, want %v", got, want)
	}
}

func TestCheckTrigger(t *testing.T) {
	t.Parallel()
	for word, ok := range map[string]bool{"vox": true, "zebra": true, "": false, "Vox": false, "vox now": false, "v0x": false} {
		if err := CheckTrigger(word); (err == nil) != ok {
			t.Errorf("CheckTrigger(%q) error = %v, want ok %v", word, err, ok)
		}
	}
}

func TestAppleScriptString(t *testing.T) {
	t.Parallel()
	if got, want := appleScriptString(`/a "b"\c`), `"/a \"b\"\\c"`; got != want {
		t.Errorf("appleScriptString = %s, want %s", got, want)
	}
}

// The app's script and settings are fingerprinted per version, so changing
// either without bumping AppVersion fails here instead of leaving installed
// apps stale.
func TestAppVersionMatchesWhatItBuilds(t *testing.T) {
	t.Parallel()
	h := sha256.New()
	h.Write([]byte(appScript))
	h.Write(appIcon)
	h.Write(appCatalog)
	for _, s := range appSettings {
		h.Write([]byte(strings.Join(s[:], "\x00") + "\n"))
	}
	got := hex.EncodeToString(h.Sum(nil))[:16]
	fingerprints := map[string]string{
		"6": "6d3e319becebf66a",
	}
	if fingerprints[AppVersion] != got {
		t.Errorf("the app's script or settings changed (fingerprint %s) without a new AppVersion; bump AppVersion and record the fingerprint here", got)
	}
}

// fakeModes records whether it was asked to install the Vox mode.
type fakeModes struct{ dryRun *bool }

func (f fakeModes) InstallMode(_ context.Context, _ string, dryRun bool) (string, string, error) {
	*f.dryRun = dryRun
	return "/Users/you/Documents/superwhisper/modes/vox.json", "created", nil
}

func TestInstallAlsoInstallsTheHelperAndTheMode(t *testing.T) {
	t.Parallel()
	m, _ := newInstaller(t)
	var modeDryRun bool
	m.HelperDir = filepath.Join(t.TempDir(), "bin")
	m.Modes = fakeModes{&modeDryRun}
	rep, err := m.Install(t.Context(), Request{Trigger: "luma"})
	if err != nil {
		t.Fatalf("Install error = %v", err)
	}
	var paths []string
	for _, c := range rep.Changes {
		paths = append(paths, filepath.Base(c.Path))
	}
	if want := []string{"Vox.app", "vox-helper", "vox.json"}; !slices.Equal(paths, want) {
		t.Errorf("changes = %v, want %v", paths, want)
	}
}
