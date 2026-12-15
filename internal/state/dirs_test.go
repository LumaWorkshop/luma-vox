package state_test

import (
	"errors"
	"testing"

	"github.com/lumaworkshop/luma-vox/internal/state"
)

func TestFindDirs(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		env  map[string]string
		want state.Dirs
	}{
		{
			"defaults",
			nil,
			state.Dirs{Config: "/home/you/.config/vox", State: "/home/you/.local/state/vox", Data: "/home/you/.local/share/vox"},
		},
		{
			"XDG variables set",
			map[string]string{"XDG_CONFIG_HOME": "/cfg", "XDG_STATE_HOME": "/st", "XDG_DATA_HOME": "/data"},
			state.Dirs{Config: "/cfg/vox", State: "/st/vox", Data: "/data/vox"},
		},
		{
			"relative paths ignored",
			map[string]string{"XDG_CONFIG_HOME": "cfg", "XDG_STATE_HOME": "./st", "XDG_DATA_HOME": "data"},
			state.Dirs{Config: "/home/you/.config/vox", State: "/home/you/.local/state/vox", Data: "/home/you/.local/share/vox"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			getenv := func(k string) string { return tt.env[k] }
			home := func() (string, error) { return "/home/you", nil }
			got, err := state.FindDirs(getenv, home)
			if err != nil {
				t.Fatalf("FindDirs error = %v, want nil", err)
			}
			if got != tt.want {
				t.Errorf("FindDirs = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestFindDirsWithoutHome(t *testing.T) {
	t.Parallel()
	noHome := errors.New("no home")
	_, err := state.FindDirs(func(string) string { return "" }, func() (string, error) { return "", noHome })
	if !errors.Is(err, noHome) {
		t.Errorf("FindDirs error = %v, want %v", err, noHome)
	}
}
