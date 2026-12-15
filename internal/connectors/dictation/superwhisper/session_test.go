package superwhisper

import (
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/lumaworkshop/luma-vox/internal/runner/runnertest"
)

func writeRecording(t *testing.T, dir string, started time.Time, meta string) {
	t.Helper()
	path := filepath.Join(dir, strconv.FormatInt(started.Unix(), 10))
	if err := os.MkdirAll(path, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(path, "meta.json"), []byte(meta), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestTranscript(t *testing.T) {
	t.Parallel()
	since := now.Add(-10 * time.Second)
	tests := []struct {
		name    string
		meta    string
		started time.Time
		want    string
		wantErr bool
	}{
		{"finished", `{"duration":3000,"result":"Hello. Luma over.","llmResult":""}`, since, "Hello. Luma over.", false},
		{"prefers the language model's result", `{"duration":3000,"result":"raw","llmResult":"polished"}`, since, "polished", false},
		{"not finished", `{"duration":0,"result":""}`, since, "", true},
		{"older than this dictation", `{"duration":3000,"result":"old"}`, since.Add(-time.Minute), "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			c, _, dir := newTest(t)
			writeRecording(t, dir, tt.started, tt.meta)
			got, err := c.Transcript(t.Context(), since)
			if (err != nil) != tt.wantErr || got != tt.want {
				t.Errorf("Transcript = %q, %v; want %q, error %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestSwitchMode(t *testing.T) {
	t.Parallel()
	fake := &runnertest.Fake{}
	fake.OnOutput("defaults read com.superduper.superwhisper activeModeKey", "default\n")
	fake.OnOutput("defaults read com.superduper.superwhisper activeModeKey", "default\n")
	fake.OnOutput("defaults read com.superduper.superwhisper activeModeKey", "vox\n")
	fake.OnOutput("open -g superwhisper://mode?key=vox", "")
	if err := New(fake).SwitchMode(t.Context(), "vox"); err != nil {
		t.Fatalf("SwitchMode error = %v", err)
	}
	already := &runnertest.Fake{}
	already.OnOutput("defaults read com.superduper.superwhisper activeModeKey", "vox\n")
	if err := New(already).SwitchMode(t.Context(), "vox"); err != nil || len(already.Calls()) != 1 {
		t.Errorf("SwitchMode when already in vox: %v, calls %v; want no link opened", err, already.Calls())
	}
}
