package setup

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/lumaworkshop/luma-vox/internal/backup"
	"github.com/lumaworkshop/luma-vox/internal/helper"
	"github.com/lumaworkshop/luma-vox/internal/runner"
)

// commandRunner is what the installer needs from the runner.
type commandRunner interface {
	Run(ctx context.Context, name string, args ...string) (runner.Result, error)
}

// AppVersion is the version of the Vox app this build of vox installs. Bump
// it whenever appScript or the app's Info.plist settings change, so setup
// knows to rebuild the installed app; a test checks this.
const AppVersion = "6"

// appScript is the Vox app: it hands every vox:// link to the vox it was
// built for, which checks the link (ADR-0020). %s is that vox's path, as an
// AppleScript string.
const appScript = `on open location theURL
	do shell script quoted form of %s & " link " & quoted form of theURL
end open location
`

const lsregister = "/System/Library/Frameworks/CoreServices.framework/Frameworks/LaunchServices.framework/Support/lsregister"

// appSettings are the Info.plist entries every build of the app gets, besides
// its version and the vox it runs. Changing them needs a new AppVersion.
var appSettings = [][3]string{
	{"CFBundleIdentifier", "-string", "com.lumaworkshop.vox"},
	{"CFBundleName", "-string", "Vox"},
	{"LSBackgroundOnly", "-bool", "YES"},
	{"CFBundleURLTypes", "-json", `[{"CFBundleURLName":"Vox","CFBundleURLSchemes":["vox"]}]`},
}

// modeInstaller installs the dictation tool's Vox mode (ADR-0027).
type modeInstaller interface {
	InstallMode(ctx context.Context, stateDir string, dryRun bool) (path, verb string, err error)
}

// MacOS installs what Vox needs on macOS: Vox.app, vox-helper, the
// dictation tool's Vox mode, and Vox's phrases in Voice Control.
type MacOS struct {
	Run       commandRunner
	AppsDir   string // where the app goes: ~/Applications (ADR-0014)
	VoxPath   string // the vox the app runs, by full path
	HelperDir string // where vox-helper goes: ~/.local/share/vox/bin
	StateDir  string // where Vox records what it installed
	Modes     modeInstaller

	// Commands reads and writes Voice Control's custom commands, or is nil,
	// and then the phrases are listed to add by hand (ADR-0039).
	Commands commandStore
	// BackupInfo says what a backup records about this machine (ADR-0038).
	BackupInfo func(ctx context.Context) backup.Info
	// Now is the time, for backups and new commands; time.Now if nil.
	Now func() time.Time

	// Shortcuts installs Vox's Apple Shortcuts, or is nil (ADR-0043);
	// Notify tells the person, mid-setup, what to click, and AddWait is how
	// long to wait for them, a minute if zero.
	Shortcuts shortcutStore
	Notify    func(string)
	AddWait   time.Duration
}

// AppPath is where the Vox app is installed.
func (m MacOS) AppPath() string { return filepath.Join(m.AppsDir, "Vox.app") }

// Install builds and registers the Vox app if the installed one is missing,
// a different version, or built for a different vox; otherwise it leaves it
// alone, since each rebuild gives the app a new signature (ADR-0020). With
// dryRun it reports what it would do and changes nothing.
func (m MacOS) Install(ctx context.Context, req Request) (Report, error) {
	dryRun := req.DryRun
	rep := Report{Commands: Commands(req.Trigger, req.Aliases...), DryRun: dryRun}
	app := m.AppPath()

	verb := m.needs(ctx)
	rep.Changes = []Change{{Verb: verb, Path: app}}
	if !dryRun && verb != "unchanged" {
		if err := m.build(ctx); err != nil {
			return Report{}, err
		}
	}
	if m.HelperDir != "" {
		path, hverb, err := helper.Install(m.HelperDir, dryRun)
		if err != nil {
			return Report{}, fmt.Errorf("installing vox-helper: %w", err)
		}
		rep.Changes = append(rep.Changes, Change{Verb: hverb, Path: path})
	}
	if m.Modes != nil {
		path, mverb, err := m.Modes.InstallMode(ctx, m.StateDir, dryRun)
		if err != nil {
			return Report{}, fmt.Errorf("installing the Vox mode: %w", err)
		}
		rep.Changes = append(rep.Changes, Change{Verb: mverb, Path: path})
	}
	if err := m.installPhrases(ctx, req, &rep); err != nil {
		return Report{}, err
	}
	if m.Shortcuts != nil {
		if err := m.installShortcuts(ctx, &rep); err != nil {
			return Report{}, fmt.Errorf("installing Vox's Shortcuts: %w", err)
		}
	}
	if dryRun {
		return rep, nil
	}
	// Have the app run vox once, harmlessly, so macOS asks now, while the
	// person is at the keyboard, for what vox reads through the app, such as
	// the dictation tool's recordings in Documents.
	if err := m.must(ctx, "open", "-g", "vox://check"); err != nil {
		return Report{}, err
	}
	rep.Prompted = true
	return rep, nil
}

// needs says what Install would do to the app: created, updated or unchanged.
// An app it can't read is rebuilt.
func (m MacOS) needs(ctx context.Context) string {
	app := m.AppPath()
	if _, err := os.Stat(app); os.IsNotExist(err) {
		return "created"
	}
	version, _ := m.plistValue(ctx, "CFBundleVersion")
	path, _ := m.plistValue(ctx, "VoxPath")
	if version == AppVersion && path == m.VoxPath {
		return "unchanged"
	}
	return "updated"
}

func (m MacOS) plistValue(ctx context.Context, key string) (string, error) {
	res, err := m.Run.Run(ctx, "plutil", "-extract", key, "raw", "-o", "-",
		filepath.Join(m.AppPath(), "Contents", "Info.plist"))
	if err != nil || res.ExitCode != 0 {
		return "", fmt.Errorf("reading %s from the Vox app: %w", key, err)
	}
	return strings.TrimSpace(string(res.Stdout)), nil
}

// build makes the app in a temporary folder beside its destination, then
// swaps it in, so a failed build never leaves a broken app installed.
func (m MacOS) build(ctx context.Context) error {
	if err := os.MkdirAll(m.AppsDir, 0o755); err != nil { //nolint:gosec // G301: ~/Applications is normally readable.
		return err
	}
	tmp, err := os.MkdirTemp(m.AppsDir, ".vox-build-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(tmp) }()

	src := filepath.Join(tmp, "vox.applescript")
	if err := os.WriteFile(src, []byte(fmt.Sprintf(appScript, appleScriptString(m.VoxPath))), 0o600); err != nil {
		return err
	}
	built := filepath.Join(tmp, "Vox.app")
	plist := filepath.Join(built, "Contents", "Info.plist")
	settings := append(append([][3]string(nil), appSettings...),
		[3]string{"CFBundleVersion", "-string", AppVersion},
		[3]string{"CFBundleShortVersionString", "-string", AppVersion},
		[3]string{"VoxPath", "-string", m.VoxPath},
	)
	if err := m.must(ctx, "osacompile", "-o", built, src); err != nil {
		return err
	}
	// The app's icon: Vox's asset catalog, named by CFBundleIconName, which
	// macOS 26 and later show unframed, in place of the default one
	// osacompile adds; and applet.icns, which older macOS shows.
	resources := filepath.Join(built, "Contents", "Resources")
	if err := os.MkdirAll(resources, 0o755); err != nil { //nolint:gosec // G301: part of an app bundle.
		return err
	}
	for name, data := range map[string][]byte{"Assets.car": appCatalog, "applet.icns": appIcon} {
		if err := os.WriteFile(filepath.Join(resources, name), data, 0o644); err != nil { //nolint:gosec // G306: part of an app bundle.
			return err
		}
	}
	steps := [][]string{{"plutil", "-replace", "CFBundleIconName", "-string", appIconName, plist}}
	for _, s := range settings {
		steps = append(steps, []string{"plutil", "-replace", s[0], s[1], s[2], plist})
	}
	steps = append(steps, []string{"codesign", "--force", "--sign", "-", built})
	for _, step := range steps {
		if err := m.must(ctx, step...); err != nil {
			return err
		}
	}

	app := m.AppPath()
	if err := os.RemoveAll(app); err != nil {
		return err
	}
	if err := os.Rename(built, app); err != nil {
		return err
	}
	return m.must(ctx, lsregister, "-f", app)
}

// must runs a command and treats a non-zero exit as a failure.
func (m MacOS) must(ctx context.Context, args ...string) error {
	res, err := m.Run.Run(ctx, args[0], args[1:]...)
	if err != nil {
		return fmt.Errorf("building the Vox app: %w", err)
	}
	if res.ExitCode != 0 {
		return fmt.Errorf("building the Vox app: %s exited %d: %s",
			filepath.Base(args[0]), res.ExitCode, strings.TrimSpace(string(res.Stderr)))
	}
	return nil
}

// appleScriptString quotes s as an AppleScript string literal.
func appleScriptString(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `"`, `\"`)
	return `"` + s + `"`
}
