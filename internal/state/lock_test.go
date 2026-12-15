//go:build unix

package state_test

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/lumaworkshop/luma-vox/internal/state"
)

// release releases l when the test ends, failing the test if it can't.
func release(t *testing.T, l *state.Lock) {
	t.Helper()
	t.Cleanup(func() {
		if err := l.Release(); err != nil {
			t.Errorf("Release error = %v, want nil", err)
		}
	})
}

func TestSecondSwitchIsBusy(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(t.TempDir(), "vox")
	first, err := state.Acquire(dir)
	if err != nil {
		t.Fatalf("first Acquire error = %v, want nil", err)
	}
	release(t, first)

	if _, err := state.Acquire(dir); !errors.Is(err, state.ErrBusy) {
		t.Errorf("second Acquire error = %v, want ErrBusy", err)
	}
}

func TestReleaseLetsTheNextSwitchRun(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	first, err := state.Acquire(dir)
	if err != nil {
		t.Fatalf("first Acquire error = %v, want nil", err)
	}
	if err := first.Release(); err != nil {
		t.Fatalf("Release error = %v, want nil", err)
	}
	if err := first.Release(); err != nil {
		t.Errorf("second Release error = %v, want nil", err)
	}
	next, err := state.Acquire(dir)
	if err != nil {
		t.Fatalf("Acquire after Release error = %v, want nil", err)
	}
	release(t, next)
}

// A Vox that crashes while holding the lock must not leave the next one busy.
// A helper process takes the lock and exits without releasing it.
func TestCrashReleasesTheLock(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestHelperHoldsLockAndExits$") //nolint:gosec // G204: re-runs this test binary.
	cmd.Env = append(os.Environ(), "VOX_TEST_LOCK_DIR="+dir)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("helper failed: %v\n%s", err, out)
	}
	l, err := state.Acquire(dir)
	if err != nil {
		t.Fatalf("Acquire after the holder exited error = %v, want nil", err)
	}
	release(t, l)
}

func TestHelperHoldsLockAndExits(t *testing.T) {
	t.Parallel()
	dir := os.Getenv("VOX_TEST_LOCK_DIR")
	if dir == "" {
		t.Skip("helper for TestCrashReleasesTheLock")
	}
	if _, err := state.Acquire(dir); err != nil {
		t.Fatalf("helper Acquire error = %v", err)
	}
	os.Exit(0) // exit holding the lock, as a crash would
}

func TestAcquireCreatesThePrivateStateDir(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(t.TempDir(), "state", "vox")
	l, err := state.Acquire(dir)
	if err != nil {
		t.Fatalf("Acquire error = %v, want nil", err)
	}
	release(t, l)
	info, err := os.Stat(dir)
	if err != nil {
		t.Fatalf("state dir not created: %v", err)
	}
	if perm := info.Mode().Perm(); perm != 0o700 {
		t.Errorf("state dir permissions = %o, want 700", perm)
	}
}
