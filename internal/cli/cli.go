package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/lumaworkshop/luma-vox/internal/core"
	"github.com/lumaworkshop/luma-vox/internal/logging"
	"github.com/lumaworkshop/luma-vox/internal/state"
)

// Run runs vox with args (without the program name), writing data to stdout
// and messages to stderr, and returns the exit code.
func Run(args []string, stdout, stderr io.Writer, version string) int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	return run(ctx, args, stdout, stderr, version, realDeps())
}

func run(ctx context.Context, args []string, stdout, stderr io.Writer, version string, d deps) int {
	start := time.Now()
	rec := &logging.Run{Command: strings.Join(append([]string{"vox"}, args...), " "), Source: sourceOf(args, d)}
	d.record = rec
	d.stdout = stdout

	root := newRoot(ctx, stdout, stderr, version, d)
	root.SetArgs(args)
	root.SetOut(stdout)
	root.SetErr(stderr)

	code := exitDone
	if err := root.Execute(); err != nil {
		m := messageFor(err)
		if r := (*refusal)(nil); !errors.As(err, &r) || !r.silent {
			m.render(stderr)
		}
		code = exitCode(err)
		rec.Outcome, rec.Details = m.heading, m.detail
	}
	rec.Exit, rec.Duration = code, time.Since(start)
	if dir, err := d.stateDir(); err == nil && !rec.Skip {
		_ = logging.Write(ctx, dir, *rec) // the log never changes how a run ends (ADR-0025)
	}
	return code
}

// sourceOf says how vox was started: by the Vox app for a link, by a person
// at a terminal, or by another program such as an agent or a script.
func sourceOf(args []string, d deps) string {
	switch {
	case len(args) > 0 && args[0] == "link":
		return "link"
	case d.interactive():
		return "terminal"
	default:
		return "program"
	}
}

// messageFor puts a failure into words for a person.
func messageFor(err error) message {
	var r *refusal
	var p *core.ExplainedError
	switch {
	case errors.As(err, &r):
		return r.message
	case errors.As(err, &p):
		m := message{heading: p.What, prose: p.Next}
		if p.Why != "" {
			m.detail = []string{p.Why}
		}
		return m
	case errors.Is(err, state.ErrBusy):
		return message{heading: "Another switch is in progress", prose: "Try again in a moment."}
	default:
		return message{heading: err.Error()}
	}
}

// newRoot builds a fresh command tree. Commands are built per call rather than
// held in package variables, so each test gets its own (ADR-0018).
func newRoot(ctx context.Context, stdout, stderr io.Writer, version string, d deps) *cobra.Command {
	var showVersion bool
	root := &cobra.Command{
		Use:           "vox",
		SilenceErrors: true,
		SilenceUsage:  true,
		Args: func(c *cobra.Command, args []string) error {
			if len(args) > 0 {
				return unknownCommand(args[0], c)
			}
			return nil
		},
		RunE: func(_ *cobra.Command, _ []string) error {
			if showVersion {
				fmt.Fprintln(stdout, "vox", version)
				return nil
			}
			writeTopHelp(stdout)
			return nil
		},
	}
	root.CompletionOptions.DisableDefaultCmd = true
	root.Flags().BoolVar(&showVersion, "version", false, "Show version")
	root.SetFlagErrorFunc(flagError)
	root.SetHelpFunc(func(c *cobra.Command, _ []string) {
		if s, ok := specFor(c.Name()); ok && c != root {
			writeCommandHelp(stdout, s)
			return
		}
		writeTopHelp(stdout)
	})

	for _, s := range specs {
		root.AddCommand(newCommand(ctx, s, stderr, d))
	}
	root.AddCommand(newLinkCommand(ctx, stderr, d))
	root.SetHelpCommand(&cobra.Command{
		Use: "help [command]",
		RunE: func(_ *cobra.Command, args []string) error {
			if len(args) == 0 {
				writeTopHelp(stdout)
				return nil
			}
			s, ok := specFor(args[0])
			if !ok {
				return unknownCommand(args[0], root)
			}
			writeCommandHelp(stdout, s)
			return nil
		},
	})
	return root
}

func newCommand(ctx context.Context, s spec, stderr io.Writer, d deps) *cobra.Command {
	var timeout, trigger, routine string
	var aliases []string
	var dryRun, endedByPhrase, asJSON, noColor, includeAliases, latest, all, verbose bool
	c := &cobra.Command{
		Use:     s.name,
		Aliases: s.aliases,
		Args:    argsFor(s),
		RunE: func(cmd *cobra.Command, args []string) error {
			switch s.name {
			case "dictate":
				return runSwitch(ctx, stderr, d, timeout, verbose, dictate)
			case "command":
				// While suspended, over stays suspended and command resumes
				// (ADR-0044).
				if cmd.CalledAs() == "over" {
					return runSwitch(ctx, stderr, d, timeout, verbose, command)
				}
				return runSwitch(ctx, stderr, d, timeout, verbose, commandResuming)
			case "suspend":
				return runSwitch(ctx, stderr, d, timeout, verbose, suspend)
			case "resume":
				return runSwitch(ctx, stderr, d, timeout, verbose, resume)
			case "on":
				return runSwitch(ctx, stderr, d, timeout, verbose, func(ctx context.Context, d deps, a core.Await) (core.Report, error) {
					return onWith(ctx, d, a, routine)
				})
			case "off":
				return runSwitch(ctx, stderr, d, timeout, verbose, func(ctx context.Context, d deps, a core.Await) (core.Report, error) {
					return offWith(ctx, d, a, routine)
				})
			case "setup":
				return runSetup(ctx, stderr, d, trigger, aliases, dryRun, includeAliases, noColor)
			case "trim":
				return runTrim(d, trigger, aliases, endedByPhrase)
			case "status":
				return runStatus(ctx, d, asJSON)
			case "uninstall":
				return runUninstall(ctx, stderr, d, dryRun, all, noColor)
			case "restore":
				return runRestore(ctx, stderr, d, args, latest, dryRun, noColor)
			case "doctor":
				return runDoctor(ctx, d, asJSON, noColor)
			case "mode":
				return runMode(ctx, stderr, d, timeout, args)
			}
			return &refusal{
				message: message{
					heading: "vox " + s.name + " isn't built yet",
					detail:  []string{fmt.Sprintf("planned for phase %d of the MVP roadmap", s.phase)},
				},
				code: exitCouldNotRun,
			}
		},
	}
	if s.isSwitch {
		c.Flags().StringVar(&timeout, switchTimeoutFlag, "", "How long to wait to see the switch")
	}
	if s.verbose {
		c.Flags().BoolVarP(&verbose, "verbose", "v", false, verboseFlagHelp[1])
	}
	if s.name == "on" || s.name == "off" {
		c.Flags().StringVar(&routine, "routine", "", "Use only this routine")
	}
	if s.name == "setup" || s.name == "restore" || s.name == "uninstall" {
		c.Flags().BoolVarP(&dryRun, "dry-run", "n", false, "Show what would change, and change nothing")
	}
	if s.name == "uninstall" {
		c.Flags().BoolVar(&all, "all", false, "Also remove the settings file and activity log")
	}
	if s.name == "restore" {
		c.Flags().BoolVar(&latest, "latest", false, "Put the newest backup back")
	}
	if s.name == "status" || s.name == "doctor" {
		c.Flags().BoolVar(&asJSON, "json", false, "Print it as JSON, for programs")
	}
	if s.name == "doctor" || s.name == "setup" || s.name == "restore" || s.name == "uninstall" {
		c.Flags().BoolVar(&noColor, "no-color", false, "Don't colour the results")
	}
	if s.name == "setup" {
		c.Flags().BoolVar(&includeAliases, "include-aliases", false, "Also add each alias's phrases to Voice Control")
	}
	if s.name == "trim" {
		c.Flags().BoolVar(&endedByPhrase, endedByPhraseFlag, false, "A spoken phrase ended the dictation")
	}
	if s.name == "setup" || s.name == "trim" {
		c.Flags().StringVar(&trigger, triggerFlag, "", "The word every phrase starts with")
		c.Flags().StringArrayVar(&aliases, triggerAliasFlag, nil, "Another word heard for the trigger word")
	}
	return c
}

// argsFor checks a command's operands, refusing in Vox's own words rather
// than Cobra's.
func argsFor(s spec) cobra.PositionalArgs {
	return func(_ *cobra.Command, args []string) error {
		if s.name == "restore" && len(args) <= 1 {
			return nil
		}
		if len(s.tools) == 0 {
			if len(args) == 0 || !s.built() {
				return nil
			}
			return &refusal{
				message: message{
					heading: "vox " + s.name + " takes no arguments",
					detail:  []string{"got " + strings.Join(args, " ")},
					leadIn:  "See how to use it with",
					command: "vox " + s.name + " --help",
				},
				code: exitCouldNotRun,
			}
		}
		if s.name == "mode" {
			return modeArgs(s, args)
		}
		if len(args) == 1 && contains(s.tools, args[0]) {
			return nil
		}
		choice := s.choice
		if choice == "" {
			choice = "tool"
		}
		heading := "Name the " + choice + " to use"
		if len(args) > 0 {
			heading = "Unknown " + choice + " " + strings.Join(args, " ")
		}
		return &refusal{
			message: message{
				heading: heading,
				detail:  []string{"one of " + strings.Join(s.tools, ", ")},
				leadIn:  "Choose one with",
				command: "vox " + s.name + " <" + strings.Join(s.tools, "|") + ">",
			},
			code: exitCouldNotRun,
		}
	}
}

// unknownCommand refuses a command that doesn't exist, suggesting the nearest
// one Cobra finds among root's commands.
func unknownCommand(name string, root *cobra.Command) error {
	r := &refusal{
		message: message{
			heading: "Unknown command " + name,
			leadIn:  "See every command with",
			command: "vox --help",
		},
		code: exitCouldNotRun,
	}
	if near := root.SuggestionsFor(name); len(near) > 0 {
		r.detail = []string{"did you mean " + strings.Join(near, " or ")}
	}
	return r
}

// flagError rewrites pflag's errors, such as "unknown flag: --x", into Vox's
// refusal shape.
func flagError(c *cobra.Command, err error) error {
	heading := err.Error()
	if name, ok := strings.CutPrefix(heading, "unknown flag: "); ok {
		heading = "Unknown flag " + name
	} else if _, name, ok := strings.Cut(heading, "unknown shorthand flag: "); ok {
		// pflag says "unknown shorthand flag: 'v' in -v"; name the flag as typed.
		if _, typed, found := strings.Cut(name, " in "); found {
			name = typed
		}
		heading = "Unknown flag " + name
	}
	return &refusal{
		message: message{
			heading: heading,
			leadIn:  "See the flags with",
			command: strings.TrimSpace(c.CommandPath()) + " --help",
		},
		code: exitCouldNotRun,
	}
}

func specFor(name string) (spec, bool) {
	for _, s := range specs {
		if s.name == name || contains(s.aliases, name) {
			return s, true
		}
	}
	return spec{}, false
}

func contains(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}
