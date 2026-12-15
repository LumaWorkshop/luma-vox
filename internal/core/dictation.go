package core

import (
	"context"
	"time"
)

// DictationTool is what core needs from a dictation tool's connector.
type DictationTool interface {
	// Name is the tool's name for people, such as "Superwhisper".
	Name() string
	// Start asks the tool to record. Asking while it already records does
	// nothing.
	Start(ctx context.Context) error
	// Stop asks the tool to stop recording and type what it heard. Asking
	// while it isn't recording does nothing.
	Stop(ctx context.Context) error
	// Recording reads whether the tool is recording: StatusOn, StatusOff, or
	// StatusUnknown when it can't tell.
	Recording(ctx context.Context) (Status, error)
}

// Await is how long a switch waits to see its result, and how often it looks.
type Await struct {
	Timeout  time.Duration
	Interval time.Duration
}

// DefaultSwitchTimeoutMs is how long, in milliseconds, a switch waits to see
// its result. Set with --switch-timeout or VOX_SWITCH_TIMEOUT.
const DefaultSwitchTimeoutMs = 2000

// DefaultAwait gives a voice system DefaultSwitchTimeoutMs to show it switched.
var DefaultAwait = Await{Timeout: Milliseconds(DefaultSwitchTimeoutMs), Interval: Milliseconds(100)}

// Milliseconds turns a number of milliseconds, the unit every Vox timing
// setting and default is written in (ADR-0022), into a duration.
func Milliseconds(n int) time.Duration {
	return time.Duration(n) * time.Millisecond
}

// Report is what a switch that ended as asked tells a person: the state it
// ended in, and what it found or did, one line per voice system.
type Report struct {
	Heading string
	Details []string

	// Summary, when set, is the one line said instead of Heading when the
	// details aren't wanted.
	Summary string
}

// CommandRecognizer is what core needs from a command recognizer's connector.
type CommandRecognizer interface {
	// Name is the recognizer's name for people, such as "Voice Control".
	Name() string
	// CommandMode puts the recognizer in its command mode, and reports
	// whether it confirmed the change within wait.
	CommandMode(ctx context.Context, wait time.Duration) (bool, error)

	// Modes are the recognizer's own modes, its command mode among them.
	Modes() []RecognizerMode

	// SetMode puts the recognizer in the mode named name, one of Modes, and
	// reports whether it confirmed the change within wait.
	SetMode(ctx context.Context, name string, wait time.Duration) (bool, error)
}

// RecognizerMode is one of a command recognizer's own modes.
type RecognizerMode struct {
	Name        string // what vox mode takes, such as "spelling"
	Title       string // its name for people, such as "Spelling Mode"
	Description string // what it does, for help
}

// Dictate turns dictation on. If the tool is already recording it does
// nothing; otherwise it asks the tool to record and waits to see it start.
func Dictate(ctx context.Context, tool DictationTool, a Await) (Report, error) {
	return switchRecording(ctx, tool, a, StatusOn)
}

// Deliver puts dictated text where it belongs once dictation has stopped, such
// as pasting it, and says what it did ("" for nothing).
type Deliver func(ctx context.Context) (string, error)

// Command turns dictation off and returns to commands: it stops the tool if
// it is recording, waiting to see it stop, delivers the text if deliver is
// set, then puts the recognizer in its command mode, waiting for it to
// confirm. If delivering fails, the recognizer is still returned to commands
// before the failure is reported.
func Command(ctx context.Context, tool DictationTool, rec CommandRecognizer, a Await, deliver Deliver) (Report, error) {
	return toRecognizer(ctx, tool, rec, a, deliver, "Command Mode", rec.CommandMode)
}

// Mode stops dictation and delivers its text as Command does, then puts the
// recognizer in mode, waiting for it to confirm, so only one of them types.
func Mode(ctx context.Context, tool DictationTool, rec CommandRecognizer, a Await, deliver Deliver, mode RecognizerMode) (Report, error) {
	rep, err := toRecognizer(ctx, tool, rec, a, deliver, mode.Title, func(ctx context.Context, wait time.Duration) (bool, error) {
		return rec.SetMode(ctx, mode.Name, wait)
	})
	if err != nil {
		return Report{}, err
	}
	rep.Heading = rec.Name() + " in " + mode.Title
	return rep, nil
}

// toRecognizer stops the tool, delivers its text, then sets the recognizer's
// mode, titled title, with set.
func toRecognizer(ctx context.Context, tool DictationTool, rec CommandRecognizer, a Await, deliver Deliver,
	title string, set func(context.Context, time.Duration) (bool, error),
) (Report, error) {
	rep, err := switchRecording(ctx, tool, a, StatusOff)
	if err != nil {
		return Report{}, err
	}
	var deliverErr error
	if deliver != nil {
		var detail string
		detail, deliverErr = deliver(ctx)
		if detail != "" {
			rep.Details = append(rep.Details, detail)
		}
	}
	confirmed, err := set(ctx, a.Timeout)
	if deliverErr != nil {
		return Report{}, deliverErr
	}
	if err != nil {
		return Report{}, err
	}
	if !confirmed {
		return Report{}, &ExplainedError{
			What: rec.Name() + " didn't confirm " + title,
			Why:  rep.Details[0] + ", but " + rec.Name() + " didn't answer; it may be off",
			Err:  ErrUnverifiable,
		}
	}
	rep.Details = append(rep.Details, rec.Name()+" in "+title)
	return rep, nil
}

func switchRecording(ctx context.Context, tool DictationTool, a Await, want Status) (Report, error) {
	words := recordingWords[want]
	now, err := tool.Recording(ctx)
	if err != nil {
		return Report{}, err
	}
	if now == want {
		return Report{Heading: words.heading, Details: []string{tool.Name() + " was already " + words.state}}, nil
	}

	act := tool.Start
	if want == StatusOff {
		act = tool.Stop
	}
	if err := act(ctx); err != nil {
		return Report{}, err
	}

	now, err = await(ctx, tool.Recording, want, a)
	switch {
	case err != nil:
		return Report{}, err
	case now == want:
		return Report{Heading: words.heading, Details: []string{tool.Name() + " " + words.state}}, nil
	case now == StatusUnknown:
		return Report{}, &ExplainedError{
			What: tool.Name() + " asked to " + words.ask,
			Why:  "whether it did can't be read",
			Err:  ErrUnverifiable,
		}
	default:
		return Report{}, &ExplainedError{
			What: tool.Name() + " didn't " + words.ask,
			Why:  "it was asked, and is still " + recordingWords[now].state,
			Err:  ErrSwitchFailed,
		}
	}
}

var recordingWords = map[Status]struct{ heading, state, ask string }{
	StatusOn:  {heading: "Dictating", state: "recording", ask: "start recording"},
	StatusOff: {heading: "Back to commands", state: "stopped", ask: "stop recording"},
}

// await reads until read reports want, or a.Timeout passes, and returns the
// last reading.
func await(ctx context.Context, read func(context.Context) (Status, error), want Status, a Await) (Status, error) {
	deadline := time.Now().Add(a.Timeout)
	for {
		got, err := read(ctx)
		if err != nil || got == want || !time.Now().Before(deadline) {
			return got, err
		}
		select {
		case <-ctx.Done():
			return got, ctx.Err()
		case <-time.After(a.Interval):
		}
	}
}
