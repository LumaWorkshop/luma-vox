package runner_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/lumaworkshop/luma-vox/internal/runner"
)

func TestRunCapturesOutputAndExitCode(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name       string
		script     string
		wantStdout string
		wantStderr string
		wantCode   int
	}{
		{"success", "echo out; echo err >&2", "out\n", "err\n", 0},
		{"non-zero exit is not an error", "echo partial; exit 3", "partial\n", "", 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			res, err := runner.Runner{}.Run(t.Context(), "sh", "-c", tt.script)
			if err != nil {
				t.Fatalf("Run(%q) error = %v, want nil", tt.script, err)
			}
			if got := string(res.Stdout); got != tt.wantStdout {
				t.Errorf("Run(%q) stdout = %q, want %q", tt.script, got, tt.wantStdout)
			}
			if got := string(res.Stderr); got != tt.wantStderr {
				t.Errorf("Run(%q) stderr = %q, want %q", tt.script, got, tt.wantStderr)
			}
			if res.ExitCode != tt.wantCode {
				t.Errorf("Run(%q) exit code = %d, want %d", tt.script, res.ExitCode, tt.wantCode)
			}
		})
	}
}

func TestRunMissingCommand(t *testing.T) {
	t.Parallel()
	_, err := runner.Runner{}.Run(t.Context(), "vox-no-such-command")
	if !errors.Is(err, runner.ErrNotFound) {
		t.Errorf("Run(missing command) error = %v, want ErrNotFound", err)
	}
}

func TestRunKillsAHungCommandAtItsDeadline(t *testing.T) {
	t.Parallel()
	start := time.Now()
	_, err := runner.Runner{Timeout: 100 * time.Millisecond}.Run(t.Context(), "sleep", "30")
	if !errors.Is(err, runner.ErrTimeout) {
		t.Errorf("Run(sleep 30) error = %v, want ErrTimeout", err)
	}
	if elapsed := time.Since(start); elapsed > 3*time.Second {
		t.Errorf("Run(sleep 30) took %s, want it killed near its 100ms deadline", elapsed)
	}
}

// A command that leaves a child holding its output open, as a hung helper can,
// must not keep Run waiting past the deadline.
func TestRunDoesNotWaitForChildrenHoldingOutput(t *testing.T) {
	t.Parallel()
	start := time.Now()
	_, err := runner.Runner{Timeout: 200 * time.Millisecond}.Run(t.Context(), "sh", "-c", "sleep 30 & sleep 30")
	if !errors.Is(err, runner.ErrTimeout) {
		t.Errorf("Run error = %v, want ErrTimeout", err)
	}
	if elapsed := time.Since(start); elapsed > 3*time.Second {
		t.Errorf("Run took %s, want it to return near its deadline", elapsed)
	}
}

func TestRunStopsWhenContextIsCanceled(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	_, err := runner.Runner{}.Run(ctx, "sleep", "30")
	if !errors.Is(err, context.Canceled) {
		t.Errorf("Run(canceled context) error = %v, want context.Canceled", err)
	}
}

func TestTimeoutErrorNamesTheCommand(t *testing.T) {
	t.Parallel()
	_, err := runner.Runner{Timeout: 50 * time.Millisecond}.Run(t.Context(), "sleep", "30")
	if err == nil || !strings.Contains(err.Error(), "sleep 30") {
		t.Errorf("Run(sleep 30) error = %v, want it to name the command", err)
	}
}
