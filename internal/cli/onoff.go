package cli

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/lumaworkshop/luma-vox/internal/connectors/native/macos"
	"github.com/lumaworkshop/luma-vox/internal/core"
	"github.com/lumaworkshop/luma-vox/internal/handoff"
	"github.com/lumaworkshop/luma-vox/internal/helper"
)

// enabler turns the command recognizer on and off with connector routines,
// tried in order (ADR-0041).
type enabler interface {
	SetEnabled(ctx context.Context, on bool, wait time.Duration, routines []macos.Routine) (string, error)
	ListenForStart(ctx context.Context, wait time.Duration) func() bool
}

// dictationProcess starts and quits the dictation tool's app.
type dictationProcess interface {
	Running(ctx context.Context) (bool, error)
	Launch(ctx context.Context) error
	Quit(ctx context.Context) error
}

// appWait is how long vox on and off wait for the dictation tool's app to
// start or quit, startWait for the command recognizer to announce it has
// started, and commandModeTries how many times vox on asks it for Command
// Mode.
const (
	appWait          = 10 * time.Second
	startWait        = 10 * time.Second
	commandModeTries = 3
)

// routineNames are the routines --routine can choose (ADR-0043).
var routineNames = []string{"system-settings-window", "shortcuts"}

// routines are the ways to turn the command recognizer on and off, in order,
// with their settings: system-settings-window alone, unless only is set, when
// it is that one routine alone (ADR-0041, ADR-0043).
func routines(d deps, only string) ([]macos.Routine, error) {
	switch only {
	case "", "system-settings-window":
		if d.helper == nil {
			return nil, nil
		}
		o, err := windowOptions(d)
		if err != nil {
			return nil, err
		}
		h, err := settingsWindowHelper(d)
		if err != nil {
			return nil, err
		}
		return []macos.Routine{macos.SettingsWindow{Helper: h, Options: o}}, nil
	case "shortcuts":
		if d.shortcuts == nil {
			return nil, nil
		}
		return []macos.Routine{macos.ShortcutsRoutine{Shortcuts: d.shortcuts}}, nil
	}
	return nil, &refusal{
		message: message{
			heading: "--routine isn't " + strings.Join(routineNames, " or "),
			detail:  []string{fmt.Sprintf("got %q", only)},
		},
		code: exitCouldNotRun,
	}
}

// settingsWindowHelper is the helper the system-settings-window routine
// uses: run directly when vox was started by a link, so it already has the
// Vox app's permission, and through a permission handoff otherwise
// (ADR-0049).
func settingsWindowHelper(d deps) (helperClient, error) {
	if d.openLink == nil || (d.record != nil && d.record.Source == "link") {
		return d.helper, nil
	}
	dir, err := handoffDir(d)
	if err != nil {
		return nil, err
	}
	return handoffHelper{helperClient: d.helper, open: d.openLink, dir: dir, wait: handoffWait}, nil
}

// off stops dictation, pasting its text, quits the dictation tool's app, and
// turns the command recognizer off, leaving nothing listening.
func off(ctx context.Context, d deps, a core.Await) (core.Report, error) {
	return offWith(ctx, d, a, "")
}

// onWith starts the dictation tool's app, turns the command recognizer on,
// and puts it in Command Mode; it uses only the routine named only, if set.
func onWith(ctx context.Context, d deps, a core.Await, only string) (core.Report, error) {
	if d.enabler == nil {
		return core.Report{}, notHere("vox on")
	}
	// Never leave the command recognizer with its commands switched off
	// (ADR-0044).
	details, err := resumeIfSuspended(ctx, d)
	if err != nil {
		return core.Report{}, err
	}
	if d.dictationProcess != nil {
		started, err := startApp(ctx, d, a)
		if err != nil {
			return core.Report{}, err
		}
		details = append(details, started)
	}
	rs, err := routines(d, only)
	if err != nil {
		return core.Report{}, err
	}
	rec := d.recognizer.Name()
	// A recognizer that is starting drops a request for Command Mode, so
	// wait for it to say it has started before asking.
	started := d.enabler.ListenForStart(ctx, startWait)
	used, err := d.enabler.SetEnabled(ctx, true, a.Timeout, rs)
	if err != nil {
		return core.Report{}, switchFailure(rec, true, err, details)
	}
	details = append(details, switched(rec, true, used))
	if used != "" && !started() {
		details = append(details, rec+" didn't say it had started; asking for Command Mode anyway")
	}
	confirmed := false
	for range commandModeTries {
		if confirmed, err = d.recognizer.CommandMode(ctx, a.Timeout); err != nil || confirmed {
			break
		}
	}
	if err != nil {
		return core.Report{}, err
	}
	if !confirmed {
		return core.Report{}, &core.ExplainedError{
			What: rec + " didn't confirm Command Mode",
			Why:  rec + " is on, but didn't answer; say \"Command mode\" to be sure",
			Err:  core.ErrUnverifiable,
		}
	}
	details = append(details, rec+" in Command Mode")
	// Vox can't wake it yet, so it says so rather than claim it's working
	// (ADR-0046).
	if d.commandState != nil {
		if st, err := d.commandState.Status(ctx); err == nil && st == core.StatusAsleep {
			return core.Report{Heading: "Vox on, but " + rec + ` is asleep; say "Wake up" to wake it`, Details: details}, nil
		}
	}
	return core.Report{Heading: "Vox on", Details: details}, nil
}

// offWith stops dictation, pasting its text, quits the dictation tool's app,
// and turns the command recognizer off, leaving nothing listening; it uses
// only the routine named only, if set.
func offWith(ctx context.Context, d deps, a core.Await, only string) (core.Report, error) {
	if d.enabler == nil {
		return core.Report{}, notHere("vox off")
	}
	// Never leave the command recognizer with its commands switched off
	// (ADR-0044).
	details, err := resumeIfSuspended(ctx, d)
	if err != nil {
		return core.Report{}, err
	}
	if st, err := d.dictation.Recording(ctx); err == nil && st == core.StatusOn {
		rep, err := command(ctx, d, a)
		if err != nil {
			return core.Report{}, err
		}
		details = append(details, rep.Details...)
	}
	if d.dictationProcess != nil {
		quit, err := quitApp(ctx, d)
		if err != nil {
			return core.Report{}, err
		}
		details = append(details, quit)
	}
	rs, err := routines(d, only)
	if err != nil {
		return core.Report{}, err
	}
	rec := d.recognizer.Name()
	used, err := d.enabler.SetEnabled(ctx, false, a.Timeout, rs)
	if err != nil {
		return core.Report{}, switchFailure(rec, false, err, details)
	}
	details = append(details, switched(rec, false, used), "Nothing is listening; turn Vox back on with: vox on")
	return core.Report{Heading: "Vox off", Summary: "Vox off; turn it back on with: vox on", Details: details}, nil
}

// startApp starts the dictation tool's app if it isn't running, and says
// which.
func startApp(ctx context.Context, d deps, a core.Await) (string, error) {
	name := d.dictation.Name()
	if up, err := d.dictationProcess.Running(ctx); err != nil {
		return "", err
	} else if up {
		return name + " was already running", nil
	}
	if err := d.dictationProcess.Launch(ctx); err != nil {
		return "", err
	}
	if !waitRunning(ctx, d.dictationProcess, true, max(appWait, a.Timeout)) {
		return "", &core.ExplainedError{What: name + " didn't start", Err: core.ErrSwitchFailed}
	}
	return name + " started", nil
}

// quitApp quits the dictation tool's app if it is running, and says which.
// One that won't quit is reported, not fatal: nothing records once dictation
// has stopped.
func quitApp(ctx context.Context, d deps) (string, error) {
	name := d.dictation.Name()
	if up, err := d.dictationProcess.Running(ctx); err != nil {
		return "", err
	} else if !up {
		return name + " wasn't running", nil
	}
	if err := d.dictationProcess.Quit(ctx); err != nil {
		return "", err
	}
	if !waitRunning(ctx, d.dictationProcess, false, appWait) {
		return name + " didn't quit", nil
	}
	return name + " quit", nil
}

// waitRunning reports whether the app's running state reaches want within
// limit.
func waitRunning(ctx context.Context, p dictationProcess, want bool, limit time.Duration) bool {
	end := time.Now().Add(limit)
	for {
		if up, err := p.Running(ctx); err == nil && up == want {
			return true
		}
		if time.Now().After(end) {
			return false
		}
		select {
		case <-ctx.Done():
			return false
		case <-time.After(100 * time.Millisecond):
		}
	}
}

// switched says how the command recognizer came to be on or off: by which
// routine, or that it already was.
func switched(rec string, on bool, used string) string {
	word := onOffWord(on)
	if used == "" {
		return rec + " was already " + word
	}
	return rec + " turned " + word + ", with " + used
}

// switchFailure is the message when no routine could switch the command
// recognizer: each routine's reason, what was already done, and where things
// stand. A missing permission is something to set up.
func switchFailure(rec string, on bool, err error, done []string) error {
	var fail *macos.SwitchError
	if !errors.As(err, &fail) {
		return err
	}
	var detail []string
	for _, f := range fail.Failures {
		detail = append(detail, f.Error())
	}
	detail = append(detail, done...)
	detail = append(detail, rec+" is still "+onOffWord(!on))
	r := &refusal{
		message: message{heading: rec + " wasn't turned " + onOffWord(on), detail: detail},
		code:    exitFailed,
	}
	switch {
	case errors.Is(err, helper.ErrNotAllowed):
		r.code = exitNotSetUp
		r.leadIn, r.command = "Check Vox's permissions with", "vox doctor"
	case errors.Is(err, handoff.ErrNoAnswer):
		r.code = exitNotSetUp
		r.leadIn, r.command = "Check that it's installed with", "vox doctor"
	}
	return r
}

func onOffWord(on bool) string {
	if on {
		return "on"
	}
	return "off"
}

// notHere refuses a command this platform can't do yet.
func notHere(command string) error {
	return &refusal{
		message: message{heading: command + " isn't available on this platform yet"},
		code:    exitCouldNotRun,
	}
}
