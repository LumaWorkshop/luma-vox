package macos

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/lumaworkshop/luma-vox/internal/core"
	"github.com/lumaworkshop/luma-vox/internal/runner"
	"github.com/lumaworkshop/luma-vox/internal/runner/runnertest"
)

func TestCommandMode(t *testing.T) {
	t.Parallel()
	line := strings.Join([]string{"osascript", "-l", "JavaScript", "-e", setModeScript, "NoDictation", "1.5"}, " ")
	tests := []struct {
		name    string
		res     runner.Result
		want    bool
		wantErr bool
	}{
		{"Voice Control answers", runner.Result{Stdout: []byte("changed\n")}, true, false},
		{"no answer", runner.Result{Stdout: []byte("no-reply\n")}, false, false},
		{"script fails", runner.Result{Stderr: []byte("execution error: something broke\n"), ExitCode: 1}, false, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			fake := &runnertest.Fake{}
			fake.On(line, tt.res, nil)
			got, err := New(fake).CommandMode(t.Context(), 1500*time.Millisecond)
			if (err != nil) != tt.wantErr {
				t.Fatalf("CommandMode error = %v, want error %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("CommandMode = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestStatus(t *testing.T) {
	t.Parallel()
	enabled := "defaults read com.apple.Accessibility CommandAndControlEnabled"
	asleep := "defaults read com.apple.speech.recognition.AppleSpeechRecognition.prefs CACPersistentSleepState"
	unset := runner.Result{Stderr: []byte("does not exist\n"), ExitCode: 1}
	tests := []struct {
		name            string
		enabled, asleep runner.Result
		want            core.Status
	}{
		{"on", runner.Result{Stdout: []byte("1\n")}, runner.Result{Stdout: []byte("0\n")}, core.StatusOn},
		{"asleep", runner.Result{Stdout: []byte("1\n")}, runner.Result{Stdout: []byte("1\n")}, core.StatusAsleep},
		{"off", runner.Result{Stdout: []byte("0\n")}, runner.Result{}, core.StatusOff},
		{"never set", unset, runner.Result{}, core.StatusUnknown},
		{"sleep not set", runner.Result{Stdout: []byte("1\n")}, unset, core.StatusUnknown},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			fake := &runnertest.Fake{}
			fake.On(enabled, tt.enabled, nil)
			fake.On(asleep, tt.asleep, nil)
			got, err := New(fake).Status(t.Context())
			if err != nil || got != tt.want {
				t.Errorf("Status = %q, %v; want %q", got, err, tt.want)
			}
		})
	}
}

func TestCustomCommands(t *testing.T) {
	t.Parallel()
	line := strings.Join([]string{"osascript", "-l", "JavaScript", "-e", customCommandsScript}, " ")
	fake := &runnertest.Fake{}
	fake.On(line, runner.Result{Stdout: []byte(`[{"phrases":["luma over"],"type":"URL","links":["vox://over"],"enabled":true}]` + "\n")}, nil)
	got, err := New(fake).CustomCommands(t.Context())
	if err != nil || len(got) != 1 || got[0].Phrases[0] != "luma over" || got[0].Links[0] != "vox://over" || !got[0].Enabled {
		t.Errorf("CustomCommands = %+v, %v", got, err)
	}
	fake = &runnertest.Fake{}
	fake.On(line, runner.Result{ExitCode: 1, Stderr: []byte("boom")}, nil)
	if _, err := New(fake).CustomCommands(t.Context()); err == nil {
		t.Error("a failing script: want an error")
	}
}

func TestWriteAndDeleteCommands(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 12, 12, 21, 5, 0, 0, time.UTC)
	key := NewCommandKey(now, 1)
	if key != "Custom.818802300.000001" {
		t.Errorf("NewCommandKey = %q", key)
	}
	fake := &runnertest.Fake{}
	value := "<dict><key>CustomCommands</key><dict><key>en_US</key><array><string>luma &amp; co dictate</string></array></dict>" +
		"<key>CustomFileNameList</key><array><string></string></array><key>CustomModifyDate</key><date>2026-12-12T21:05:00Z</date>" +
		"<key>CustomScope</key><string>com.apple.speech.SystemWideScope</string><key>CustomType</key><string>URL</string>" +
		"<key>CustomURLStringList</key><array><string>vox://dictate</string></array><key>Enabled</key><true/></dict>"
	fake.On(strings.Join([]string{"defaults", "write", CommandsDomain, key, value}, " "), runner.Result{}, nil)
	fake.On("defaults delete "+CommandsDomain+" "+key, runner.Result{}, nil)
	fake.On("defaults export "+CommandsDomain+" /tmp/b.plist", runner.Result{ExitCode: 1, Stderr: []byte("nope")}, nil)
	vc := New(fake)
	if err := vc.WriteCommand(t.Context(), key, "luma & co dictate", "vox://dictate", now); err != nil {
		t.Errorf("WriteCommand error = %v", err)
	}
	if err := vc.DeleteCommand(t.Context(), key); err != nil {
		t.Errorf("DeleteCommand error = %v", err)
	}
	if err := vc.ExportCommands(t.Context(), "/tmp/b.plist"); err == nil || !strings.Contains(err.Error(), "nope") {
		t.Errorf("ExportCommands failing = %v, want the error", err)
	}
}

// plistOf is an XML property list of a dictionary whose entries are keys,
// each holding a dictionary with a key of its own.
func plistOf(keys ...string) string {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n<plist version=\"1.0\">\n<dict>\n")
	for _, k := range keys {
		b.WriteString("\t<key>" + k + "</key>\n\t<dict><key>Enabled</key><false/></dict>\n")
	}
	b.WriteString("</dict>\n</plist>\n")
	return b.String()
}

func TestTopLevelKeys(t *testing.T) {
	t.Parallel()
	got, err := topLevelKeys([]byte(plistOf("Custom.1", "System.Find")))
	if err != nil || !slices.Equal(got, []string{"Custom.1", "System.Find"}) {
		t.Errorf("topLevelKeys = %v, %v; want the two top-level keys only", got, err)
	}
	if _, err := topLevelKeys([]byte("<plist><dict><key>a</key>")); err == nil {
		t.Error("topLevelKeys of a cut-off list error = nil, want an error")
	}
}

func TestImportCommandsDeletesWhatTheBackupDoesNotHold(t *testing.T) {
	t.Parallel()
	fake := &runnertest.Fake{}
	fake.OnOutput("plutil -convert xml1 -o - /b.plist", plistOf("Custom.1", "System.Find"))
	fake.OnOutput("defaults export "+CommandsDomain+" -", plistOf("Custom.1", "Custom.2", "System.Find", "System.ShowNumbers"))
	fake.On("defaults import "+CommandsDomain+" /b.plist", runner.Result{}, nil)
	fake.On("defaults delete "+CommandsDomain+" Custom.2", runner.Result{}, nil)
	fake.On("defaults delete "+CommandsDomain+" System.ShowNumbers", runner.Result{}, nil)
	if err := New(fake).ImportCommands(t.Context(), "/b.plist"); err != nil {
		t.Fatalf("ImportCommands error = %v", err)
	}
	var deleted []string
	imported := -1
	for i, c := range fake.Calls() {
		if strings.HasPrefix(c, "defaults import") {
			imported = i
		}
		if strings.HasPrefix(c, "defaults delete") {
			deleted = append(deleted, c[strings.LastIndex(c, " ")+1:])
			if imported < 0 {
				t.Errorf("deleted %s before importing", c)
			}
		}
	}
	if !slices.Equal(deleted, []string{"Custom.2", "System.ShowNumbers"}) {
		t.Errorf("deleted %v, want Custom.2 and System.ShowNumbers", deleted)
	}
}
