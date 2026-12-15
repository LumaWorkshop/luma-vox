package cli

import (
	"context"
	"fmt"

	"github.com/lumaworkshop/luma-vox/internal/connectors/native/macos"
	"github.com/lumaworkshop/luma-vox/internal/core"
)

// suspender suspends and resumes the command recognizer's own commands
// (ADR-0044).
type suspender interface {
	Suspend(ctx context.Context, stateDir string) (n int, already bool, err error)
	Resume(ctx context.Context, stateDir string) (macos.ResumeResult, bool, error)
	CatalogueCount(ctx context.Context) (int, error)
}

// isSuspended reports whether the command recognizer is suspended.
func isSuspended(d deps) bool {
	if d.suspender == nil {
		return false
	}
	dir, err := d.stateDir()
	return err == nil && macos.Suspended(dir)
}

// resumeHint is how to resume, by command and by phrase.
func resumeHint(d deps) string {
	trigger, err := triggerFor(d, "")
	if err != nil {
		return "vox resume"
	}
	return fmt.Sprintf("vox resume, or say %q", trigger+" resume")
}

// suspend stops dictation, pasting its text, then switches off the command
// recognizer's own commands, so it acts only on Vox's phrases (ADR-0044).
func suspend(ctx context.Context, d deps, a core.Await) (core.Report, error) {
	if d.suspender == nil {
		return core.Report{}, notHere("vox suspend")
	}
	if isSuspended(d) {
		return core.Report{Heading: "Vox is already suspended", Summary: "Vox is already suspended; resume with: vox resume"}, nil
	}
	var details []string
	if st, err := d.dictation.Recording(ctx); err == nil && st == core.StatusOn {
		rep, err := command(ctx, d, a)
		if err != nil {
			return core.Report{}, err
		}
		details = append(details, rep.Details...)
	} else {
		details = append(details, d.dictation.Name()+" was already stopped")
	}
	dir, err := d.stateDir()
	if err != nil {
		return core.Report{}, err
	}
	n, already, err := d.suspender.Suspend(ctx, dir)
	if err != nil {
		return core.Report{}, err
	}
	if already {
		return core.Report{Heading: "Vox is already suspended", Summary: "Vox is already suspended; resume with: vox resume"}, nil
	}
	hint := resumeHint(d)
	details = append(details,
		fmt.Sprintf("%s's %d built-in commands switched off; Vox's phrases still work", d.recognizer.Name(), n),
		"Resume with: "+hint)
	return core.Report{Heading: "Vox suspended", Summary: "Vox suspended; resume with: " + hint, Details: details}, nil
}

// resume puts the command recognizer's own commands back as they were, and
// puts it in Command Mode (ADR-0044).
func resume(ctx context.Context, d deps, a core.Await) (core.Report, error) {
	if d.suspender == nil {
		return core.Report{}, notHere("vox resume")
	}
	details, err := resumeIfSuspended(ctx, d)
	if err != nil {
		return core.Report{}, err
	}
	if details == nil {
		return core.Report{Heading: "Vox isn't suspended"}, nil
	}
	rec := d.recognizer.Name()
	confirmed, err := d.recognizer.CommandMode(ctx, a.Timeout)
	if err != nil {
		return core.Report{}, err
	}
	if !confirmed {
		return core.Report{}, &core.ExplainedError{
			What: rec + " didn't confirm Command Mode",
			Why:  "its commands are back, but it didn't answer; it may be off",
			Err:  core.ErrUnverifiable,
		}
	}
	return core.Report{Heading: "Vox resumed", Details: append(details, rec+" in Command Mode")}, nil
}

// resumeIfSuspended resumes the command recognizer if it is suspended, and
// says what it did, or returns nil details if it wasn't suspended.
func resumeIfSuspended(ctx context.Context, d deps) ([]string, error) {
	if !isSuspended(d) {
		return nil, nil
	}
	dir, err := d.stateDir()
	if err != nil {
		return nil, err
	}
	r, was, err := d.suspender.Resume(ctx, dir)
	if err != nil || !was {
		return nil, err
	}
	details := []string{d.recognizer.Name() + "'s built-in commands back as they were"}
	if r.Kept > 0 {
		details = append(details, fmt.Sprintf("%d changed while suspended left as they were set", r.Kept))
	}
	return details, nil
}

// whileSuspended refuses a switch started by a phrase that would start
// something while the command recognizer is suspended. Suspend applies to
// voice only, so typed commands and programs are never refused (ADR-0044).
func whileSuspended(d deps, what string) error {
	if !isSuspended(d) || d.record == nil || d.record.Source != "link" {
		return nil
	}
	return &refusal{
		message: message{
			heading: "Vox is suspended, so " + what,
			detail:  []string{"Resume with: " + resumeHint(d)},
		},
		code: exitFailed,
	}
}

// commandResuming is command that also resumes a suspended command
// recognizer, so <trigger> command always gets back to a working state
// (ADR-0044).
func commandResuming(ctx context.Context, d deps, a core.Await) (core.Report, error) {
	if !isSuspended(d) {
		return command(ctx, d, a)
	}
	rep, err := command(ctx, d, a)
	if err != nil {
		return core.Report{}, err
	}
	resumed, err := resumeIfSuspended(ctx, d)
	if err != nil {
		return core.Report{}, err
	}
	// Command Mode again, now that its commands are back.
	if _, err := d.recognizer.CommandMode(ctx, a.Timeout); err != nil {
		return core.Report{}, err
	}
	rep.Details = append(rep.Details, resumed...)
	return rep, nil
}
