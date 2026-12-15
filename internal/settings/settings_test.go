package settings_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lumaworkshop/luma-vox/internal/settings"
)

func write(t *testing.T, text string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, settings.FileName), []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestReadMissingFileIsEmpty(t *testing.T) {
	t.Parallel()
	f, err := settings.Read(t.TempDir())
	if err != nil {
		t.Fatalf("Read error = %v", err)
	}
	if _, ok := f.Lookup("VOX_TRIGGER"); ok {
		t.Error("a missing file set a value")
	}
}

func TestReadValues(t *testing.T) {
	t.Parallel()
	f, err := settings.Read(write(t, `
trigger = "luma"
trigger_aliases = ["uma", "looma"]
switch_timeout = 3000
paste = false
paste_restore = "off"
`))
	if err != nil {
		t.Fatalf("Read error = %v", err)
	}
	want := map[string]string{
		"VOX_TRIGGER": "luma", "VOX_TRIGGER_ALIASES": "uma,looma", "VOX_SWITCH_TIMEOUT": "3000",
		"VOX_PASTE": "off", "VOX_PASTE_RESTORE": "off",
	}
	for variable, w := range want {
		if got, ok := f.Lookup(variable); !ok || got != w {
			t.Errorf("Lookup(%s) = %q, %v; want %q", variable, got, ok, w)
		}
	}
	if src := f.Source("VOX_TRIGGER_ALIASES"); !strings.HasPrefix(src, "trigger_aliases in ") {
		t.Errorf("Source = %q", src)
	}
}

func TestReadRefusesUnknownAndWrongSettings(t *testing.T) {
	t.Parallel()
	for text, want := range map[string]string{
		`trigger_alias = ["uma"]`:  "unknown setting trigger_alias",
		`trigger_aliases = [1, 2]`: "trigger_aliases in",
		`trigger = "luma`:          "reading",
	} {
		if _, err := settings.Read(write(t, text)); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("Read(%q) error = %v, want it to mention %q", text, err, want)
		}
	}
}

func TestStarterMeansAllDefaults(t *testing.T) {
	t.Parallel()
	f, err := settings.Read(write(t, settings.Starter))
	if err != nil {
		t.Fatalf("Read(Starter) error = %v", err)
	}
	for _, variable := range settings.Keys {
		if v, ok := f.Lookup(variable); ok {
			t.Errorf("the starter file sets %s = %q; every setting should be commented out", variable, v)
		}
	}
	for key := range settings.Keys {
		if !strings.Contains(settings.Starter, "# "+key+" = ") {
			t.Errorf("the starter file doesn't mention %s", key)
		}
	}
}

func TestWriteStarterNeverOverwrites(t *testing.T) {
	t.Parallel()
	dir := write(t, `trigger = "octopus"`)
	if _, verb, err := settings.WriteStarter(dir, false); verb != "unchanged" || err != nil {
		t.Errorf("WriteStarter over a file = %q, %v; want unchanged", verb, err)
	}
	empty := t.TempDir()
	if _, verb, _ := settings.WriteStarter(empty, true); verb != "created" {
		t.Errorf("dry run = %q, want created", verb)
	}
	if _, err := os.Stat(filepath.Join(empty, settings.FileName)); !os.IsNotExist(err) {
		t.Error("a dry run wrote the file")
	}
	if _, verb, _ := settings.WriteStarter(empty, false); verb != "created" {
		t.Errorf("WriteStarter = %q, want created", verb)
	}
}
