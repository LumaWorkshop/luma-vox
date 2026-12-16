package handoff_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/lumaworkshop/luma-vox/internal/handoff"
)

func newTicket(t *testing.T, dir string, now time.Time) string {
	t.Helper()
	ticket, err := handoff.New(dir, now)
	if err != nil {
		t.Fatalf("New error = %v, want nil", err)
	}
	return ticket
}

func TestFolderAndTicketArePrivate(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(t.TempDir(), "handoff")
	ticket := newTicket(t, dir, time.Now())
	for path, want := range map[string]os.FileMode{dir: 0o700, filepath.Join(dir, ticket): 0o600} {
		info, err := os.Stat(path)
		if err != nil || info.Mode().Perm() != want {
			t.Errorf("%s mode = %v (%v), want %v", filepath.Base(path), info.Mode().Perm(), err, want)
		}
	}
}

func TestRedeem(t *testing.T) {
	t.Parallel()
	now := time.Now()
	tests := []struct {
		name   string
		ticket func(dir string) string
		at     time.Time
		want   error
	}{
		{"fresh", func(dir string) string { return newTicket(t, dir, now) }, now.Add(time.Second), nil},
		{"too old", func(dir string) string { return newTicket(t, dir, now) }, now.Add(handoff.MaxAge + time.Second), handoff.ErrInvalid},
		{"never written", func(string) string { return "0123456789abcdef0123456789abcdef" }, now, handoff.ErrInvalid},
		{"not a ticket's form", func(string) string { return "../vox.lock" }, now, handoff.ErrInvalid},
		{"empty", func(string) string { return "" }, now, handoff.ErrInvalid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			if err := handoff.Redeem(dir, tt.ticket(dir), tt.at); !errors.Is(err, tt.want) {
				t.Errorf("Redeem error = %v, want %v", err, tt.want)
			}
		})
	}
}

func TestTicketWorksOnce(t *testing.T) {
	t.Parallel()
	dir, now := t.TempDir(), time.Now()
	ticket := newTicket(t, dir, now)
	if err := handoff.Redeem(dir, ticket, now); err != nil {
		t.Fatalf("first Redeem error = %v, want nil", err)
	}
	if err := handoff.Redeem(dir, ticket, now); !errors.Is(err, handoff.ErrInvalid) {
		t.Errorf("second Redeem error = %v, want ErrInvalid", err)
	}
}

func TestResultComesBack(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	ticket := newTicket(t, dir, time.Now())
	want := handoff.Result{Error: "vox-helper: not allowed", NotAllowed: true}
	go func() {
		time.Sleep(100 * time.Millisecond)
		_ = handoff.WriteResult(dir, ticket, want)
	}()
	got, err := handoff.Await(context.Background(), dir, ticket, 5*time.Second)
	if err != nil || got != want {
		t.Errorf("Await = %+v, %v; want %+v, nil", got, err, want)
	}
	if _, err := os.Stat(filepath.Join(dir, ticket+".result")); !os.IsNotExist(err) {
		t.Errorf("result file left behind: %v", err)
	}
}

func TestNoAnswerUsesUpTheTicket(t *testing.T) {
	t.Parallel()
	dir, now := t.TempDir(), time.Now()
	ticket := newTicket(t, dir, now)
	if _, err := handoff.Await(context.Background(), dir, ticket, 100*time.Millisecond); !errors.Is(err, handoff.ErrNoAnswer) {
		t.Fatalf("Await error = %v, want ErrNoAnswer", err)
	}
	if err := handoff.Redeem(dir, ticket, now); !errors.Is(err, handoff.ErrInvalid) {
		t.Errorf("Redeem after no answer error = %v, want ErrInvalid", err)
	}
}

func TestWriteResultRefusesOtherNames(t *testing.T) {
	t.Parallel()
	if err := handoff.WriteResult(t.TempDir(), "../escape", handoff.Result{}); !errors.Is(err, handoff.ErrInvalid) {
		t.Errorf("WriteResult error = %v, want ErrInvalid", err)
	}
}

func TestStaleTicketsAreRemoved(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	old := newTicket(t, dir, time.Now())
	past := time.Now().Add(-time.Minute)
	if err := os.Chtimes(filepath.Join(dir, old), past, past); err != nil {
		t.Fatal(err)
	}
	newTicket(t, dir, time.Now())
	if _, err := os.Stat(filepath.Join(dir, old)); !os.IsNotExist(err) {
		t.Errorf("stale ticket still there: %v", err)
	}
}
