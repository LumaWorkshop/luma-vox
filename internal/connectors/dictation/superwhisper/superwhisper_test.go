package superwhisper

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/lumaworkshop/luma-vox/internal/core"
	"github.com/lumaworkshop/luma-vox/internal/runner"
	"github.com/lumaworkshop/luma-vox/internal/runner/runnertest"
)

// now is the fixed time the tests run at.
var now = time.Unix(1797040335, 0)

// newTest returns a connector reading recordings from a temporary
// appFolderDirectory, and that directory's recordings folder.
func newTest(t *testing.T) (*Connector, *runnertest.Fake, string) {
	t.Helper()
	base := t.TempDir()
	fake := &runnertest.Fake{}
	fake.OnOutput("defaults read com.superduper.superwhisper appFolderDirectory", base+"\n")
	c := New(fake)
	c.now = func() time.Time { return now }
	c.home = func() (string, error) { return "/Users/you", nil }
	return c, fake, filepath.Join(base, "superwhisper", "recordings")
}

// recording writes a recording started at the given time. A negative
// duration leaves meta.json out; audioAge < 0 leaves output.ogg out.
func recording(t *testing.T, dir string, started time.Time, duration float64, audioAge time.Duration) {
	t.Helper()
	path := filepath.Join(dir, strconv.FormatInt(started.Unix(), 10))
	if err := os.MkdirAll(path, 0o700); err != nil {
		t.Fatal(err)
	}
	if duration >= 0 {
		meta := []byte(`{"kind":"dictation","duration":` + strconv.FormatFloat(duration, 'f', -1, 64) + `,"result":""}`)
		if err := os.WriteFile(filepath.Join(path, "meta.json"), meta, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if audioAge >= 0 {
		audio := filepath.Join(path, "output.ogg")
		if err := os.WriteFile(audio, []byte("ogg"), 0o600); err != nil {
			t.Fatal(err)
		}
		mtime := now.Add(-audioAge)
		if err := os.Chtimes(audio, mtime, mtime); err != nil {
			t.Fatal(err)
		}
	}
}

func TestRecording(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		setup func(t *testing.T, dir string)
		want  core.Status
	}{
		{"no recordings yet", func(*testing.T, string) {}, core.StatusOff},
		{"newest finished", func(t *testing.T, dir string) {
			t.Helper()
			recording(t, dir, now.Add(-time.Hour), 2153, time.Hour)
		}, core.StatusOff},
		{"newest still recording", func(t *testing.T, dir string) {
			t.Helper()
			recording(t, dir, now.Add(-time.Hour), 2153, time.Hour)
			recording(t, dir, now.Add(-5*time.Second), 0, 200*time.Millisecond)
		}, core.StatusOn},
		{"just started, files not written yet", func(t *testing.T, dir string) {
			t.Helper()
			recording(t, dir, now.Add(-time.Second), -1, -1)
		}, core.StatusOn},
		{"duration 0 but audio stopped growing", func(t *testing.T, dir string) {
			t.Helper()
			recording(t, dir, now.Add(-time.Minute), 0, time.Minute)
		}, core.StatusUnknown},
		{"old folder with no meta", func(t *testing.T, dir string) {
			t.Helper()
			recording(t, dir, now.Add(-time.Minute), -1, -1)
		}, core.StatusUnknown},
		{"older unfinished recording is ignored", func(t *testing.T, dir string) {
			t.Helper()
			recording(t, dir, now.Add(-time.Hour), 0, time.Hour)
			recording(t, dir, now.Add(-time.Minute), 3153, time.Minute)
		}, core.StatusOff},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			c, _, dir := newTest(t)
			tt.setup(t, dir)
			got, err := c.Recording(t.Context())
			if err != nil {
				t.Fatalf("Recording error = %v, want nil", err)
			}
			if got != tt.want {
				t.Errorf("Recording = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestRecordingsDirFallsBackToDocuments(t *testing.T) {
	t.Parallel()
	fake := &runnertest.Fake{}
	fake.On("defaults read com.superduper.superwhisper appFolderDirectory", runner.Result{ExitCode: 1}, nil)
	c := New(fake)
	c.home = func() (string, error) { return "/Users/you", nil }
	got, err := c.recordingsDir(t.Context())
	if err != nil {
		t.Fatalf("recordingsDir error = %v, want nil", err)
	}
	if want := "/Users/you/Documents/superwhisper/recordings"; got != want {
		t.Errorf("recordingsDir = %q, want %q", got, want)
	}
}

func TestStartAndStopOpenLinksInTheBackground(t *testing.T) {
	t.Parallel()
	c, fake, _ := newTest(t)
	fake.OnOutput("open -g superwhisper://record/start", "")
	fake.OnOutput("open -g superwhisper://record/stop", "")
	if err := c.Start(t.Context()); err != nil {
		t.Fatalf("Start error = %v, want nil", err)
	}
	if err := c.Stop(t.Context()); err != nil {
		t.Fatalf("Stop error = %v, want nil", err)
	}
	want := []string{"open -g superwhisper://record/start", "open -g superwhisper://record/stop"}
	if got := fake.Calls(); !slices.Equal(got, want) {
		t.Errorf("calls = %v, want %v", got, want)
	}
}

// The output open gives on macOS 27 when no app handles a link.
const noHandler = "No application knows how to open URL superwhisper://record/start " +
	"(Error Domain=NSOSStatusErrorDomain Code=-10814 \"kLSApplicationNotFoundErr: " +
	"E.g. no application claims the file\").\n"

func TestStartWithoutSuperwhisperIsNotSetUp(t *testing.T) {
	t.Parallel()
	c, fake, _ := newTest(t)
	fake.On("open -g superwhisper://record/start", runner.Result{Stderr: []byte(noHandler), ExitCode: 1}, nil)
	err := c.Start(t.Context())
	if !errors.Is(err, core.ErrNotSetUp) {
		t.Errorf("Start error = %v, want ErrNotSetUp", err)
	}
}

func TestStartWhenOpenFailsOtherwise(t *testing.T) {
	t.Parallel()
	c, fake, _ := newTest(t)
	fake.On("open -g superwhisper://record/start", runner.Result{Stderr: []byte("something else\n"), ExitCode: 1}, nil)
	if err := c.Start(t.Context()); !errors.Is(err, core.ErrSwitchFailed) {
		t.Errorf("Start error = %v, want ErrSwitchFailed", err)
	}
}

func TestRunning(t *testing.T) {
	t.Parallel()
	for code, want := range map[int]bool{0: true, 1: false} {
		fake := &runnertest.Fake{}
		fake.On("pgrep -x superwhisper", runner.Result{ExitCode: code}, nil)
		if got, err := New(fake).Running(t.Context()); got != want || err != nil {
			t.Errorf("pgrep exit %d: Running = %v, %v; want %v", code, got, err, want)
		}
	}
	fake := &runnertest.Fake{}
	fake.On("pgrep -x superwhisper", runner.Result{ExitCode: 3}, nil)
	if _, err := New(fake).Running(t.Context()); err == nil {
		t.Error("pgrep exit 3: want an error")
	}
}

func TestLaunchAndQuit(t *testing.T) {
	t.Parallel()
	fake := &runnertest.Fake{}
	fake.On("open -g -b com.superduper.superwhisper", runner.Result{}, nil)
	fake.On(`osascript -e tell application id "com.superduper.superwhisper" to quit`, runner.Result{}, nil)
	c := New(fake)
	if err := c.Launch(t.Context()); err != nil {
		t.Errorf("Launch error = %v", err)
	}
	if err := c.Quit(t.Context()); err != nil {
		t.Errorf("Quit error = %v", err)
	}

	missing := &runnertest.Fake{}
	missing.On("open -g -b com.superduper.superwhisper", runner.Result{ExitCode: 1, Stderr: []byte("Unable to find application\n")}, nil)
	if err := New(missing).Launch(t.Context()); !errors.Is(err, core.ErrNotSetUp) {
		t.Errorf("Launch without the app error = %v, want ErrNotSetUp", err)
	}
}
