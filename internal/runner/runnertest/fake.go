// Package runnertest provides a fake runner for tests, so code that runs
// outside commands can be tested on any machine.
//
// Code that runs commands declares the method it needs, and takes either a
// runner.Runner or a *Fake:
//
//	type commandRunner interface {
//		Run(ctx context.Context, name string, args ...string) (runner.Result, error)
//	}
//
// Responses should be outputs recorded from the real command, so a test
// exercises what the code will really be given.
package runnertest

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"github.com/lumaworkshop/luma-vox/internal/runner"
)

// Fake answers commands with scripted responses and records every command it
// was asked to run. The zero value has no responses. It is safe for concurrent
// use.
type Fake struct {
	// Fallback answers any command with no scripted response, for commands
	// whose lines can't be known in advance, such as ones naming a temporary
	// folder. Without it, such a command is an error.
	Fallback func(line string) (runner.Result, error)

	mu        sync.Mutex
	responses map[string][]response
	calls     []string
}

type response struct {
	res runner.Result
	err error
	do  func() // runs when the response is given, to act as the command would
}

// On scripts the response to a command line, written as it would be typed:
// "defaults read com.example key". Scripting the same line more than once
// queues the responses, which are given in order; the last one repeats.
func (f *Fake) On(line string, res runner.Result, err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.responses == nil {
		f.responses = map[string][]response{}
	}
	f.responses[line] = append(f.responses[line], response{res: res, err: err})
}

// OnRun scripts a command that succeeds after doing what do does, such as
// creating the files the real command would.
func (f *Fake) OnRun(line string, do func()) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.responses == nil {
		f.responses = map[string][]response{}
	}
	f.responses[line] = append(f.responses[line], response{do: do})
}

// OnOutput scripts a command that succeeds and prints stdout.
func (f *Fake) OnOutput(line, stdout string) {
	f.On(line, runner.Result{Stdout: []byte(stdout)}, nil)
}

// Run records the command and returns its scripted response. A command with no
// response is an error naming the command, so a test fails on the first
// command it didn't expect.
func (f *Fake) Run(ctx context.Context, name string, args ...string) (runner.Result, error) {
	line := strings.Join(append([]string{name}, args...), " ")
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, line)
	if err := ctx.Err(); err != nil {
		return runner.Result{}, err
	}
	queue := f.responses[line]
	if len(queue) == 0 {
		if f.Fallback != nil {
			return f.Fallback(line)
		}
		return runner.Result{}, fmt.Errorf("runnertest: no response scripted for %q", line)
	}
	r := queue[0]
	if len(queue) > 1 {
		f.responses[line] = queue[1:]
	}
	if r.do != nil {
		r.do()
	}
	return r.res, r.err
}

// Calls returns every command line run so far, in order.
func (f *Fake) Calls() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.calls...)
}
