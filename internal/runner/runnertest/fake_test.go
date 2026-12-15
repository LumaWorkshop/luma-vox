package runnertest_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"testing"

	"github.com/lumaworkshop/luma-vox/internal/runner"
	"github.com/lumaworkshop/luma-vox/internal/runner/runnertest"
)

func TestFakeAnswersScriptedCommands(t *testing.T) {
	t.Parallel()
	var f runnertest.Fake
	f.OnOutput("defaults read com.example key", "1\n")

	res, err := f.Run(t.Context(), "defaults", "read", "com.example", "key")
	if err != nil {
		t.Fatalf("Run error = %v, want nil", err)
	}
	if got := string(res.Stdout); got != "1\n" {
		t.Errorf("Run stdout = %q, want %q", got, "1\n")
	}
}

func TestFakeRefusesUnscriptedCommands(t *testing.T) {
	t.Parallel()
	var f runnertest.Fake
	if _, err := f.Run(t.Context(), "rm", "-rf", "/"); err == nil {
		t.Error("Run(unscripted) error = nil, want an error naming the command")
	}
}

func TestFakeGivesQueuedResponsesInOrderThenRepeatsTheLast(t *testing.T) {
	t.Parallel()
	var f runnertest.Fake
	f.OnOutput("state", "off")
	f.OnOutput("state", "on")

	var got []string
	for range 3 {
		res, _ := f.Run(t.Context(), "state")
		got = append(got, string(res.Stdout))
	}
	if want := []string{"off", "on", "on"}; !slices.Equal(got, want) {
		t.Errorf("responses = %v, want %v", got, want)
	}
}

func TestFakeReturnsScriptedErrors(t *testing.T) {
	t.Parallel()
	var f runnertest.Fake
	f.On("shortcuts run x", runner.Result{}, runner.ErrTimeout)
	if _, err := f.Run(t.Context(), "shortcuts", "run", "x"); !errors.Is(err, runner.ErrTimeout) {
		t.Errorf("Run error = %v, want ErrTimeout", err)
	}
}

func TestFakeRecordsCalls(t *testing.T) {
	t.Parallel()
	var f runnertest.Fake
	f.OnOutput("a", "")
	_, _ = f.Run(t.Context(), "a")
	_, _ = f.Run(t.Context(), "b", "c")
	if got, want := f.Calls(), []string{"a", "b c"}; !slices.Equal(got, want) {
		t.Errorf("Calls() = %v, want %v", got, want)
	}
}

// commandRunner is what code that runs commands declares: the one method it
// needs, satisfied by both the real runner and the fake.
type commandRunner interface {
	Run(ctx context.Context, name string, args ...string) (runner.Result, error)
}

var (
	_ commandRunner = runner.Runner{}
	_ commandRunner = (*runnertest.Fake)(nil)
)

// enabled is the kind of function a connector has: it runs a command and
// reads the state from its output.
func enabled(ctx context.Context, r commandRunner) (bool, error) {
	res, err := r.Run(ctx, "defaults", "read", "com.example", "Enabled")
	if err != nil {
		return false, err
	}
	return string(res.Stdout) == "1\n", nil
}

func Example() {
	var f runnertest.Fake
	f.OnOutput("defaults read com.example Enabled", "1\n")

	on, err := enabled(context.Background(), &f)
	fmt.Println(on, err, f.Calls())
	// Output: true <nil> [defaults read com.example Enabled]
}
