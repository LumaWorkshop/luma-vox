package superwhisper

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ModeKey is the key of the Superwhisper mode Vox manages (ADR-0027): no
// spaces, since Superwhisper can't switch to a key with one.
const ModeKey = "vox"

// ModeTemplateVersion is the version of the Vox mode template. Bump it when
// modeOverlay changes, so setup rebuilds installed modes; a test checks this.
const ModeTemplateVersion = "1"

// modeOverlay is what Vox sets on top of the person's Default mode: its own
// key and name, Superwhisper's pasting off so Vox can trim and paste
// (ADR-0026), and nothing that switches modes or rewrites text on its own.
var modeOverlay = map[string]any{
	"key":                          ModeKey,
	"name":                         "Vox",
	"description":                  "Managed by Vox. Changes made here are replaced by vox setup.",
	"autoPaste":                    false,
	"activationApps":               []any{},
	"activationSites":              []any{},
	"prompt":                       "",
	"promptExamples":               []any{},
	"languageModelID":              "",
	"contextFromActiveApplication": false,
	"contextFromClipboard":         false,
	"contextFromSelection":         false,
	"realtimeOutput":               false,
	"script":                       "",
	"scriptEnabled":                false,
}

// baseFields are what the Vox mode keeps from the person's Default mode, so
// it transcribes as their Superwhisper already does.
var baseFields = []string{"voiceModelID", "language", "literalPunctuation", "autocapitalizeInsert", "translateToEnglish"}

// ModeRecord is what Vox remembers about the mode it wrote, in its own state
// folder rather than Superwhisper's (ADR-0027).
type ModeRecord struct {
	TemplateVersion     string `json:"template_version"`
	SuperwhisperVersion string `json:"superwhisper_version"`
	Fingerprint         string `json:"fingerprint"`      // of the mode file as written
	BaseFingerprint     string `json:"base_fingerprint"` // of the Default mode fields it kept
}

// InstallMode writes the Vox mode into Superwhisper's modes folder if it is
// missing, was edited, or was made from an older template, Superwhisper
// version or Default mode, and records what it wrote in stateDir. It says
// whether it created, updated or left the mode unchanged.
func (c *Connector) InstallMode(ctx context.Context, stateDir string, dryRun bool) (path, verb string, err error) {
	dir, err := c.appFolder(ctx)
	if err != nil {
		return "", "", err
	}
	modes := filepath.Join(dir, "superwhisper", "modes")
	path = filepath.Join(modes, ModeKey+".json")

	base, err := readJSON(filepath.Join(modes, "default.json"))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return "", "", fmt.Errorf("reading Superwhisper's Default mode: %w", err)
	}
	mode := map[string]any{}
	for k, v := range base {
		mode[k] = v
	}
	for k, v := range modeOverlay {
		mode[k] = v
	}
	data, err := json.MarshalIndent(mode, "", "  ")
	if err != nil {
		return "", "", err
	}
	want := ModeRecord{
		TemplateVersion:     ModeTemplateVersion,
		SuperwhisperVersion: c.version(ctx),
		Fingerprint:         fingerprint(data),
		BaseFingerprint:     baseFingerprint(base),
	}

	records := readRecords(stateDir)
	current, readErr := os.ReadFile(path) //nolint:gosec // G304: Superwhisper's modes folder.
	switch {
	case errors.Is(readErr, os.ErrNotExist):
		verb = "created"
	case readErr != nil:
		return "", "", readErr
	case records[ModeKey] == want && contentFingerprint(current) == want.Fingerprint:
		return path, "unchanged", nil
	default:
		verb = "updated"
	}
	if dryRun {
		return path, verb, nil
	}
	if err := os.MkdirAll(modes, 0o755); err != nil { //nolint:gosec // G301: Superwhisper's own folder.
		return "", "", err
	}
	if err := os.WriteFile(path, data, 0o644); err != nil { //nolint:gosec // G306: Superwhisper reads it.
		return "", "", err
	}
	records[ModeKey] = want
	return path, verb, writeRecords(stateDir, records)
}

// appFolder is Superwhisper's appFolderDirectory setting, or Documents.
func (c *Connector) appFolder(ctx context.Context) (string, error) {
	dir, err := c.recordingsDir(ctx)
	if err != nil {
		return "", err
	}
	return filepath.Dir(filepath.Dir(dir)), nil
}

// Version is the installed Superwhisper's version, or "unknown".
func (c *Connector) Version(ctx context.Context) string { return c.version(ctx) }

func (c *Connector) version(ctx context.Context) string {
	res, err := c.run.Run(ctx, "defaults", "read", "/Applications/superwhisper.app/Contents/Info", "CFBundleShortVersionString")
	if v := strings.TrimSpace(string(res.Stdout)); err == nil && res.ExitCode == 0 && v != "" {
		return v
	}
	return "unknown"
}

func fingerprint(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:8])
}

func baseFingerprint(base map[string]any) string {
	kept := map[string]any{}
	for _, k := range baseFields {
		kept[k] = base[k]
	}
	data, _ := json.Marshal(kept) // map keys are sorted, so this is stable
	return fingerprint(data)
}

func readJSON(path string) (map[string]any, error) {
	data, err := os.ReadFile(path) //nolint:gosec // G304: Superwhisper's modes folder.
	if err != nil {
		return nil, err
	}
	var m map[string]any
	return m, json.Unmarshal(data, &m)
}

const recordsFile = "superwhisper-modes.json"

func readRecords(stateDir string) map[string]ModeRecord {
	records := map[string]ModeRecord{}
	data, err := os.ReadFile(filepath.Join(stateDir, recordsFile)) //nolint:gosec // G304: Vox's state folder.
	if err == nil {
		_ = json.Unmarshal(data, &records) // an unreadable record just means rebuilding
	}
	return records
}

func writeRecords(stateDir string, records map[string]ModeRecord) error {
	if err := os.MkdirAll(stateDir, 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(records, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(stateDir, recordsFile), data, 0o600)
}

// contentFingerprint fingerprints a mode file by its content, laid out the
// way InstallMode writes it, so Superwhisper rewriting the file in its own
// format, which it does when it starts, doesn't count as a change, while an
// edit does. A file that isn't JSON fingerprints as itself.
func contentFingerprint(data []byte) string {
	var m map[string]any
	if json.Unmarshal(data, &m) != nil {
		return fingerprint(data)
	}
	canonical, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return fingerprint(data)
	}
	return fingerprint(canonical)
}

// RemoveMode deletes Vox's mode and its record. If Superwhisper is in that
// mode, it first switches to the Default mode, so Superwhisper isn't left in a
// mode that's gone, and says so with switched. verb is removed, or unchanged
// when the mode was already gone.
func (c *Connector) RemoveMode(ctx context.Context, stateDir string, dryRun bool) (path, verb string, switched bool, err error) {
	dir, err := c.appFolder(ctx)
	if err != nil {
		return "", "", false, err
	}
	path = filepath.Join(dir, "superwhisper", "modes", ModeKey+".json")
	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		return path, "unchanged", false, nil
	}
	if active, err := c.ActiveMode(ctx); err == nil && active == ModeKey {
		switched = true
		if !dryRun {
			if err := c.SwitchMode(ctx, "default"); err != nil {
				return path, "", false, err
			}
		}
	}
	if dryRun {
		return path, "removed", switched, nil
	}
	if err := os.Remove(path); err != nil {
		return path, "", switched, err
	}
	records := readRecords(stateDir)
	delete(records, ModeKey)
	if len(records) == 0 {
		err := os.Remove(filepath.Join(stateDir, recordsFile))
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return path, "removed", switched, err
		}
		return path, "removed", switched, nil
	}
	return path, "removed", switched, writeRecords(stateDir, records)
}
