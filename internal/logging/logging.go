package logging

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// maxSize is how large the activity log may grow before it is moved aside to
// activity.log.1, replacing any older one (ADR-0025).
const maxSize = 512 * 1024

// Run is what one run of vox did, written to the log as one line.
type Run struct {
	Command  string        // the command as typed, such as "vox command"
	Source   string        // link, terminal or program
	Exit     int           // the exit code
	Duration time.Duration // how long the run took
	Outcome  string        // the heading of what vox said
	Details  []string      // what each voice system did

	// The end of a dictation, when Vox logs phrases (ADR-0033): what was
	// removed as a phrase, what matched it, and the last three words before
	// trimming; or, when a phrase ended dictation and nothing was removed,
	// the last three words kept.
	Removed   string
	RemovedBy string
	Tail      string
	Kept      string

	// Skip leaves this run out of the log, for vox uninstall --all, which
	// removes the log.
	Skip bool
}

// Write appends r to the activity log, activity.log, in dir. It never fails
// the run: an error is returned for tests and otherwise ignored.
func Write(ctx context.Context, dir string, r Run) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	path := filepath.Join(dir, "activity.log")
	if info, err := os.Stat(path); err == nil && info.Size() > maxSize {
		if err := os.Rename(path, path+".1"); err != nil {
			return err
		}
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600) //nolint:gosec // G304: Vox's own log.
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()

	h := slog.NewTextHandler(f, &slog.HandlerOptions{
		ReplaceAttr: func(_ []string, a slog.Attr) slog.Attr {
			switch a.Key {
			case slog.LevelKey, slog.MessageKey:
				return slog.Attr{} // every line is one run; level and message add nothing
			case slog.TimeKey:
				return slog.String(slog.TimeKey, a.Value.Time().Format("2006-01-02T15:04:05.000"))
			}
			return a
		},
	})
	attrs := []slog.Attr{
		slog.String("cmd", r.Command),
		slog.String("source", r.Source),
		slog.Int("exit", r.Exit),
		slog.Duration("duration", r.Duration.Round(time.Millisecond)),
		slog.String("outcome", r.Outcome),
	}
	if len(r.Details) > 0 {
		attrs = append(attrs, slog.String("details", strings.Join(r.Details, "; ")))
	}
	for _, a := range []struct{ key, value string }{
		{"removed", r.Removed}, {"by", r.RemovedBy}, {"tail", r.Tail}, {"kept", r.Kept},
	} {
		if a.value != "" {
			attrs = append(attrs, slog.String(a.key, a.value))
		}
	}
	slog.New(h).LogAttrs(ctx, slog.LevelInfo, "", attrs...)
	return nil
}
