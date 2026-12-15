// Package helper installs and runs vox-helper, the small program that does
// the native work vox can't do from Go: on macOS, the clipboard and pressing
// keys (ADR-0028). The helper is built into vox for its platform (ADR-0029).
package helper

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/lumaworkshop/luma-vox/internal/runner"
)

// ErrNotAllowed means the helper wasn't allowed to do what was asked, such as
// press keys without the Accessibility permission.
var ErrNotAllowed = errors.New("not allowed")

// ErrNoHelper means this platform has no helper built in.
var ErrNoHelper = errors.New("no helper for this platform")

// commandRunner is what the helper needs from the runner.
type commandRunner interface {
	Run(ctx context.Context, name string, args ...string) (runner.Result, error)
}

// Install writes the built-in helper to dir/vox-helper, if it isn't already
// there unchanged, and says whether it was created, updated or unchanged.
func Install(dir string, dryRun bool) (path, verb string, err error) {
	if len(binary) == 0 {
		return "", "", ErrNoHelper
	}
	path = filepath.Join(dir, "vox-helper")
	current, err := os.ReadFile(path) //nolint:gosec // G304: Vox's own install folder.
	switch {
	case err == nil && bytes.Equal(current, binary):
		return path, "unchanged", nil
	case err == nil:
		verb = "updated"
	case errors.Is(err, os.ErrNotExist):
		verb = "created"
	default:
		return "", "", err
	}
	if dryRun {
		return path, verb, nil
	}
	if err := os.MkdirAll(dir, 0o755); err != nil { //nolint:gosec // G301: an ordinary folder for programs.
		return "", "", err
	}
	tmp := path + ".new"
	if err := os.WriteFile(tmp, binary, 0o755); err != nil { //nolint:gosec // G306: a program must be executable.
		return "", "", err
	}
	if err := os.Rename(tmp, path); err != nil {
		return "", "", err
	}
	return path, verb, nil
}

// Helper runs the installed helper.
type Helper struct {
	Run  commandRunner
	Path string
}

// SaveClipboard saves everything on the clipboard to file and returns the
// clipboard's change count.
func (h Helper) SaveClipboard(ctx context.Context, file string) (int, error) {
	return h.count(ctx, "clipboard", "save", file)
}

// SetText puts the text in file on the clipboard and returns the change count.
// Text is passed in a file so it never appears in the process list.
func (h Helper) SetText(ctx context.Context, file string) (int, error) {
	return h.count(ctx, "clipboard", "set-text", file)
}

// RestoreClipboard puts the clipboard saved in file back, only if the change
// count is still count, and reports whether it did.
func (h Helper) RestoreClipboard(ctx context.Context, file string, count int) (bool, error) {
	out, err := h.output(ctx, "clipboard", "restore", file, strconv.Itoa(count))
	return out == "restored", err
}

// Paste presses Command-V.
func (h Helper) Paste(ctx context.Context) error {
	_, err := h.output(ctx, "paste")
	return err
}

// Accessibility reports whether the helper may press keys, and with prompt
// asks macOS to show its permission prompt if not.
func (h Helper) Accessibility(ctx context.Context, prompt bool) (bool, error) {
	args := []string{"accessibility"}
	if prompt {
		args = append(args, "--prompt")
	}
	out, err := h.output(ctx, args...)
	return out == "allowed", err
}

// WindowOptions are the system-settings-window routine's settings (ADR-0041).
// An empty one leaves the helper's default: hide, quit, hide.
type WindowOptions struct {
	OnStart   string // hide or show
	OnDialog  string // quit or stop
	OnDone    string // hide, show, close or restore
	QuitFirst bool   // quit a running System Settings first
}

// SettingsWindowVoiceControl switches Voice Control on or off with the switch
// on System Settings' Voice Control page, and reports what it did: "pressed",
// "already" (the switch was already right) or "stopped" (a dialog was open
// and o.OnDialog is stop).
func (h Helper) SettingsWindowVoiceControl(ctx context.Context, on bool, o WindowOptions) (string, error) {
	want := "off"
	if on {
		want = "on"
	}
	args := []string{"settings-window", "voice-control", want}
	for _, opt := range []struct{ flag, value string }{
		{"--on-start", o.OnStart}, {"--on-dialog", o.OnDialog}, {"--on-done", o.OnDone},
	} {
		if opt.value != "" {
			args = append(args, opt.flag, opt.value)
		}
	}
	if o.QuitFirst {
		args = append(args, "--quit-first")
	}
	return h.output(ctx, args...)
}

func (h Helper) count(ctx context.Context, args ...string) (int, error) {
	out, err := h.output(ctx, args...)
	if err != nil {
		return 0, err
	}
	n, err := strconv.Atoi(out)
	if err != nil {
		return 0, fmt.Errorf("vox-helper %s: unexpected output %q", strings.Join(args, " "), out)
	}
	return n, nil
}

func (h Helper) output(ctx context.Context, args ...string) (string, error) {
	res, err := h.Run.Run(ctx, h.Path, args...)
	if err != nil {
		return "", fmt.Errorf("vox-helper %s: %w", args[0], err)
	}
	msg := strings.TrimSpace(string(res.Stderr))
	switch res.ExitCode {
	case 0:
		return strings.TrimSpace(string(res.Stdout)), nil
	case 3:
		return "", fmt.Errorf("vox-helper %s: %s: %w", args[0], msg, ErrNotAllowed)
	default:
		return "", fmt.Errorf("vox-helper %s exited %d: %s", args[0], res.ExitCode, msg)
	}
}

// Remove deletes dir/vox-helper, and says whether it was removed or was
// already gone (unchanged).
func Remove(dir string, dryRun bool) (path, verb string, err error) {
	path = filepath.Join(dir, "vox-helper")
	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		return path, "unchanged", nil
	}
	if dryRun {
		return path, "removed", nil
	}
	return path, "removed", os.Remove(path)
}
