package backup_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/lumaworkshop/luma-vox/internal/backup"
)

func TestCreate(t *testing.T) {
	t.Parallel()
	state := t.TempDir()
	now := time.Date(2026, 12, 12, 21, 5, 0, 0, time.UTC)
	info := backup.Info{
		Reason: "setup",
		Vox:    backup.Vox{Version: "0.1.0", Commit: "abc1234"},
		OS:     backup.OS{Platform: "macos", Version: "27.0.1", Build: "27A1"},
		Tools:  map[string]string{"superwhisper": "3.7.0"},
	}
	files := []backup.File{{Name: "commands.plist", From: "some.domain", Export: func(path string) error {
		return os.WriteFile(path, []byte("hello"), 0o600)
	}}}
	dir, err := backup.Create(state, info, files, now)
	if err != nil || dir != filepath.Join(state, "backups", "20261212T210500Z") {
		t.Fatalf("Create = %q, %v", dir, err)
	}
	data, err := os.ReadFile(filepath.Join(dir, "backup.json")) //nolint:gosec // G304: a test's temporary folder.
	if err != nil {
		t.Fatal(err)
	}
	var got struct {
		SchemaVersion int    `json:"schema_version"`
		Created       string `json:"created"`
		Reason        string `json:"reason"`
		OS            struct{ Platform, Build string }
		Files         []struct{ Name, From, SHA256 string }
	}
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	if got.SchemaVersion != 1 || got.Created != "2026-12-12T21:05:00Z" || got.Reason != "setup" ||
		got.OS.Platform != "macos" || got.OS.Build != "27A1" {
		t.Errorf("backup.json = %s", data)
	}
	if len(got.Files) != 1 || got.Files[0].Name != "commands.plist" || got.Files[0].From != "some.domain" ||
		got.Files[0].SHA256 != "2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824" {
		t.Errorf("files = %+v", got.Files)
	}

	again, err := backup.Create(state, info, files, now)
	if err != nil || again != dir+"-2" {
		t.Errorf("a second backup in the same second = %q, %v; want %q", again, err, dir+"-2")
	}
}

func TestCreateFailsWhenExportFails(t *testing.T) {
	t.Parallel()
	files := []backup.File{{Name: "x", From: "d", Export: func(string) error { return os.ErrPermission }}}
	if _, err := backup.Create(t.TempDir(), backup.Info{}, files, time.Now()); err == nil {
		t.Error("Create with a failing export: want an error")
	}
}

func TestListReadAndVerify(t *testing.T) {
	t.Parallel()
	state := t.TempDir()
	files := []backup.File{{Name: "c.plist", From: "d", Export: func(path string) error { return os.WriteFile(path, []byte("x"), 0o600) }}}
	older := time.Date(2026, 12, 12, 20, 0, 0, 0, time.UTC)
	newer := older.Add(time.Hour)
	if _, err := backup.Create(state, backup.Info{Reason: "setup"}, files, older); err != nil {
		t.Fatal(err)
	}
	dir, err := backup.Create(state, backup.Info{Reason: "restore"}, files, newer)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(state, "backups", "not-a-backup"), 0o700); err != nil {
		t.Fatal(err)
	}
	list, err := backup.List(state)
	if err != nil || len(list) != 2 || list[0].Name != "20261212T210000Z" || list[0].Reason != "restore" || list[1].Reason != "setup" {
		t.Fatalf("List = %+v, %v", list, err)
	}
	if err := list[0].Verify(); err != nil {
		t.Errorf("Verify of an intact backup = %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "c.plist"), []byte("changed"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := list[0].Verify(); err == nil {
		t.Error("Verify of a changed file: want an error")
	}
	if none, err := backup.List(t.TempDir()); err != nil || len(none) != 0 {
		t.Errorf("List with no backups = %v, %v", none, err)
	}
}
