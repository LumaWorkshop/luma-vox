package superwhisper

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/lumaworkshop/luma-vox/internal/core"
	"github.com/lumaworkshop/luma-vox/internal/runner"
)

// commandRunner is what the connector needs from the runner.
type commandRunner interface {
	Run(ctx context.Context, name string, args ...string) (runner.Result, error)
}

// audioFresh is how recently a recording's audio must have changed for it to
// count as still recording. Superwhisper writes audio even in silence.
const audioFresh = 3 * time.Second

// startGrace is how long after a recording's folder appears its files may
// still be missing while it starts.
const startGrace = 3 * time.Second

// Connector drives Superwhisper through its record links and reads whether it
// is recording from its newest recording (ADR-0007, ADR-0021).
type Connector struct {
	run  commandRunner
	now  func() time.Time
	home func() (string, error)
}

// New returns a connector that runs commands with r.
func New(r commandRunner) *Connector {
	return &Connector{run: r, now: time.Now, home: os.UserHomeDir}
}

// Name is Superwhisper's name for people.
func (c *Connector) Name() string { return "Superwhisper" }

// Start asks Superwhisper to record.
func (c *Connector) Start(ctx context.Context) error { return c.openLink(ctx, "start") }

// Stop asks Superwhisper to stop recording and type what it heard.
func (c *Connector) Stop(ctx context.Context) error { return c.openLink(ctx, "stop") }

// openLink opens a record link in the background, so Superwhisper doesn't take
// focus and its paste lands where the person was working.
func (c *Connector) openLink(ctx context.Context, action string) error {
	res, err := c.run.Run(ctx, "open", "-g", "superwhisper://record/"+action)
	if err != nil {
		return fmt.Errorf("opening Superwhisper's %s link: %w", action, err)
	}
	if res.ExitCode == 0 {
		return nil
	}
	if bytes.Contains(res.Stderr, []byte("No application knows how to open")) {
		return &core.ExplainedError{
			What: "Superwhisper isn't installed",
			Why:  "nothing on this Mac opens superwhisper:// links",
			Next: "Install it from https://superwhisper.com, then try again.",
			Err:  core.ErrNotSetUp,
		}
	}
	return fmt.Errorf("opening Superwhisper's %s link: open exited %d: %s: %w",
		action, res.ExitCode, strings.TrimSpace(string(res.Stderr)), core.ErrSwitchFailed)
}

// Recording reads whether Superwhisper is recording from its newest
// recording: recording while its duration is 0 and its audio is still
// growing, stopped once its duration is set, unknown otherwise.
func (c *Connector) Recording(ctx context.Context) (core.Status, error) {
	dir, err := c.recordingsDir(ctx)
	if err != nil {
		return core.StatusUnknown, err
	}
	newest, started, ok, err := newestRecording(dir)
	if err != nil {
		return core.StatusUnknown, err
	}
	if !ok {
		return core.StatusOff, nil
	}
	path := filepath.Join(dir, newest)

	meta, err := os.ReadFile(filepath.Join(path, "meta.json")) //nolint:gosec // G304: Superwhisper's own recordings.
	if errors.Is(err, fs.ErrNotExist) {
		if c.now().Sub(started) < startGrace {
			return core.StatusOn, nil
		}
		return core.StatusUnknown, nil
	}
	if err != nil {
		return core.StatusUnknown, err
	}
	var m struct {
		Duration *float64 `json:"duration"`
	}
	if err := json.Unmarshal(meta, &m); err != nil || m.Duration == nil {
		// A file Superwhisper is still writing, or has changed the shape of,
		// is a state Vox can't read, not a failure.
		return core.StatusUnknown, nil //nolint:nilerr // see above.
	}
	if *m.Duration > 0 {
		return core.StatusOff, nil
	}

	audio, err := os.Stat(filepath.Join(path, "output.ogg"))
	if err != nil {
		if c.now().Sub(started) < startGrace {
			return core.StatusOn, nil
		}
		return core.StatusUnknown, nil
	}
	if c.now().Sub(audio.ModTime()) < audioFresh {
		return core.StatusOn, nil
	}
	return core.StatusUnknown, nil
}

// recordingsDir is where Superwhisper keeps recordings: its
// appFolderDirectory setting, or Documents by default, plus
// superwhisper/recordings.
func (c *Connector) recordingsDir(ctx context.Context) (string, error) {
	// The setting is absent until changed, so any failure to read it means the
	// default.
	res, err := c.run.Run(ctx, "defaults", "read", "com.superduper.superwhisper", "appFolderDirectory")
	base := strings.TrimSpace(string(res.Stdout))
	if set := err == nil && res.ExitCode == 0 && filepath.IsAbs(base); !set {
		home, herr := c.home()
		if herr != nil {
			return "", herr
		}
		base = filepath.Join(home, "Documents")
	}
	return filepath.Join(base, "superwhisper", "recordings"), nil
}

// newestRecording finds the recording with the latest start time. Superwhisper
// names each recording's folder by the Unix time it started.
func newestRecording(dir string) (name string, started time.Time, ok bool, err error) {
	entries, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return "", time.Time{}, false, nil
	}
	if err != nil {
		return "", time.Time{}, false, err
	}
	var newest int64
	for _, e := range entries {
		n, perr := strconv.ParseInt(e.Name(), 10, 64)
		if !e.IsDir() || perr != nil || n <= newest {
			continue
		}
		newest, name = n, e.Name()
	}
	if name == "" {
		return "", time.Time{}, false, nil
	}
	return name, time.Unix(newest, 0), true, nil
}

// Running reports whether Superwhisper's app is running.
func (c *Connector) Running(ctx context.Context) (bool, error) {
	res, err := c.run.Run(ctx, "pgrep", "-x", "superwhisper")
	switch {
	case err != nil:
		return false, fmt.Errorf("looking for Superwhisper: %w", err)
	case res.ExitCode == 0:
		return true, nil
	case res.ExitCode == 1:
		return false, nil // no such process
	}
	return false, fmt.Errorf("looking for Superwhisper: pgrep exited %d", res.ExitCode)
}

// bundleID is Superwhisper's app, as macOS knows it.
const bundleID = "com.superduper.superwhisper"

// Launch starts Superwhisper's app in the background, without taking focus.
// It returns once macOS has started it; Running says when it is up.
func (c *Connector) Launch(ctx context.Context) error {
	res, err := c.run.Run(ctx, "open", "-g", "-b", bundleID)
	if err != nil {
		return fmt.Errorf("starting Superwhisper: %w", err)
	}
	if res.ExitCode != 0 {
		return &core.ExplainedError{
			What: "Superwhisper couldn't be started",
			Why:  strings.TrimSpace(string(res.Stderr)),
			Next: "Check that it is installed, from https://superwhisper.com, then try again.",
			Err:  core.ErrNotSetUp,
		}
	}
	return nil
}

// Quit asks Superwhisper's app to quit, as choosing Quit in its menu would.
// It returns once asked; Running says when it has gone.
func (c *Connector) Quit(ctx context.Context) error {
	res, err := c.run.Run(ctx, "osascript", "-e", `tell application id "`+bundleID+`" to quit`)
	if err == nil && res.ExitCode != 0 {
		err = fmt.Errorf("osascript exited %d: %s", res.ExitCode, strings.TrimSpace(string(res.Stderr)))
	}
	if err != nil {
		return fmt.Errorf("quitting Superwhisper: %w", err)
	}
	return nil
}
