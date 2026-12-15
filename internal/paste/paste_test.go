package paste

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/lumaworkshop/luma-vox/internal/core"
	"github.com/lumaworkshop/luma-vox/internal/helper"
	"github.com/lumaworkshop/luma-vox/internal/trim"
)

type fakeTool struct {
	mode       string
	transcript string
	switches   []string
}

func (f *fakeTool) ActiveMode(context.Context) (string, error) { return f.mode, nil }

func (f *fakeTool) SwitchMode(_ context.Context, key string) error {
	f.mode = key
	f.switches = append(f.switches, key)
	return nil
}

func (f *fakeTool) Transcript(context.Context, time.Time) (string, error) { return f.transcript, nil }

type fakeClipboard struct {
	count    int
	text     string
	pasted   string
	restored bool
	pasteErr error
}

func (f *fakeClipboard) SaveClipboard(context.Context, string) (int, error) { return f.count, nil }

func (f *fakeClipboard) SetText(_ context.Context, file string) (int, error) {
	data, err := os.ReadFile(file) //nolint:gosec // G304: test.
	f.text = string(data)
	f.count++
	return f.count, err
}

func (f *fakeClipboard) RestoreClipboard(_ context.Context, _ string, count int) (bool, error) {
	f.restored = count == f.count
	return f.restored, nil
}

func (f *fakeClipboard) Paste(context.Context) error {
	if f.pasteErr != nil {
		return f.pasteErr
	}
	f.pasted = f.text
	return nil
}

func newPaster(t *testing.T, tool *fakeTool, cb *fakeClipboard) Paster {
	t.Helper()
	return Paster{Dir: t.TempDir(), Tool: tool, Clipboard: cb, ModeKey: "vox", RestoreDelay: time.Millisecond,
		Trim:          trim.Rule{Triggers: []string{"luma"}, EndWords: trim.EndWords, NearMisses: true},
		TrailingSpace: true,
	}
}

func TestRoundTrip(t *testing.T) {
	t.Parallel()
	tool := &fakeTool{mode: "default", transcript: "How are you, Luma over? Luma over."}
	cb := &fakeClipboard{count: 10}
	p := newPaster(t, tool, cb)

	if err := p.Begin(t.Context()); err != nil {
		t.Fatalf("Begin error = %v", err)
	}
	if tool.mode != "vox" {
		t.Errorf("after Begin, mode = %q, want vox", tool.mode)
	}
	detail, err := p.Finish(t.Context())
	if err != nil {
		t.Fatalf("Finish error = %v", err)
	}
	if cb.pasted != "How are you? " {
		t.Errorf("pasted %q, want %q", cb.pasted, "How are you? ")
	}
	if detail != "pasted 13 characters" {
		t.Errorf("detail = %q", detail)
	}
	if !cb.restored {
		t.Error("clipboard wasn't restored")
	}
	if want := []string{"vox", "default"}; !slices.Equal(tool.switches, want) {
		t.Errorf("mode switches = %v, want %v", tool.switches, want)
	}
	if left, _ := filepath.Glob(filepath.Join(p.Dir, "*")); len(left) != 0 {
		t.Errorf("Finish left files: %v", left)
	}
}

func TestNothingToPasteAfterTrimming(t *testing.T) {
	t.Parallel()
	tool := &fakeTool{mode: "default", transcript: "Luma over."}
	cb := &fakeClipboard{}
	p := newPaster(t, tool, cb)
	if err := p.Begin(t.Context()); err != nil {
		t.Fatal(err)
	}
	detail, err := p.Finish(t.Context())
	if err != nil || detail != "nothing to paste" || cb.pasted != "" || cb.text != "" {
		t.Errorf("Finish = %q, %v; pasted %q, clipboard %q", detail, err, cb.pasted, cb.text)
	}
	if tool.mode != "default" {
		t.Errorf("mode = %q, want default restored", tool.mode)
	}
}

func TestPasteNotAllowedLeavesTheTextOnTheClipboard(t *testing.T) {
	t.Parallel()
	tool := &fakeTool{mode: "default", transcript: "Hello. Luma over."}
	cb := &fakeClipboard{pasteErr: helper.ErrNotAllowed}
	p := newPaster(t, tool, cb)
	if err := p.Begin(t.Context()); err != nil {
		t.Fatal(err)
	}
	_, err := p.Finish(t.Context())
	var e *core.ExplainedError
	if !errors.As(err, &e) || !errors.Is(err, core.ErrNotSetUp) || !strings.Contains(e.Why, "on the clipboard") {
		t.Fatalf("Finish error = %v, want an explained not-set-up error", err)
	}
	if cb.text != "Hello. " || cb.restored {
		t.Errorf("clipboard text = %q, restored %v; want the text left there", cb.text, cb.restored)
	}
	if tool.mode != "default" {
		t.Errorf("mode = %q, want default restored", tool.mode)
	}
}

func TestFinishWithoutASessionDoesNothing(t *testing.T) {
	t.Parallel()
	tool := &fakeTool{mode: "default"}
	cb := &fakeClipboard{}
	detail, err := newPaster(t, tool, cb).Finish(t.Context())
	if detail != "" || err != nil || len(tool.switches) != 0 || cb.text != "" {
		t.Errorf("Finish without a session = %q, %v; switches %v", detail, err, tool.switches)
	}
}

func TestBeginInVoxModeRemembersTheEarlierMode(t *testing.T) {
	t.Parallel()
	tool := &fakeTool{mode: "default", transcript: "Hi."}
	cb := &fakeClipboard{}
	p := newPaster(t, tool, cb)
	if err := p.Begin(t.Context()); err != nil {
		t.Fatal(err)
	}
	// A second Begin, as after an interrupted session, while already in Vox's mode.
	if err := p.Begin(t.Context()); err != nil {
		t.Fatal(err)
	}
	if _, err := p.Finish(t.Context()); err != nil {
		t.Fatal(err)
	}
	if tool.mode != "default" {
		t.Errorf("mode = %q, want default", tool.mode)
	}
}

func TestRestoreOffLeavesThePastedTextOnTheClipboard(t *testing.T) {
	t.Parallel()
	tool := &fakeTool{mode: "default", transcript: "Hello. Luma over."}
	cb := &fakeClipboard{}
	p := newPaster(t, tool, cb)
	p.RestoreDelay = 0
	if err := p.Begin(t.Context()); err != nil {
		t.Fatal(err)
	}
	if _, err := p.Finish(t.Context()); err != nil {
		t.Fatal(err)
	}
	if cb.restored || cb.pasted != "Hello. " {
		t.Errorf("restored %v, pasted %q; want pasted and not restored", cb.restored, cb.pasted)
	}
}

func TestPastedTextIsFollowedByOneSpace(t *testing.T) {
	t.Parallel()
	for in, want := range map[string]string{
		"First. Luma over.": "First. ",
		"Ends in a space ":  "Ends in a space ",
		"Ends a line\n":     "Ends a line\n",
	} {
		tool := &fakeTool{mode: "default", transcript: in}
		cb := &fakeClipboard{}
		p := newPaster(t, tool, cb)
		if err := p.Begin(t.Context()); err != nil {
			t.Fatal(err)
		}
		if _, err := p.Finish(t.Context()); err != nil {
			t.Fatal(err)
		}
		if cb.pasted != want {
			t.Errorf("transcript %q pasted %q, want %q", in, cb.pasted, want)
		}
	}
}

func TestMisheardEndingIsTrimmedOnlyWhenSet(t *testing.T) {
	t.Parallel()
	for ended, want := range map[bool]string{true: "Three. ", false: "Three. Boomer over. "} {
		tool := &fakeTool{mode: "default", transcript: "Three. Boomer over."}
		cb := &fakeClipboard{}
		p := newPaster(t, tool, cb)
		p.Trim.MisheardEnding = ended
		if err := p.Begin(t.Context()); err != nil {
			t.Fatal(err)
		}
		if _, err := p.Finish(t.Context()); err != nil {
			t.Fatal(err)
		}
		if cb.pasted != want {
			t.Errorf("MisheardEnding %v: pasted %q, want %q", ended, cb.pasted, want)
		}
	}
}

func TestTrailingSpaceCanBeTurnedOff(t *testing.T) {
	t.Parallel()
	tool := &fakeTool{mode: "default", transcript: "Hello. Luma over."}
	cb := &fakeClipboard{}
	p := newPaster(t, tool, cb)
	p.TrailingSpace = false
	if err := p.Begin(t.Context()); err != nil {
		t.Fatal(err)
	}
	if _, err := p.Finish(t.Context()); err != nil {
		t.Fatal(err)
	}
	if cb.pasted != "Hello." {
		t.Errorf("pasted %q, want %q", cb.pasted, "Hello.")
	}
}
