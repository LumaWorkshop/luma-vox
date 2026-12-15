package macos

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// catalogueDir holds Voice Control's catalogue of built-in commands: one
// .lproj folder per language, each with CommandStrings files mapping every
// command's id to its phrases (docs/design/suspend.md).
const catalogueDir = "/System/Library/PrivateFrameworks/SpeechRecognitionCommandServices.framework/Resources"

// suspendScript suspends or resumes Voice Control's built-in commands in one
// process (ADR-0044). It works on the settings' own objects, never JavaScript
// copies, so every value keeps its exact type.
//
//	suspend <snapshot> <catalogue>  prints "suspended <n>", or "already"
//	resume <snapshot>               prints "resumed <put> <removed> <kept>", or "not suspended"
//	count <catalogue>               prints how many built-in commands the catalogue holds, changing nothing
//
// Suspending reads the catalogue's ids from every language, adds each _OSX
// id without its suffix, as System Settings stores it on a Mac, and the
// person's own custom commands, those not opening vox:// links, writes the
// snapshot, and only then switches each command off. Resuming puts back only
// entries that still hold what suspending wrote.
const suspendScript = `ObjC.import('Foundation');
function run(argv) {
  var D = '` + CommandsDomain + `';
  var fm = $.NSFileManager.defaultManager;
  var d = $.NSUserDefaults.alloc.initWithSuiteName(D);
  var dom = d.persistentDomainForName(D);
  var get = function (k) { if (dom.isNil()) return null; var v = dom.objectForKey(k); return v.isNil() ? null : v; };
  var off = function (prior) {
    var v = prior ? prior.mutableCopy : $.NSMutableDictionary.dictionary;
    v.setObjectForKey($.NSNumber.numberWithBool(false), 'Enabled');
    return v;
  };
  var catalogue = function (dir) {
    var ids = {};
    var langs = ObjC.deepUnwrap(fm.contentsOfDirectoryAtPathError(dir, null)) || [];
    langs.forEach(function (l) {
      if (l.slice(-6) !== '.lproj') return;
      var files = ObjC.deepUnwrap(fm.contentsOfDirectoryAtPathError(dir + '/' + l, null)) || [];
      files.forEach(function (f) {
        if (f.indexOf('CommandStrings') !== 0 || f.slice(-8) !== '.strings') return;
        var s = ObjC.deepUnwrap($.NSDictionary.dictionaryWithContentsOfFile(dir + '/' + l + '/' + f)) || {};
        Object.keys(s).forEach(function (k) {
          ids[k] = true;
          if (k.slice(-4) === '_OSX') ids[k.slice(0, -4)] = true;
        });
      });
    });
    return ids;
  };
  if (argv[0] === 'count') return String(Object.keys(catalogue(argv[1])).length);
  var snap = argv[1];
  if (argv[0] === 'suspend') {
    if (fm.fileExistsAtPath(snap)) return 'already';
    var dir = argv[2], ids = catalogue(dir);
    // The person's own custom commands are filtered too; Vox's, which open
    // vox:// links, are left on, and Vox decides which it acts on.
    if (!dom.isNil()) {
      ObjC.deepUnwrap(dom.allKeys).forEach(function (k) {
        if (k.indexOf('Custom.') !== 0) return;
        var links = ObjC.deepUnwrap(dom.objectForKey(k).objectForKey('CustomURLStringList')) || [];
        if (!links.some(function (l) { return String(l).indexOf('vox://') === 0; })) ids[k] = true;
      });
    }
    var list = Object.keys(ids).sort();
    if (list.length === 0) throw new Error('no built-in commands in ' + dir);
    var had = $.NSMutableDictionary.dictionary;
    list.forEach(function (k) { var v = get(k); if (v) had.setObjectForKey(v, k); });
    var record = $.NSMutableDictionary.dictionary;
    record.setObjectForKey(had, 'had');
    record.setObjectForKey($(list), 'ids');
    if (!record.writeToURLError($.NSURL.fileURLWithPath(snap), null)) throw new Error('writing the snapshot to ' + snap);
    list.forEach(function (k) { d.setObjectForKey(off(get(k)), k); });
    d.synchronize;
    return 'suspended ' + list.length;
  }
  if (!fm.fileExistsAtPath(snap)) return 'not suspended';
  var saved = $.NSDictionary.dictionaryWithContentsOfFile(snap);
  if (saved.isNil()) throw new Error('reading the snapshot at ' + snap);
  var had = saved.objectForKey('had');
  var put = 0, removed = 0, kept = 0;
  ObjC.deepUnwrap(saved.objectForKey('ids')).forEach(function (k) {
    var prior = had.objectForKey(k);
    prior = prior.isNil() ? null : prior;
    var cur = get(k);
    if (!cur || !cur.isEqual(off(prior))) { kept++; return; }
    if (prior) { d.setObjectForKey(prior, k); put++; } else { d.removeObjectForKey(k); removed++; }
  });
  d.synchronize;
  fm.removeItemAtPathError(snap, null);
  return 'resumed ' + put + ' ' + removed + ' ' + kept;
}`

// SuspendSnapshot is where the snapshot of the commands suspend switched off
// is kept, in Vox's state directory. While it exists, Voice Control is
// suspended (ADR-0044).
func SuspendSnapshot(stateDir string) string {
	return filepath.Join(stateDir, "voice-control-suspend.plist")
}

// Suspended reports whether Voice Control's commands are suspended: whether
// the snapshot in stateDir exists.
func Suspended(stateDir string) bool {
	_, err := os.Stat(SuspendSnapshot(stateDir))
	return err == nil
}

// Suspend switches off every one of Voice Control's built-in commands, after
// writing a snapshot of their settings to stateDir, so only custom commands
// work, Vox's among them (ADR-0044). It returns how many it switched off, or
// that it was already suspended, in which case it changes nothing.
func (v *VoiceControl) Suspend(ctx context.Context, stateDir string) (n int, already bool, err error) {
	if err := os.MkdirAll(stateDir, 0o700); err != nil {
		return 0, false, err
	}
	out, err := v.suspendRun(ctx, "suspend", SuspendSnapshot(stateDir), catalogueDir)
	if err != nil {
		return 0, false, fmt.Errorf("suspending Voice Control's commands: %w", err)
	}
	if out == "already" {
		return 0, true, nil
	}
	if n, err = strconv.Atoi(strings.TrimPrefix(out, "suspended ")); err != nil {
		return 0, false, fmt.Errorf("suspending Voice Control's commands: unexpected output %q", out)
	}
	return n, false, v.CommandsChanged(ctx)
}

// ResumeResult is what Resume put back: settings restored, entries removed
// because there were none before, and entries left alone because someone
// changed them while suspended.
type ResumeResult struct {
	Put, Removed, Kept int
}

// Resume puts Voice Control's built-in commands back as the snapshot in
// stateDir recorded them, touching only entries that still hold what Suspend
// wrote, then deletes the snapshot (ADR-0044). It reports false when Voice
// Control wasn't suspended, and changes nothing then.
func (v *VoiceControl) Resume(ctx context.Context, stateDir string) (ResumeResult, bool, error) {
	out, err := v.suspendRun(ctx, "resume", SuspendSnapshot(stateDir))
	if err != nil {
		return ResumeResult{}, false, fmt.Errorf("resuming Voice Control's commands: %w", err)
	}
	if out == "not suspended" {
		return ResumeResult{}, false, nil
	}
	var r ResumeResult
	if _, err := fmt.Sscanf(out, "resumed %d %d %d", &r.Put, &r.Removed, &r.Kept); err != nil {
		return ResumeResult{}, false, fmt.Errorf("resuming Voice Control's commands: unexpected output %q", out)
	}
	return r, true, v.CommandsChanged(ctx)
}

// CatalogueCount reports how many built-in commands Voice Control's catalogue
// holds, read just as suspend reads it, for vox doctor. It changes nothing.
func (v *VoiceControl) CatalogueCount(ctx context.Context) (int, error) {
	out, err := v.suspendRun(ctx, "count", catalogueDir)
	if err != nil {
		return 0, fmt.Errorf("reading Voice Control's built-in commands: %w", err)
	}
	n, err := strconv.Atoi(out)
	if err != nil {
		return 0, fmt.Errorf("reading Voice Control's built-in commands: unexpected output %q", out)
	}
	return n, nil
}

func (v *VoiceControl) suspendRun(ctx context.Context, args ...string) (string, error) {
	res, err := v.run.Run(ctx, "osascript", append([]string{"-l", "JavaScript", "-e", suspendScript}, args...)...)
	if err == nil && res.ExitCode != 0 {
		err = fmt.Errorf("osascript exited %d: %s", res.ExitCode, strings.TrimSpace(string(res.Stderr)))
	}
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(res.Stdout)), nil
}
