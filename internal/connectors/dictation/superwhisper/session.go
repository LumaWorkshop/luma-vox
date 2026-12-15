package superwhisper

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// ActiveMode is the key of the mode Superwhisper is in.
func (c *Connector) ActiveMode(ctx context.Context) (string, error) {
	res, err := c.run.Run(ctx, "defaults", "read", "com.superduper.superwhisper", "activeModeKey")
	if err != nil || res.ExitCode != 0 {
		return "", fmt.Errorf("reading Superwhisper's mode: %w", errors.Join(err, errors.New(strings.TrimSpace(string(res.Stderr)))))
	}
	return strings.TrimSpace(string(res.Stdout)), nil
}

// SwitchMode puts Superwhisper in the mode with key, opening its link in the
// background, and waits up to a second to see it take.
func (c *Connector) SwitchMode(ctx context.Context, key string) error {
	if now, err := c.ActiveMode(ctx); err == nil && now == key {
		return nil
	}
	res, err := c.run.Run(ctx, "open", "-g", "superwhisper://mode?key="+key)
	if err != nil || res.ExitCode != 0 {
		return fmt.Errorf("switching Superwhisper to mode %s: %w", key, errors.Join(err, errors.New(strings.TrimSpace(string(res.Stderr)))))
	}
	for range 20 {
		if now, err := c.ActiveMode(ctx); err == nil && now == key {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(50 * time.Millisecond):
		}
	}
	return fmt.Errorf("switching Superwhisper to mode %s: it didn't take", key)
}

// Transcript is the finished text of the newest recording started at or after
// since: the language model's result if the mode used one, otherwise the
// transcript.
func (c *Connector) Transcript(ctx context.Context, since time.Time) (string, error) {
	dir, err := c.recordingsDir(ctx)
	if err != nil {
		return "", err
	}
	name, started, ok, err := newestRecording(dir)
	if err != nil {
		return "", err
	}
	if !ok || started.Before(since.Truncate(time.Second)) {
		return "", errors.New("no recording since dictation started")
	}
	data, err := os.ReadFile(filepath.Join(dir, name, "meta.json")) //nolint:gosec // G304: Superwhisper's own recordings.
	if errors.Is(err, fs.ErrNotExist) {
		return "", errors.New("the recording has no transcript yet")
	}
	if err != nil {
		return "", err
	}
	var m struct {
		Result    string   `json:"result"`
		LLMResult string   `json:"llmResult"`
		Duration  *float64 `json:"duration"`
	}
	if err := json.Unmarshal(data, &m); err != nil {
		return "", fmt.Errorf("reading recording %s: %w", name, err)
	}
	if m.Duration == nil || *m.Duration == 0 {
		return "", errors.New("the recording isn't finished")
	}
	if m.LLMResult != "" {
		return m.LLMResult, nil
	}
	return m.Result, nil
}
