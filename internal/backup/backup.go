// Package backup saves another program's settings before Vox changes them,
// each in a folder of its own with a backup.json describing it (ADR-0038).
package backup

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"
	"slices"
	"strings"
	"time"

	"github.com/lumaworkshop/luma-vox/internal/version"
)

// SchemaVersion is the version of backup.json's format.
const SchemaVersion = 1

// File is one file to save: its name in the backup, the settings it comes
// from, and how to write it to a path.
type File struct {
	Name   string
	From   string
	Export func(path string) error
}

// Info is what backup.json records besides the files.
type Info struct {
	Reason string            `json:"reason"` // what made the backup, such as setup
	Vox    Vox               `json:"vox"`
	OS     OS                `json:"os"`
	Tools  map[string]string `json:"tools"` // each tool's version that bears on the files
}

// Vox is the version of Vox that made a backup.
type Vox struct {
	Version string `json:"version"`
	Commit  string `json:"commit"`
}

// OS is the operating system a backup was made on.
type OS struct {
	Platform string `json:"platform"` // macos, windows or linux
	Version  string `json:"version"`
	Build    string `json:"build"`
}

type manifest struct {
	SchemaVersion int    `json:"schema_version"`
	Created       string `json:"created"`
	Info
	Files []manifestFile `json:"files"`
}

type manifestFile = Saved

// Create saves files in a new folder in stateDir's backups folder, named for
// now in UTC to the second, and returns its path. If the name is taken, it
// adds -2, -3 and so on, so two backups never share a folder.
func Create(stateDir string, info Info, files []File, now time.Time) (string, error) {
	root := filepath.Join(stateDir, "backups")
	if err := os.MkdirAll(root, 0o700); err != nil {
		return "", err
	}
	name := now.UTC().Format("20060102T150405Z")
	dir := ""
	for n := 1; dir == ""; n++ {
		try := filepath.Join(root, name)
		if n > 1 {
			try = fmt.Sprintf("%s-%d", try, n)
		}
		switch err := os.Mkdir(try, 0o700); {
		case err == nil:
			dir = try
		case !errors.Is(err, os.ErrExist):
			return "", err
		}
	}
	m := manifest{SchemaVersion: SchemaVersion, Created: now.UTC().Format(time.RFC3339), Info: info, Files: []manifestFile{}}
	if m.Tools == nil {
		m.Tools = map[string]string{}
	}
	for _, f := range files {
		path := filepath.Join(dir, f.Name)
		if err := f.Export(path); err != nil {
			return dir, fmt.Errorf("backing up %s: %w", f.From, err)
		}
		data, err := os.ReadFile(path) //nolint:gosec // G304: the file just exported into the backup.
		if err != nil {
			return dir, err
		}
		sum := sha256.Sum256(data)
		m.Files = append(m.Files, manifestFile{Name: f.Name, From: f.From, SHA256: hex.EncodeToString(sum[:])})
	}
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return dir, err
	}
	return dir, os.WriteFile(filepath.Join(dir, "backup.json"), append(data, '\n'), 0o600)
}

// VoxBuild is this vox's version and the commit it was built from, as the Go
// toolchain recorded it.
func VoxBuild() Vox {
	v := Vox{Version: version.Number}
	if bi, ok := debug.ReadBuildInfo(); ok {
		for _, s := range bi.Settings {
			if s.Key == "vcs.revision" && len(s.Value) >= 7 {
				v.Commit = s.Value[:7]
			}
		}
	}
	return v
}

// Backup is one backup, as its backup.json describes it.
type Backup struct {
	Name    string // the folder's name, such as 20261212T211429Z
	Dir     string
	Created time.Time
	Info
	Files []Saved
}

// Saved is one file saved in a backup.
type Saved struct {
	Name   string `json:"name"`
	From   string `json:"from"`
	SHA256 string `json:"sha256"`
}

// List returns the backups in stateDir's backups folder, newest first,
// skipping any folder without a readable backup.json.
func List(stateDir string) ([]Backup, error) {
	entries, err := os.ReadDir(filepath.Join(stateDir, "backups"))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []Backup
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		if b, err := Read(filepath.Join(stateDir, "backups", e.Name())); err == nil {
			out = append(out, b)
		}
	}
	slices.SortFunc(out, func(a, b Backup) int {
		if c := b.Created.Compare(a.Created); c != 0 {
			return c
		}
		return strings.Compare(b.Name, a.Name)
	})
	return out, nil
}

// Read reads the backup in dir.
func Read(dir string) (Backup, error) {
	data, err := os.ReadFile(filepath.Join(dir, "backup.json")) //nolint:gosec // G304: a backup Vox made.
	if err != nil {
		return Backup{}, err
	}
	var m struct {
		SchemaVersion int    `json:"schema_version"`
		Created       string `json:"created"`
		Info
		Files []Saved `json:"files"`
	}
	if err := json.Unmarshal(data, &m); err != nil {
		return Backup{}, fmt.Errorf("reading %s: %w", filepath.Join(dir, "backup.json"), err)
	}
	if m.SchemaVersion < 1 || m.SchemaVersion > SchemaVersion {
		return Backup{}, fmt.Errorf("backup.json's schema_version is %d; this Vox reads up to %d", m.SchemaVersion, SchemaVersion)
	}
	created, err := time.Parse(time.RFC3339, m.Created)
	if err != nil {
		return Backup{}, fmt.Errorf("backup.json's created: %w", err)
	}
	return Backup{Name: filepath.Base(dir), Dir: dir, Created: created, Info: m.Info, Files: m.Files}, nil
}

// Verify checks each file in b against its checksum.
func (b Backup) Verify() error {
	for _, f := range b.Files {
		data, err := os.ReadFile(filepath.Join(b.Dir, f.Name)) //nolint:gosec // G304: a file in a backup Vox made.
		if err != nil {
			return fmt.Errorf("%s is missing: %w", f.Name, err)
		}
		sum := sha256.Sum256(data)
		if hex.EncodeToString(sum[:]) != f.SHA256 {
			return fmt.Errorf("%s doesn't match its checksum in backup.json", f.Name)
		}
	}
	return nil
}
