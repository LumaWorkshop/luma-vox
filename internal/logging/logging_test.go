package logging_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/lumaworkshop/luma-vox/internal/logging"
)

func TestWriteAppendsOneLinePerRun(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	runs := []logging.Run{
		{Command: "vox command", Source: "link", Exit: 0, Duration: 182 * time.Millisecond,
			Outcome: "Back to commands", Details: []string{"Superwhisper stopped", "Voice Control in Command Mode"}},
		{Command: "vox dictate", Source: "terminal", Exit: 5, Outcome: "Another switch is in progress"},
	}
	for _, r := range runs {
		if err := logging.Write(t.Context(), dir, r); err != nil {
			t.Fatalf("Write error = %v", err)
		}
	}
	data, err := os.ReadFile(filepath.Join(dir, "activity.log")) //nolint:gosec // G304: a test's temporary folder.
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(lines) != 2 {
		t.Fatalf("log has %d lines, want 2:\n%s", len(lines), data)
	}
	for _, want := range []string{
		`cmd="vox command"`, "source=link", "exit=0", "duration=182ms",
		`outcome="Back to commands"`, `details="Superwhisper stopped; Voice Control in Command Mode"`,
	} {
		if !strings.Contains(lines[0], want) {
			t.Errorf("first line = %q, want it to contain %q", lines[0], want)
		}
	}
	if !strings.Contains(lines[1], "exit=5") || strings.Contains(lines[1], "details=") {
		t.Errorf("second line = %q, want exit=5 and no details", lines[1])
	}
	if strings.Contains(lines[0], "level=") || strings.Contains(lines[0], "msg=") {
		t.Errorf("line carries level or msg: %q", lines[0])
	}
}

func TestWriteMovesALargeLogAside(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	path := filepath.Join(dir, "activity.log")
	if err := os.WriteFile(path, []byte(strings.Repeat("x", 600*1024)), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := logging.Write(t.Context(), dir, logging.Run{Command: "vox command"}); err != nil {
		t.Fatalf("Write error = %v", err)
	}
	if info, err := os.Stat(path + ".1"); err != nil || info.Size() < 600*1024 {
		t.Errorf("old log not moved to activity.log.1: %v", err)
	}
	if info, err := os.Stat(path); err != nil || info.Size() > 1024 {
		t.Errorf("new log should hold only the new line; stat %v, err %v", info, err)
	}
}

func TestWriteFailsQuietlyWhereItCantWrite(t *testing.T) {
	t.Parallel()
	file := filepath.Join(t.TempDir(), "not-a-dir")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := logging.Write(t.Context(), file, logging.Run{}); err == nil {
		t.Error("Write into a file as if it were a directory: error = nil, want an error")
	}
}

func TestWriteLogsPhrases(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	runs := []logging.Run{
		{Command: "vox link vox://over", Removed: "Boomer over.", RemovedBy: "misheard-ending", Tail: "three. Boomer over."},
		{Command: "vox link vox://over", Kept: "jungle Boomer over."},
	}
	for _, r := range runs {
		if err := logging.Write(t.Context(), dir, r); err != nil {
			t.Fatal(err)
		}
	}
	data, err := os.ReadFile(filepath.Join(dir, "activity.log")) //nolint:gosec // G304: a test's temporary folder.
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	for i, want := range []string{
		`removed="Boomer over." by=misheard-ending tail="three. Boomer over."`,
		`kept="jungle Boomer over."`,
	} {
		if !strings.HasSuffix(lines[i], want) {
			t.Errorf("line %d = %q, want it to end with %q", i, lines[i], want)
		}
	}
}
