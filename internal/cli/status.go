package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/lumaworkshop/luma-vox/internal/core"
)

// commandState reads the command recognizer's state.
type commandState interface {
	Status(ctx context.Context) (core.Status, error)
}

// dictationApp reads whether the dictation tool's app is running.
type dictationApp interface {
	Running(ctx context.Context) (bool, error)
}

// statusReport is what vox status prints, as text or JSON (ADR-0009). Each
// field is read just now, or unknown (docs/design/state-sources.md).
type statusReport struct {
	Vox        part            `json:"vox"`
	Command    commandPart     `json:"command"`
	Dictation  dictationPart   `json:"dictate"`
	Background part            `json:"background"`
	Messages   []statusMessage `json:"messages"`
}

type part struct {
	Status core.Status `json:"status"`
}

type commandPart struct {
	Tool   string      `json:"tool"`
	Name   string      `json:"name"`
	Status core.Status `json:"status"`
	Mode   string      `json:"mode"`
	// CommandsSuspended is set while its own commands are switched off by
	// vox suspend (ADR-0044).
	CommandsSuspended bool `json:"commands_suspended,omitempty"`
}

type dictationPart struct {
	Tool   string      `json:"tool"`
	Name   string      `json:"name"`
	Status core.Status `json:"status"` // recording or not
	App    core.Status `json:"app"`    // whether its app is running
	Mode   string      `json:"mode"`   // the tool's own mode, such as Vox's
}

// statusMessage explains a state: why it can't be read, or what to do.
type statusMessage struct {
	Level  string `json:"level"` // error, warning or note
	Code   string `json:"code"`
	Text   string `json:"text"`
	Reason string `json:"reason,omitempty"`
	Fix    string `json:"fix,omitempty"` // a command that runs as written
}

// readStatus reads every part's state. A part that can't be read is
// unknown, with a message saying why; reading never fails the run.
func readStatus(ctx context.Context, d deps) statusReport {
	r := statusReport{
		Command:   commandPart{Tool: voiceControlTool, Name: d.recognizer.Name(), Status: core.StatusUnknown, Mode: string(core.StatusUnknown)},
		Dictation: dictationPart{Tool: "superwhisper", Name: d.dictation.Name(), App: core.StatusUnknown, Mode: string(core.StatusUnknown)},
		Messages:  []statusMessage{},
	}
	unreadable := func(code, what string, err error) {
		r.Messages = append(r.Messages, statusMessage{Level: "warning", Code: code, Text: what + " can't be read", Reason: err.Error()})
	}

	if d.commandState != nil {
		st, err := d.commandState.Status(ctx)
		if err != nil {
			unreadable("command-unreadable", r.Command.Name+"'s state", err)
		}
		r.Command.Status = st
	}
	r.Messages = append(r.Messages, statusMessage{
		Level: "note", Code: "command-mode-unreadable", Text: r.Command.Name + "'s mode can't be read",
		Reason: "Vox puts it in Command Mode each time it returns to commands, but can't read it back",
	})

	st, err := d.dictation.Recording(ctx)
	if err != nil {
		unreadable("dictation-unreadable", "whether "+r.Dictation.Name+" is recording", err)
	}
	r.Dictation.Status = st
	if d.dictationApp != nil {
		running, err := d.dictationApp.Running(ctx)
		if err != nil {
			unreadable("dictation-app-unreadable", "whether "+r.Dictation.Name+" is running", err)
		} else {
			r.Dictation.App = map[bool]core.Status{true: core.StatusOn, false: core.StatusOff}[running]
		}
	}
	if d.pasteTool != nil && r.Dictation.App == core.StatusOn {
		if mode, err := d.pasteTool.ActiveMode(ctx); err == nil && mode != "" {
			r.Dictation.Mode = mode
		}
	}

	r.Background.Status = core.StatusUnknown
	if d.appPath != nil {
		r.Background.Status = core.StatusOff
		if _, err := os.Stat(d.appPath()); err == nil {
			r.Background.Status = core.StatusOn
		}
	}

	r.Command.CommandsSuspended = isSuspended(d)
	r.Vox.Status = voxStatus(r)
	r.Messages = append(r.Messages, advice(r)...)
	return r
}

// voxStatus is Vox's own state, from its parts, read in ADR-0047's order:
// setup incomplete without the Vox app, unknown if a part can't be read, off
// if nothing is running, partly on if only some of it is, then asleep,
// suspended or on.
func voxStatus(r statusReport) core.Status {
	if r.Background.Status == core.StatusOff {
		return statusSetupIncomplete
	}
	parts := []core.Status{r.Command.Status, r.Dictation.App, r.Background.Status}
	for _, s := range parts {
		if s == core.StatusUnknown {
			return core.StatusUnknown
		}
	}
	commandOff, appOff := r.Command.Status == core.StatusOff, r.Dictation.App == core.StatusOff
	switch {
	case commandOff && appOff:
		return core.StatusOff
	case commandOff || appOff:
		return statusPartlyOn
	}
	if r.Command.CommandsSuspended && r.Command.Status == core.StatusOn {
		return statusSuspended
	}
	return r.Command.Status // on or asleep
}

// Vox's states beyond its parts' (ADR-0044, ADR-0047). Written with a space
// in place of the hyphen, except in JSON.
const (
	statusSuspended       core.Status = "suspended"
	statusPartlyOn        core.Status = "partly-on"
	statusSetupIncomplete core.Status = "setup-incomplete"
)

// shown is how a state is written outside JSON: partly-on as "partly on".
func shown(s core.Status) string { return strings.ReplaceAll(string(s), "-", " ") }

// advice says what to do about each part that is off or asleep.
func advice(r statusReport) []statusMessage {
	var m []statusMessage
	if r.Background.Status == core.StatusOff {
		m = append(m, statusMessage{Level: "error", Code: "background-missing", Text: "The Vox app isn't installed",
			Reason: "phrases reach Vox through it", Fix: "vox setup"})
	}
	switch r.Command.Status {
	case core.StatusOff:
		m = append(m, statusMessage{Level: "warning", Code: "command-off", Text: r.Command.Name + " is off",
			Reason: "turn it on in System Settings > Accessibility > Voice Control"})
	case core.StatusAsleep:
		m = append(m, statusMessage{Level: "note", Code: "command-asleep", Text: r.Command.Name + " is asleep",
			Reason: `say "wake up" to wake it`})
	}
	if r.Dictation.App == core.StatusOff {
		m = append(m, statusMessage{Level: "warning", Code: "dictation-app-off", Text: r.Dictation.Name + " isn't running",
			Fix: "open -a " + r.Dictation.Name})
	}
	return m
}

// runStatus prints every part's state, as text or, with asJSON, as JSON.
func runStatus(ctx context.Context, d deps, asJSON bool) error {
	r := readStatus(ctx, d)
	if d.record != nil {
		d.record.Outcome = "Vox is " + shown(r.Vox.Status)
	}
	if asJSON {
		enc := json.NewEncoder(d.stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(r)
	}
	writeStatus(d.stdout, r)
	return nil
}

func writeStatus(w io.Writer, r statusReport) {
	field := func(name, value string) { fmt.Fprintf(w, "  %-10s %s\n", name, value) }
	fmt.Fprintln(w, "vox")
	field("status", shown(r.Vox.Status))
	fmt.Fprintf(w, "\n%-12s %s\n", "commands", r.Command.Name)
	field("status", string(r.Command.Status))
	if r.Command.CommandsSuspended {
		field("commands", "suspended; only Vox's phrases work")
	}
	field("mode", r.Command.Mode)
	fmt.Fprintf(w, "\n%-12s %s\n", "dictate", r.Dictation.Name)
	field("status", string(r.Dictation.Status))
	field("app", string(r.Dictation.App))
	field("mode", r.Dictation.Mode)
	fmt.Fprintln(w, "\nbackground")
	field("status", string(r.Background.Status))
	for _, m := range r.Messages {
		fmt.Fprintln(w)
		msg := message{heading: m.Text}
		if m.Reason != "" {
			msg.detail = []string{m.Reason}
		}
		if m.Fix != "" {
			msg.leadIn, msg.command = "Fix it with", m.Fix
		}
		msg.render(w)
	}
}
