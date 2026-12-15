package cli

import (
	"fmt"
	"io"
	"strings"

	"github.com/lumaworkshop/luma-vox/internal/setup"
)

// tagline is the README's opening line, word for word, as the style guide
// asks.
const tagline = `Switch your voice-control systems with spoken commands — from Talon, to the
operating system's own voice control, to dictation and back — without
touching anything.`

const projectURL = "https://github.com/LumaWorkshop/luma-vox"

// column is where descriptions start in every help page, so prose shares one
// left edge. It fits the longest left-hand entry, --switch-timeout <ms>.
const column = 28

// row prints a left-hand entry and its description, keeping at least two
// spaces between them.
func row(w io.Writer, left, right string) {
	fmt.Fprintf(w, "  %-*s  %s\n", column-4, left, right)
}

func (s spec) usage() string {
	if s.args == "" {
		return s.name
	}
	return s.name + " " + s.args
}

// writeTopHelp prints what bare vox, vox help and vox --help print.
func writeTopHelp(w io.Writer) {
	fmt.Fprintf(w, "%s\n\nUSAGE\n  vox <command> [args]\n", tagline)
	for _, g := range []group{groupCore, groupOnOff, groupText, groupGettingStarted} {
		fmt.Fprintf(w, "\n%s\n", groupTitles[g])
		for _, s := range specs {
			if s.group == g {
				row(w, s.usage(), s.short)
			}
		}
		if g == groupGettingStarted {
			row(w, "help <command>", "Show help for a command")
		}
	}
	fmt.Fprint(w, "\nFLAGS\n")
	row(w, "-h, --help", "Show help for command")
	row(w, "--version", "Show version")
	fmt.Fprint(w, `
EXAMPLES
  $ vox setup
  $ vox on
  $ vox dictate
  $ vox command
  $ vox status

LEARN MORE
  Use vox <command> --help for more about a command.
  `+projectURL+"\n")
}

// writeCommandHelp prints what vox <command> --help and vox help <command>
// print.
func writeCommandHelp(w io.Writer, s spec) {
	fmt.Fprintf(w, "%s\n\nUSAGE\n  vox %s\n", s.long, s.usage())
	if len(s.tools) > 0 {
		title := "TOOLS"
		if s.choice != "" {
			title = strings.ToUpper(s.choice) + "S"
		}
		fmt.Fprintf(w, "\n%s\n", title)
		for _, t := range s.tools {
			row(w, t, toolDescriptions[t])
		}
	}
	fmt.Fprint(w, "\nFLAGS\n")
	if s.isSwitch {
		row(w, "--"+switchTimeoutFlag+" <ms>", "How long to wait to see the switch")
	}
	if s.verbose {
		row(w, verboseFlagHelp[0], verboseFlagHelp[1])
	}
	for _, f := range s.flags {
		row(w, f[0], f[1])
	}
	row(w, "-h, --help", "Show this")
	fmt.Fprint(w, "\nNOTES\n")
	if s.spoken != "" {
		fmt.Fprintf(w, "  Spoken to the command recognizer as %q, with the default trigger word.\n",
			setup.DefaultTrigger+" "+s.spoken)
	}
	for _, a := range s.aliases {
		fmt.Fprintf(w, "  Also run as vox %s, and spoken as %q.\n", a, setup.DefaultTrigger+" "+a)
	}
	if s.isSwitch {
		fmt.Fprintf(w, "  %s\n", switchNote)
	}
	for _, n := range s.notes {
		fmt.Fprintf(w, "  %s\n", n)
	}
	if !s.built() {
		fmt.Fprintf(w, "  Not built yet; planned for phase %d of the MVP roadmap.\n", s.phase)
	}
	fmt.Fprintf(w, "\nEXIT CODES\n  %s\n", exitLine(s.exitCodes()))
}

var toolDescriptions = map[string]string{
	"voice-control": "Apple Voice Control",
	"command":       "Speech is acted on as commands",
	"dictate":       "Speech is typed as text",
	"talon":         "Talon",
	"superwhisper":  "Superwhisper, for dictation",
}

// built reports whether the command does its job yet.
func (s spec) built() bool { return len(s.codes) > 0 }

// exitCodes lists the exit codes a command can return today. Help states them,
// so they must match what the command actually does.
func (s spec) exitCodes() []int {
	if !s.built() {
		return []int{exitCouldNotRun}
	}
	return s.codes
}

func exitLine(codes []int) string {
	parts := make([]string, 0, len(codes))
	for _, c := range codes {
		parts = append(parts, fmt.Sprintf("%d %s", c, exitLabels[c]))
	}
	return strings.Join(parts, "   ")
}
