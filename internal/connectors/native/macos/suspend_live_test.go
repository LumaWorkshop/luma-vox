package macos

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lumaworkshop/luma-vox/internal/runner"
)

// TestSuspendScriptLive runs the suspend script for real against a throwaway
// settings domain and a made-up catalogue. It runs only with VOX_LIVE_TESTS=1,
// on a Mac, and never touches Voice Control's settings.
func TestSuspendScriptLive(t *testing.T) {
	if os.Getenv("VOX_LIVE_TESTS") != "1" {
		t.Skip("set VOX_LIVE_TESTS=1 to run")
	}
	const domain = "com.lumaworkshop.vox-suspend-test"
	script := strings.Replace(suspendScript, CommandsDomain, domain, 1)
	defaults := func(args ...string) string {
		out, _ := exec.CommandContext(t.Context(), "defaults", args...).CombinedOutput() //nolint:gosec // G204: the test's own fixed arguments.
		return strings.TrimSpace(string(out))
	}
	defaults("delete", domain)
	t.Cleanup(func() { defaults("delete", domain) })

	cat := filepath.Join(t.TempDir(), "en.lproj")
	if err := os.MkdirAll(cat, 0o700); err != nil {
		t.Fatal(err)
	}
	catalogue := `{ "System.Plain" = "a"; "System.Had" = "b"; "System.Changed" = "c"; "System.Mac_OSX" = "d"; }`
	if err := os.WriteFile(filepath.Join(cat, "CommandStrings.strings"), []byte(catalogue), 0o600); err != nil {
		t.Fatal(err)
	}
	defaults("write", domain, "System.Had", "-dict", "Enabled", "0", "Other", "1") // text values, as System Settings writes
	defaults("write", domain, "Custom.1", "-dict", "Enabled", "-bool", "true")     // the person's own: no links
	defaults("write", domain, "Custom.2",                                          // Vox's: opens a vox:// link
		"<dict><key>CustomURLStringList</key><array><string>vox://dictate</string></array><key>Enabled</key><true/></dict>")

	run := func(args ...string) string {
		res, err := runner.Runner{}.Run(t.Context(), "osascript", append([]string{"-l", "JavaScript", "-e", script}, args...)...)
		if err != nil || res.ExitCode != 0 {
			t.Fatalf("script %v: %v %s", args, err, res.Stderr)
		}
		return strings.TrimSpace(string(res.Stdout))
	}
	snap := filepath.Join(t.TempDir(), "snap.plist")
	if got := run("count", filepath.Dir(cat)); got != "5" {
		t.Errorf("count = %q, want 5 (4 plus System.Mac)", got)
	}
	before := defaults("export", domain, "-")

	if got := run("suspend", snap, filepath.Dir(cat)); got != "suspended 6" {
		t.Fatalf("suspend = %q, want 6 ids (4, System.Mac and the person's Custom.1)", got)
	}
	if got := defaults("read", domain, "Custom.1"); !strings.Contains(got, "Enabled = 0") {
		t.Errorf("after suspend, the person's own command = %q, want it off", got)
	}
	if got := defaults("read", domain, "Custom.2"); !strings.Contains(got, "Enabled = 1") {
		t.Errorf("after suspend, Vox's own command = %q, want it left on", got)
	}
	if got := run("suspend", snap, filepath.Dir(cat)); got != "already" {
		t.Errorf("second suspend = %q, want already", got)
	}
	for _, k := range []string{"System.Plain", "System.Had", "System.Changed", "System.Mac_OSX", "System.Mac"} {
		if got := defaults("read", domain, k); !strings.Contains(got, "Enabled = 0") {
			t.Errorf("after suspend, %s = %q, want Enabled = 0", k, got)
		}
	}
	if got := defaults("read", domain, "System.Had"); !strings.Contains(got, "Other = 1") {
		t.Errorf("suspend dropped System.Had's other setting: %q", got)
	}
	defaults("write", domain, "System.Changed", "-dict", "Enabled", "-bool", "true") // the person changes one

	if got := run("resume", snap); got != "resumed 2 3 1" {
		t.Errorf("resume = %q, want 2 put back, 3 removed, 1 kept", got)
	}
	if got := defaults("read", domain, "System.Changed"); !strings.Contains(got, "Enabled = 1") {
		t.Errorf("resume overwrote the person's change: %q", got)
	}
	defaults("delete", domain, "System.Changed")
	if after := defaults("export", domain, "-"); after != before {
		t.Errorf("after resume the settings differ:\nbefore %s\nafter %s", before, after)
	}
	if got := run("resume", snap); got != "not suspended" {
		t.Errorf("second resume = %q, want not suspended", got)
	}
}
