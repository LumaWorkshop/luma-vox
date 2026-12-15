package cli

import (
	"fmt"
	"io"
)

// message is anything Vox says about a run, as opposed to data it was asked
// for. It follows the output patterns (ADR-0015): a heading stating the
// outcome, an indented detail block, and either a command to run next or a
// closing line of prose. Empty slots are left out.
type message struct {
	heading string
	detail  []string
	leadIn  string // introduces command, without the colon
	command string
	prose   string // closes the message when there is no command to give
}

func (m message) render(w io.Writer) {
	fmt.Fprintln(w, m.heading)
	for _, line := range m.detail {
		fmt.Fprintln(w, "  "+line)
	}
	switch {
	case m.command != "":
		fmt.Fprintf(w, "\n%s:\n  %s\n", m.leadIn, m.command)
	case m.prose != "":
		fmt.Fprintf(w, "\n%s\n", m.prose)
	}
}

// refusal is a message that ends a run without doing what was asked.
type refusal struct {
	message
	code int

	// silent marks a refusal whose message the command has already printed,
	// so only its exit code is left to set.
	silent bool
}

func (r *refusal) Error() string { return r.heading }
