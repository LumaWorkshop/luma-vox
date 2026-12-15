package cli

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/lumaworkshop/luma-vox/internal/connectors/native/macos"
	"github.com/lumaworkshop/luma-vox/internal/core"
)

// fakeSuspender suspends by writing the snapshot file, as the real one does,
// so isSuspended reads it the same way.
type fakeSuspender struct{ resumed int }

func (f *fakeSuspender) Suspend(_ context.Context, dir string) (int, bool, error) {
	if macos.Suspended(dir) {
		return 0, true, nil
	}
	return 705, false, os.WriteFile(macos.SuspendSnapshot(dir), nil, 0o600)
}

func (f *fakeSuspender) CatalogueCount(context.Context) (int, error) { return 708, nil }

func (f *fakeSuspender) Resume(_ context.Context, dir string) (macos.ResumeResult, bool, error) {
	if !macos.Suspended(dir) {
		return macos.ResumeResult{}, false, nil
	}
	f.resumed++
	return macos.ResumeResult{Put: 23, Removed: 682}, true, os.Remove(macos.SuspendSnapshot(dir))
}

func suspendDeps(t *testing.T, tool *fakeDictation) (deps, *fakeSuspender) {
	t.Helper()
	if tool == nil {
		tool = &fakeDictation{}
	}
	d := testDeps(t, tool)
	s := &fakeSuspender{}
	d.suspender = s
	return d, s
}

func TestSuspendAndResume(t *testing.T) {
	t.Parallel()
	d, _ := suspendDeps(t, nil)
	want := map[string]string{
		"suspend":    "Vox suspended; resume with: vox resume, or say \"luma resume\"\n",
		"suspend -v": "Vox suspended\n  Tool was already stopped\n  Recognizer's 705 built-in commands switched off; Vox's phrases still work\n  Resume with: vox resume, or say \"luma resume\"\n",
		"resume":     "Vox resumed\n",
		"resume -v":  "Vox resumed\n  Recognizer's built-in commands back as they were\n  Recognizer in Command Mode\n",
	}
	for _, args := range []string{"suspend", "suspend", "resume", "resume", "suspend -v", "resume -v"} {
		_, stderr, code := voxWith(t, d, strings.Fields(args)...)
		if code != exitDone {
			t.Errorf("vox %s exited %d", args, code)
		}
		if w, ok := want[args]; ok && stderr != w && !strings.HasPrefix(stderr, "Vox is already") && !strings.HasPrefix(stderr, "Vox isn't") {
			t.Errorf("vox %s = %q, want %q", args, stderr, w)
		}
	}
	// Twice in a row: the second changes nothing.
	voxWith(t, d, "suspend")
	if _, stderr, _ := voxWith(t, d, "suspend"); stderr != "Vox is already suspended; resume with: vox resume\n" {
		t.Errorf("second suspend = %q", stderr)
	}
	voxWith(t, d, "resume")
	if _, stderr, _ := voxWith(t, d, "resume"); stderr != "Vox isn't suspended\n" {
		t.Errorf("resume when not suspended = %q", stderr)
	}
}

func TestPhrasesWhileSuspended(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name          string
		args          []string
		wantCode      int
		stillSuspends bool
	}{
		{"typed dictate works", []string{"dictate"}, exitDone, true},
		{"dictate by phrase is ignored", []string{"link", "vox://dictate"}, exitFailed, true},
		{"over stays suspended", []string{"link", "vox://over"}, exitDone, true},
		{"vox over stays suspended", []string{"over"}, exitDone, true},
		{"command resumes", []string{"link", "vox://command"}, exitDone, false},
		{"vox command resumes", []string{"command"}, exitDone, false},
		{"resume resumes", []string{"link", "vox://resume"}, exitDone, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			d, _ := suspendDeps(t, &fakeDictation{status: core.StatusOff})
			voxWith(t, d, "suspend")
			_, stderr, code := voxWith(t, d, tt.args...)
			if code != tt.wantCode {
				t.Errorf("vox %v exited %d, want %d; %q", tt.args, code, tt.wantCode, stderr)
			}
			if got := isSuspended(d); got != tt.stillSuspends {
				t.Errorf("after vox %v, suspended = %v, want %v", tt.args, got, tt.stillSuspends)
			}
			if tt.wantCode == exitFailed && !strings.Contains(stderr, "Vox is suspended, so dictation didn't start") {
				t.Errorf("vox %v said %q, want it to say why", tt.args, stderr)
			}
		})
	}
}

func TestOffResumesFirst(t *testing.T) {
	t.Parallel()
	d, s := suspendDeps(t, nil)
	d.helper = fakeHelper{}
	d.enabler, d.dictationProcess = &fakeEnabler{on: true}, &fakeProcess{running: true}
	voxWith(t, d, "suspend")
	if _, stderr, code := voxWith(t, d, "off", "-v"); code != exitDone || !strings.HasPrefix(stderr, "Vox off\n  Recognizer's built-in commands back as they were\n") {
		t.Errorf("vox off while suspended = %d, %q; want it to resume first", code, stderr)
	}
	if isSuspended(d) || s.resumed != 1 {
		t.Errorf("vox off left Vox suspended, or resumed %d times", s.resumed)
	}
}

func TestStatusAndDoctorWhileSuspended(t *testing.T) {
	t.Parallel()
	d := readyDeps(t)
	d.suspender = &fakeSuspender{}
	app := t.TempDir() // stands in for the installed Vox app
	d.appPath = func() string { return app }
	voxWith(t, d, "suspend")
	stdout, _, _ := voxWith(t, d, "status")
	for _, want := range []string{"vox\n  status     suspended\n", "  commands   suspended; only Vox's phrases work\n"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("vox status printed:\n%s\nwant %q", stdout, want)
		}
	}
	stdout, _, code := voxWith(t, d, "doctor")
	if !strings.Contains(stdout, "[ok]       built-in commands         708 found, so vox suspend works\n") {
		t.Errorf("vox doctor didn't report the built-in commands:\n%s", stdout)
	}
	if code != exitDone || !strings.Contains(stdout, "[warning]  Vox                       suspended: Recognizer's own commands are off\n") ||
		!strings.Contains(stdout, "Fix it with: vox resume\n") {
		t.Errorf("vox doctor while suspended = %d:\n%s", code, stdout)
	}
}

func TestOnResumesFirst(t *testing.T) {
	t.Parallel()
	d, s := suspendDeps(t, nil)
	d.helper = fakeHelper{}
	d.enabler, d.dictationProcess = &fakeEnabler{on: true}, &fakeProcess{running: true}
	voxWith(t, d, "suspend")
	if _, stderr, code := voxWith(t, d, "on", "-v"); code != exitDone || !strings.HasPrefix(stderr, "Vox on\n  Recognizer's built-in commands back as they were\n") {
		t.Errorf("vox on while suspended = %d, %q; want it to resume first", code, stderr)
	}
	if isSuspended(d) || s.resumed != 1 {
		t.Errorf("vox on left Vox suspended, or resumed %d times", s.resumed)
	}
}
