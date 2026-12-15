package runner

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

// DefaultTimeout is how long a command may run when the Runner sets none.
const DefaultTimeout = 10 * time.Second

// waitDelay bounds how long Run waits for output after the command has exited
// or been killed, in case a child it started still holds the output open.
const waitDelay = time.Second

var (
	// ErrTimeout means the command was still running at its deadline and was
	// killed. It may already have taken effect: check the state it was meant
	// to change.
	ErrTimeout = errors.New("timed out")

	// ErrNotFound means the command isn't installed or isn't on the path.
	ErrNotFound = errors.New("not found")
)

// Result is what a command printed and how it exited.
type Result struct {
	Stdout   []byte
	Stderr   []byte
	ExitCode int
}

// Runner runs outside commands, each with a deadline. The zero value is ready
// to use, with DefaultTimeout.
type Runner struct {
	// Timeout is how long each command may run. Zero means DefaultTimeout.
	Timeout time.Duration
}

// Run runs name with args and waits for it to finish, for ctx to be done, or
// for the timeout, whichever comes first.
//
// A command that runs and exits non-zero is not an error: its exit code is in
// the Result, and is only a hint. Callers check the state they wanted by
// reading it. Run returns an error only when the command couldn't run
// (ErrNotFound) or didn't finish (ErrTimeout, or ctx's error).
func (r Runner) Run(ctx context.Context, name string, args ...string) (Result, error) {
	timeout := r.Timeout
	if timeout == 0 {
		timeout = DefaultTimeout
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	var stdout, stderr bytes.Buffer
	// Running the command it is given is the runner's whole job. Callers pass
	// fixed command names and never build them from user input.
	cmd := exec.CommandContext(ctx, name, args...) //nolint:gosec // G204: see above.
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	cmd.WaitDelay = waitDelay
	killGroupOnCancel(cmd)

	err := cmd.Run()
	res := Result{Stdout: stdout.Bytes(), Stderr: stderr.Bytes()}
	if cmd.ProcessState != nil {
		res.ExitCode = cmd.ProcessState.ExitCode()
	}

	line := strings.Join(append([]string{name}, args...), " ")
	switch {
	case errors.Is(err, exec.ErrNotFound):
		return res, fmt.Errorf("%s: %w", name, ErrNotFound)
	case errors.Is(ctx.Err(), context.DeadlineExceeded):
		return res, fmt.Errorf("%s after %s: %w", line, timeout, ErrTimeout)
	case ctx.Err() != nil:
		return res, fmt.Errorf("%s: %w", line, ctx.Err())
	}
	var exitErr *exec.ExitError
	if err != nil && !errors.As(err, &exitErr) {
		return res, fmt.Errorf("%s: %w", line, err)
	}
	return res, nil
}
