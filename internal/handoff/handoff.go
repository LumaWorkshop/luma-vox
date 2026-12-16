// Package handoff makes permission handoffs (ADR-0049): one step of a
// command, run inside the Vox app so it has the Vox app's permissions. The
// command writes a handoff ticket, a one-time random value, to a folder only
// the person can read, and opens a vox:// link carrying it; the linked vox
// redeems the ticket, runs the step and writes its result beside it, and the
// command waits for that result.
package handoff

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"time"
)

// MaxAge is how long a handoff ticket stays valid.
const MaxAge = 10 * time.Second

// ErrInvalid means a handoff ticket doesn't match one Vox wrote, was already
// used, or is older than MaxAge.
var ErrInvalid = errors.New("not a valid handoff ticket")

// ErrNoAnswer means no result came back in time.
var ErrNoAnswer = errors.New("no answer")

// Result is what the step did: its output, or the failure it met.
// NotAllowed says the failure was a missing permission.
type Result struct {
	Output     string `json:"output,omitempty"`
	Error      string `json:"error,omitempty"`
	NotAllowed bool   `json:"not_allowed,omitempty"`
}

// ticketForm is a ticket's form: 32 lowercase hex digits. Anything else is
// refused before it is used as a file name.
var ticketForm = regexp.MustCompile(`^[0-9a-f]{32}$`)

const resultSuffix = ".result"

// New writes a new handoff ticket to dir, which it creates readable only by
// the person, and returns it. It removes tickets and results older than
// MaxAge left by earlier runs.
func New(dir string, now time.Time) (string, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	if err := os.Chmod(dir, 0o700); err != nil { //nolint:gosec // G302: a folder, which needs its execute bit.
		return "", err
	}
	removeStale(dir, now)
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	t := hex.EncodeToString(b)
	stamp := []byte(now.UTC().Format(time.RFC3339Nano))
	if err := os.WriteFile(filepath.Join(dir, t), stamp, 0o600); err != nil {
		return "", err
	}
	return t, nil
}

// Redeem checks that ticket is one New wrote to dir, unused and younger than
// MaxAge, and uses it up. Any other ticket is ErrInvalid.
func Redeem(dir, ticket string, now time.Time) error {
	if !ticketForm.MatchString(ticket) {
		return ErrInvalid
	}
	path := filepath.Join(dir, ticket)
	data, err := os.ReadFile(path) //nolint:gosec // G304: a checked ticket in Vox's own folder.
	if err != nil {
		return ErrInvalid
	}
	if err := os.Remove(path); err != nil {
		return ErrInvalid
	}
	made, err := time.Parse(time.RFC3339Nano, string(data))
	if err != nil || now.Sub(made) > MaxAge || made.After(now.Add(time.Second)) {
		return ErrInvalid
	}
	return nil
}

// WriteResult writes the step's result for ticket, for Await to read.
func WriteResult(dir, ticket string, r Result) error {
	if !ticketForm.MatchString(ticket) {
		return ErrInvalid
	}
	data, err := json.Marshal(r)
	if err != nil {
		return err
	}
	tmp := filepath.Join(dir, ticket+".tmp")
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, filepath.Join(dir, ticket+resultSuffix))
}

// Await waits up to wait for ticket's result, reads it and removes it. With
// none in time, it removes the ticket too, so a late link can't use it, and
// returns ErrNoAnswer.
func Await(ctx context.Context, dir, ticket string, wait time.Duration) (Result, error) {
	path := filepath.Join(dir, ticket+resultSuffix)
	deadline := time.Now().Add(wait)
	for {
		if data, err := os.ReadFile(path); err == nil { //nolint:gosec // G304: Vox's own folder.
			_ = os.Remove(path)
			var r Result
			if err := json.Unmarshal(data, &r); err != nil {
				return Result{}, fmt.Errorf("reading the handoff's result: %w", err)
			}
			return r, nil
		}
		if time.Now().After(deadline) {
			_ = os.Remove(filepath.Join(dir, ticket))
			return Result{}, ErrNoAnswer
		}
		select {
		case <-ctx.Done():
			_ = os.Remove(filepath.Join(dir, ticket))
			return Result{}, ctx.Err()
		case <-time.After(50 * time.Millisecond):
		}
	}
}

// removeStale removes tickets and results older than MaxAge, by their
// modification time.
func removeStale(dir string, now time.Time) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, e := range entries {
		info, err := e.Info()
		if err == nil && now.Sub(info.ModTime()) > MaxAge {
			_ = os.Remove(filepath.Join(dir, e.Name()))
		}
	}
}
