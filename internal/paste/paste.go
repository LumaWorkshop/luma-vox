// Package paste lets Vox paste dictated text itself, so it can trim Vox's
// phrases first (ADR-0026): when dictation starts it saves the clipboard and
// puts the dictation tool in Vox's mode, which doesn't paste; when dictation
// ends it trims the transcript, pastes it, restores the clipboard, and puts
// the dictation tool back in the person's mode.
package paste

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/lumaworkshop/luma-vox/internal/core"
	"github.com/lumaworkshop/luma-vox/internal/helper"
	"github.com/lumaworkshop/luma-vox/internal/trim"
)

// DefaultPasteRestoreDelayMs is how long, in milliseconds, after pasting the
// person's clipboard is put back, giving the focused app time to read it
// first. Set with VOX_PASTE_RESTORE, or off.
const DefaultPasteRestoreDelayMs = 500

// Tool is what pasting needs from the dictation tool.
type Tool interface {
	ActiveMode(ctx context.Context) (string, error)
	SwitchMode(ctx context.Context, key string) error
	Transcript(ctx context.Context, since time.Time) (string, error)
}

// Clipboard is what pasting needs from vox-helper.
type Clipboard interface {
	SaveClipboard(ctx context.Context, file string) (int, error)
	SetText(ctx context.Context, file string) (int, error)
	RestoreClipboard(ctx context.Context, file string, count int) (bool, error)
	Paste(ctx context.Context) error
}

// Paster pastes dictation for one dictation tool and clipboard, keeping its
// session in Dir between the run that starts dictation and the one that ends it.
type Paster struct {
	Dir       string
	Tool      Tool
	Clipboard Clipboard
	ModeKey   string    // the dictation tool's Vox mode
	Trim      trim.Rule // which phrases to remove from the end

	// RestoreDelay is how long after pasting the person's clipboard is put
	// back; zero means it isn't, and the pasted text stays on the clipboard.
	RestoreDelay time.Duration

	// TrailingSpace follows the pasted text with a space, as Superwhisper
	// does when it pastes, so one dictation doesn't run into the next.
	TrailingSpace bool

	// Trimmed, if set, is told what trimming did, before anything is pasted.
	Trimmed func(trim.Result)
}

// DefaultTrailingSpace is whether pasted text is followed by a space unless
// set otherwise (ADR-0031).
const DefaultTrailingSpace = true

// session is what Begin leaves for Finish.
type session struct {
	Started        time.Time `json:"started"`
	ClipboardCount int       `json:"clipboard_count"`
	PreviousMode   string    `json:"previous_mode"`
}

func (p Paster) sessionFile() string   { return filepath.Join(p.Dir, "dictation.json") }
func (p Paster) clipboardFile() string { return filepath.Join(p.Dir, "clipboard.saved") }
func (p Paster) textFile() string      { return filepath.Join(p.Dir, "paste.txt") }

// Begin saves the clipboard and puts the dictation tool in Vox's mode. Call it
// before dictation starts.
func (p Paster) Begin(ctx context.Context) error {
	if err := os.MkdirAll(p.Dir, 0o700); err != nil {
		return err
	}
	count, err := p.Clipboard.SaveClipboard(ctx, p.clipboardFile())
	if err != nil {
		return fmt.Errorf("saving the clipboard: %w", err)
	}
	previous, err := p.Tool.ActiveMode(ctx)
	if err != nil {
		return err
	}
	if previous == p.ModeKey {
		previous = "" // already in Vox's mode, perhaps from an unfinished session
		if old, err := p.load(); err == nil {
			previous = old.PreviousMode
		}
	}
	if err := p.Tool.SwitchMode(ctx, p.ModeKey); err != nil {
		return err
	}
	return p.save(session{Started: time.Now(), ClipboardCount: count, PreviousMode: previous})
}

// Finish pastes the trimmed transcript, restores the clipboard and the
// dictation tool's mode, and says what it did. Call it after dictation has
// stopped. With no session, Vox didn't start this dictation, and it does
// nothing.
func (p Paster) Finish(ctx context.Context) (string, error) {
	s, err := p.load()
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	defer p.cleanUp(ctx, s)

	text, err := p.Tool.Transcript(ctx, s.Started)
	if err != nil {
		return "", fmt.Errorf("reading the transcript: %w", err)
	}
	res := p.Trim.Apply(text)
	if p.Trimmed != nil {
		p.Trimmed(res)
	}
	text = res.Text
	if text == "" {
		return "nothing to paste", nil
	}
	if p.TrailingSpace && !strings.HasSuffix(text, " ") && !strings.HasSuffix(text, "\n") {
		text += " "
	}
	if err := os.WriteFile(p.textFile(), []byte(text), 0o600); err != nil {
		return "", err
	}
	count, err := p.Clipboard.SetText(ctx, p.textFile())
	if err != nil {
		return "", fmt.Errorf("putting the text on the clipboard: %w", err)
	}
	if err := p.Clipboard.Paste(ctx); err != nil {
		if errors.Is(err, helper.ErrNotAllowed) {
			return "", &core.ExplainedError{
				What: "Vox couldn't paste",
				Why:  "it isn't allowed to control this Mac; the text is on the clipboard, so press Command-V",
				Next: "Allow it in System Settings > Privacy & Security > Accessibility by turning on Vox.",
				Err:  core.ErrNotSetUp,
			}
		}
		return "", fmt.Errorf("pasting: %w", err)
	}
	if p.RestoreDelay > 0 {
		select {
		case <-ctx.Done():
		case <-time.After(p.RestoreDelay):
		}
		_, _ = p.Clipboard.RestoreClipboard(ctx, p.clipboardFile(), count)
	}
	return fmt.Sprintf("pasted %d characters", len([]rune(text))), nil
}

// cleanUp puts the dictation tool back in the person's mode and removes the
// session's files, whatever happened.
func (p Paster) cleanUp(ctx context.Context, s session) {
	if s.PreviousMode != "" {
		_ = p.Tool.SwitchMode(ctx, s.PreviousMode)
	}
	for _, f := range []string{p.sessionFile(), p.clipboardFile(), p.textFile()} {
		_ = os.Remove(f)
	}
}

func (p Paster) save(s session) error {
	data, err := json.Marshal(s)
	if err != nil {
		return err
	}
	return os.WriteFile(p.sessionFile(), data, 0o600)
}

func (p Paster) load() (session, error) {
	var s session
	data, err := os.ReadFile(p.sessionFile())
	if err != nil {
		return s, err
	}
	return s, json.Unmarshal(data, &s)
}
