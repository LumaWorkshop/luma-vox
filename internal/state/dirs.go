package state

import (
	"errors"
	"os"
	"path/filepath"
)

// Dirs is where Vox keeps its files.
type Dirs struct {
	Config string // settings, such as the phrases and the dictation guard
	State  string // what Vox needs between runs, and the lock
	Data   string // files Vox installs for itself, such as vox-helper
}

// DefaultDirs finds the directories from the environment and the home
// directory.
func DefaultDirs() (Dirs, error) {
	return FindDirs(os.Getenv, os.UserHomeDir)
}

// FindDirs finds the directories using getenv and home in place of the
// environment and the home directory, so tests can supply their own.
//
// As the XDG specification asks, a variable that is unset, empty or holds a
// relative path is ignored.
func FindDirs(getenv func(string) string, home func() (string, error)) (Dirs, error) {
	config, err := xdgDir(getenv("XDG_CONFIG_HOME"), home, ".config")
	if err != nil {
		return Dirs{}, err
	}
	st, err := xdgDir(getenv("XDG_STATE_HOME"), home, filepath.Join(".local", "state"))
	if err != nil {
		return Dirs{}, err
	}
	data, err := xdgDir(getenv("XDG_DATA_HOME"), home, filepath.Join(".local", "share"))
	if err != nil {
		return Dirs{}, err
	}
	return Dirs{Config: filepath.Join(config, "vox"), State: filepath.Join(st, "vox"), Data: filepath.Join(data, "vox")}, nil
}

func xdgDir(value string, home func() (string, error), fallback string) (string, error) {
	if filepath.IsAbs(value) {
		return value, nil
	}
	h, err := home()
	if err != nil {
		return "", err
	}
	if h == "" {
		return "", errors.New("no home directory")
	}
	return filepath.Join(h, fallback), nil
}
