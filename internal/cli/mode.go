package cli

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/lumaworkshop/luma-vox/internal/core"
)

// voiceControlTool is how vox mode names Voice Control.
const voiceControlTool = "voice-control"

// runMode puts a voice system in one of its modes, or lists them when args
// names only the system (ADR-0034).
func runMode(ctx context.Context, stderr io.Writer, d deps, timeout string, args []string) error {
	modes := d.recognizer.Modes()
	names := make([]string, len(modes))
	for i, m := range modes {
		names[i] = m.Name
	}
	if len(args) == 1 {
		fmt.Fprintf(d.stdout, "%s's modes\n", d.recognizer.Name())
		for _, m := range modes {
			row(d.stdout, m.Name, m.Description)
		}
		fmt.Fprintf(d.stdout, "\nWhich one it's in can't be read.\n")
		return nil
	}
	for _, m := range modes {
		if m.Name != args[1] {
			continue
		}
		if m.Name == "command" {
			return runSwitch(ctx, stderr, d, timeout, true, command)
		}
		return runSwitch(ctx, stderr, d, timeout, true, func(ctx context.Context, d deps, a core.Await) (core.Report, error) {
			deliver, err := deliverFor(d)
			if err != nil {
				return core.Report{}, err
			}
			return core.Mode(ctx, d.dictation, d.recognizer, a, deliver, m)
		})
	}
	return &refusal{
		message: message{
			heading: fmt.Sprintf("%s has no %s mode", d.recognizer.Name(), args[1]),
			detail:  []string{"one of " + strings.Join(names, ", ")},
			leadIn:  "Choose one with",
			command: "vox mode " + args[0] + " <" + strings.Join(names, "|") + ">",
		},
		code: exitCouldNotRun,
	}
}

// modeArgs checks vox mode's operands: a tool, then optionally a mode.
func modeArgs(s spec, args []string) error {
	usage := "vox mode <" + strings.Join(s.tools, "|") + "> [<mode>]"
	switch {
	case len(args) == 0:
		return &refusal{
			message: message{heading: "Name the tool", detail: []string{"one of " + strings.Join(s.tools, ", ")}, leadIn: "Choose one with", command: usage},
			code:    exitCouldNotRun,
		}
	case !contains(s.tools, args[0]):
		return &refusal{
			message: message{heading: "Unknown tool " + args[0], detail: []string{"one of " + strings.Join(s.tools, ", ")}, leadIn: "Choose one with", command: usage},
			code:    exitCouldNotRun,
		}
	case len(args) > 2:
		return &refusal{
			message: message{heading: "vox mode takes a tool and one mode", detail: []string{"got " + strings.Join(args, " ")}, leadIn: "Use it as", command: usage},
			code:    exitCouldNotRun,
		}
	}
	return nil
}
