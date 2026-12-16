package cli

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"path/filepath"
	"slices"
	"time"

	"github.com/lumaworkshop/luma-vox/internal/handoff"
	"github.com/lumaworkshop/luma-vox/internal/helper"
)

// settingsWindowHost is the link a permission handoff opens for the
// system-settings-window step (ADR-0049). It isn't a phrase, so it isn't in
// linkCommands: it runs only with a handoff ticket.
const settingsWindowHost = "settings-window"

// handoffDir is where handoff tickets and results are kept.
func handoffDir(d deps) (string, error) {
	dir, err := d.stateDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "handoff"), nil
}

// settingsWindowURL is the link for switching Voice Control on or off with
// options o, carrying ticket.
func settingsWindowURL(on bool, o helper.WindowOptions, ticket string) string {
	q := url.Values{}
	q.Set("on", map[bool]string{true: "1", false: "0"}[on])
	for _, ws := range windowSettings {
		if v := ws.get(o); v != "" {
			q.Set(ws.param, v)
		}
	}
	if o.QuitFirst {
		q.Set("quit-first", "1")
	}
	q.Set("ticket", ticket)
	return (&url.URL{Scheme: "vox", Host: settingsWindowHost, RawQuery: q.Encode()}).String()
}

// parseSettingsWindowQuery reads a settings-window link's parameters,
// refusing any it doesn't know or any value its setting doesn't take.
func parseSettingsWindowQuery(q url.Values) (bool, helper.WindowOptions, error) {
	var o helper.WindowOptions
	known := map[string]bool{"on": true, "quit-first": true, "ticket": true}
	for _, ws := range windowSettings {
		known[ws.param] = true
		if v := q.Get(ws.param); v != "" {
			if !slices.Contains(ws.values, v) {
				return false, o, fmt.Errorf("%s can't be %q", ws.param, v)
			}
			ws.set(&o, v)
		}
	}
	for k := range q {
		if !known[k] {
			return false, o, fmt.Errorf("unknown parameter %q", k)
		}
	}
	on := q.Get("on")
	if on != "1" && on != "0" {
		return false, o, fmt.Errorf("on can't be %q", on)
	}
	switch q.Get("quit-first") {
	case "1":
		o.QuitFirst = true
	case "":
	default:
		return false, o, fmt.Errorf("quit-first can't be %q", q.Get("quit-first"))
	}
	return on == "1", o, nil
}

// runSettingsWindowLink runs a permission handoff's system-settings-window
// step inside the Vox app and writes its result for the command that asked.
// It takes no lock: that command holds it while it waits.
func runSettingsWindowLink(ctx context.Context, d deps, u *url.URL) error {
	refuse := func(why string) error {
		return &refusal{
			message: message{heading: "Not a link Vox runs", detail: []string{why}},
			code:    exitCouldNotRun,
		}
	}
	dir, err := handoffDir(d)
	if err != nil {
		return err
	}
	q := u.Query()
	ticket := q.Get("ticket")
	if err := handoff.Redeem(dir, ticket, time.Now()); err != nil {
		return refuse("its handoff ticket isn't valid")
	}
	on, o, err := parseSettingsWindowQuery(q)
	if err != nil {
		_ = handoff.WriteResult(dir, ticket, handoff.Result{Error: "the handoff link was refused: " + err.Error()})
		return refuse(err.Error())
	}
	if d.helper == nil {
		err := notHere("vox on")
		_ = handoff.WriteResult(dir, ticket, handoff.Result{Error: err.Error()})
		return err
	}
	out, err := d.helper.SettingsWindowVoiceControl(ctx, on, o)
	r := handoff.Result{Output: out}
	if err != nil {
		r.Error, r.NotAllowed = err.Error(), errors.Is(err, helper.ErrNotAllowed)
	}
	if werr := handoff.WriteResult(dir, ticket, r); werr != nil {
		return werr
	}
	if d.record != nil {
		d.record.Command = "vox link vox://" + settingsWindowHost // the ticket is spent; keep it out of the log
		d.record.Outcome = "Voice Control's switch: " + out
	}
	return err
}

// handoffWait is how long a permission handoff waits for its result: the
// helper's own time limit, plus time for the Vox app to start.
const handoffWait = helperTimeout + 5*time.Second

// handoffHelper is vox-helper with its System Settings step made through a
// permission handoff, so the step has the Vox app's permission rather than
// the terminal's (ADR-0049). Its other steps run directly.
type handoffHelper struct {
	helperClient
	open func(ctx context.Context, link string) error
	dir  string
	wait time.Duration
}

// SettingsWindowVoiceControl hands the step to the Vox app with a new
// handoff ticket, and returns what the step said, as if run here.
func (h handoffHelper) SettingsWindowVoiceControl(ctx context.Context, on bool, o helper.WindowOptions) (string, error) {
	ticket, err := handoff.New(h.dir, time.Now())
	if err != nil {
		return "", fmt.Errorf("making a handoff ticket: %w", err)
	}
	if err := h.open(ctx, settingsWindowURL(on, o, ticket)); err != nil {
		return "", fmt.Errorf("opening the Vox app: %w", err)
	}
	r, err := handoff.Await(ctx, h.dir, ticket, h.wait)
	if errors.Is(err, handoff.ErrNoAnswer) {
		return "", noAnswerError{h.wait}
	}
	if err != nil {
		return "", err
	}
	if r.Error != "" {
		return "", handedBackError{r.Error, r.NotAllowed}
	}
	return r.Output, nil
}

// noAnswerError is a permission handoff the Vox app didn't answer in time.
type noAnswerError struct{ wait time.Duration }

func (e noAnswerError) Error() string      { return "the Vox app didn't answer within " + e.wait.String() }
func (noAnswerError) Is(target error) bool { return target == handoff.ErrNoAnswer }

// handedBackError is a failure the step met inside the Vox app, worded as it was
// there, and still a helper.ErrNotAllowed when it was one.
type handedBackError struct {
	msg        string
	notAllowed bool
}

func (e handedBackError) Error() string        { return e.msg }
func (e handedBackError) Is(target error) bool { return e.notAllowed && target == helper.ErrNotAllowed }
