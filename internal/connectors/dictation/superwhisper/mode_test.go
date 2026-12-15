package superwhisper

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"testing"

	"github.com/lumaworkshop/luma-vox/internal/runner/runnertest"
)

// newModeTest returns a connector whose app folder holds a Default mode with
// a custom voice model and instructions, and a state folder.
func newModeTest(t *testing.T) (*Connector, string, string) {
	t.Helper()
	base := t.TempDir()
	modes := filepath.Join(base, "superwhisper", "modes")
	if err := os.MkdirAll(modes, 0o700); err != nil {
		t.Fatal(err)
	}
	writeDefault(t, modes, "model-a")
	fake := &runnertest.Fake{}
	fake.OnOutput("defaults read com.superduper.superwhisper appFolderDirectory", base+"\n")
	fake.OnOutput("defaults read /Applications/superwhisper.app/Contents/Info CFBundleShortVersionString", "3.7.0\n")
	return New(fake), modes, t.TempDir()
}

func writeDefault(t *testing.T, modes, voiceModel string) {
	t.Helper()
	def := map[string]any{"key": "default", "name": "Default", "voiceModelID": voiceModel, "language": "en",
		"prompt": "my own instructions", "activationApps": []any{"Terminal"}}
	data, _ := json.Marshal(def)
	if err := os.WriteFile(filepath.Join(modes, "default.json"), data, 0o600); err != nil {
		t.Fatal(err)
	}
}

func readMode(t *testing.T, path string) map[string]any {
	t.Helper()
	m, err := readJSON(path)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func TestInstallModeCreatesItFromTheDefaultMode(t *testing.T) {
	t.Parallel()
	c, modes, state := newModeTest(t)
	path, verb, err := c.InstallMode(t.Context(), state, false)
	if err != nil || verb != "created" || path != filepath.Join(modes, "vox.json") {
		t.Fatalf("InstallMode = %q, %q, %v", path, verb, err)
	}
	m := readMode(t, path)
	checks := map[string]any{"key": "vox", "name": "Vox", "autoPaste": false, "voiceModelID": "model-a", "language": "en", "prompt": ""}
	for k, want := range checks {
		if m[k] != want {
			t.Errorf("mode %s = %v, want %v", k, m[k], want)
		}
	}
	if apps, _ := m["activationApps"].([]any); len(apps) != 0 {
		t.Errorf("mode activationApps = %v, want none", apps)
	}
	if def := readMode(t, filepath.Join(modes, "default.json")); def["prompt"] != "my own instructions" {
		t.Error("InstallMode changed the Default mode")
	}
	rec := readRecords(state)["vox"]
	if rec.TemplateVersion != ModeTemplateVersion || rec.SuperwhisperVersion != "3.7.0" || rec.Fingerprint == "" {
		t.Errorf("record = %+v", rec)
	}
}

func TestInstallModeRebuildsOnlyWhenSomethingChanged(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		change func(t *testing.T, modes string)
		want   string
	}{
		{"nothing", func(*testing.T, string) {}, "unchanged"},
		{"rewritten by Superwhisper in its own format", func(t *testing.T, modes string) {
			t.Helper()
			for _, name := range []string{"vox.json", "default.json"} {
				m := readMode(t, filepath.Join(modes, name))
				data, _ := json.Marshal(m) // compact, unlike how Vox writes it
				if err := os.WriteFile(filepath.Join(modes, name), data, 0o600); err != nil {
					t.Fatal(err)
				}
			}
		}, "unchanged"},
		{"edited in Superwhisper", func(t *testing.T, modes string) {
			t.Helper()
			if err := os.WriteFile(filepath.Join(modes, "vox.json"), []byte(`{"key":"vox","autoPaste":true}`), 0o600); err != nil {
				t.Fatal(err)
			}
		}, "updated"},
		{"Default mode's voice model changed", func(t *testing.T, modes string) {
			t.Helper()
			writeDefault(t, modes, "model-b")
		}, "updated"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			c, modes, state := newModeTest(t)
			if _, _, err := c.InstallMode(t.Context(), state, false); err != nil {
				t.Fatal(err)
			}
			tt.change(t, modes)
			if _, verb, err := c.InstallMode(t.Context(), state, false); verb != tt.want || err != nil {
				t.Errorf("InstallMode after %s = %q, %v; want %q", tt.name, verb, err, tt.want)
			}
		})
	}
}

func TestInstallModeRebuildsForANewSuperwhisper(t *testing.T) {
	t.Parallel()
	c, modes, state := newModeTest(t)
	if _, _, err := c.InstallMode(t.Context(), state, false); err != nil {
		t.Fatal(err)
	}
	fake := &runnertest.Fake{}
	fake.OnOutput("defaults read com.superduper.superwhisper appFolderDirectory", filepath.Dir(filepath.Dir(modes))+"\n")
	fake.OnOutput("defaults read /Applications/superwhisper.app/Contents/Info CFBundleShortVersionString", "3.8.0\n")
	if _, verb, _ := New(fake).InstallMode(t.Context(), state, false); verb != "updated" {
		t.Errorf("InstallMode for Superwhisper 3.8.0 = %q, want updated", verb)
	}
}

func TestInstallModeDryRunChangesNothing(t *testing.T) {
	t.Parallel()
	c, modes, state := newModeTest(t)
	if _, verb, err := c.InstallMode(t.Context(), state, true); verb != "created" || err != nil {
		t.Fatalf("dry run = %q, %v", verb, err)
	}
	if _, err := os.Stat(filepath.Join(modes, "vox.json")); !os.IsNotExist(err) {
		t.Error("a dry run wrote the mode")
	}
	if len(readRecords(state)) != 0 {
		t.Error("a dry run wrote a record")
	}
}

// The template is fingerprinted per version, so changing it without bumping
// ModeTemplateVersion fails here instead of leaving installed modes stale.
func TestModeTemplateVersionMatchesTheOverlay(t *testing.T) {
	t.Parallel()
	keys := make([]string, 0, len(modeOverlay))
	for k := range modeOverlay {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	h := sha256.New()
	for _, k := range keys {
		v, _ := json.Marshal(modeOverlay[k])
		h.Write([]byte(k + "=" + string(v) + "\n"))
	}
	for _, k := range baseFields {
		h.Write([]byte("base:" + k + "\n"))
	}
	got := hex.EncodeToString(h.Sum(nil))[:16]
	fingerprints := map[string]string{"1": "ea2c40ed572ae40b"}
	if fingerprints[ModeTemplateVersion] != got {
		t.Errorf("the Vox mode template changed (fingerprint %s) without a new ModeTemplateVersion; bump it and record the fingerprint here", got)
	}
}
