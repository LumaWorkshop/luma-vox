// Package settings reads Vox's settings file, config.toml in the settings
// directory (ADR-0030). Each setting can also come from a flag or a VOX_
// variable, which win over the file (ADR-0022); this package only reads the
// file.
package settings

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/BurntSushi/toml"
)

// FileName is the settings file's name in the settings directory.
const FileName = "config.toml"

// Keys maps each setting's file key to the variable that also sets it.
var Keys = map[string]string{
	"trigger":              "VOX_TRIGGER",
	"trigger_aliases":      "VOX_TRIGGER_ALIASES",
	"switch_timeout":       "VOX_SWITCH_TIMEOUT",
	"paste":                "VOX_PASTE",
	"paste_restore":        "VOX_PASTE_RESTORE",
	"smart_trim":           "VOX_SMART_TRIM",
	"trim_near_misses":     "VOX_TRIM_NEAR_MISSES",
	"trim_misheard_ending": "VOX_TRIM_MISHEARD_ENDING",
	"paste_trailing_space": "VOX_PASTE_TRAILING_SPACE",
	"log_phrases":          "VOX_LOG_PHRASES",

	"system_settings_window_on_start":  "VOX_SYSTEM_SETTINGS_WINDOW_ON_START",
	"system_settings_window_on_dialog": "VOX_SYSTEM_SETTINGS_WINDOW_ON_DIALOG",
	"system_settings_window_on_done":   "VOX_SYSTEM_SETTINGS_WINDOW_ON_DONE",
}

// File is a read settings file: each setting that is set, as the text its
// variable would hold, so a value means the same from the file or a variable.
type File struct {
	Path   string
	values map[string]string // by variable name
}

// Lookup returns the value set in the file for the variable named variable.
func (f File) Lookup(variable string) (string, bool) {
	v, ok := f.values[variable]
	return v, ok
}

// Source says where a value from the file came from, for messages.
func (f File) Source(variable string) string {
	for key, v := range Keys {
		if v == variable {
			return key + " in " + f.Path
		}
	}
	return f.Path
}

// Read reads the settings file in dir. A missing file is an empty one. An
// unknown setting, or one of the wrong kind, is an error naming it.
func Read(dir string) (File, error) {
	f := File{Path: filepath.Join(dir, FileName), values: map[string]string{}}
	var raw map[string]any
	meta, err := toml.DecodeFile(f.Path, &raw)
	if errors.Is(err, os.ErrNotExist) {
		return f, nil
	}
	if err != nil {
		return f, fmt.Errorf("reading %s: %w", f.Path, err)
	}
	var unknown []string
	for _, k := range meta.Undecoded() {
		if _, ok := Keys[k.String()]; !ok {
			unknown = append(unknown, k.String())
		}
	}
	for key, value := range raw {
		variable, ok := Keys[key]
		if !ok {
			unknown = append(unknown, key)
			continue
		}
		text, err := asText(value)
		if err != nil {
			return f, fmt.Errorf("%s in %s: %w", key, f.Path, err)
		}
		f.values[variable] = text
	}
	if len(unknown) > 0 {
		sort.Strings(unknown)
		return f, fmt.Errorf("%s: unknown setting %s", f.Path, strings.Join(unknown, ", "))
	}
	return f, nil
}

// asText turns a TOML value into the text its variable would hold: strings
// as they are, numbers in decimal, true and false as on and off, and lists of
// strings joined by commas.
func asText(v any) (string, error) {
	switch v := v.(type) {
	case string:
		return v, nil
	case int64:
		return strconv.FormatInt(v, 10), nil
	case bool:
		if v {
			return "on", nil
		}
		return "off", nil
	case []any:
		parts := make([]string, 0, len(v))
		for _, item := range v {
			s, ok := item.(string)
			if !ok {
				return "", errors.New("a list must hold only text, such as [\"uma\"]")
			}
			parts = append(parts, s)
		}
		return strings.Join(parts, ","), nil
	default:
		return "", fmt.Errorf("unexpected value %v", v)
	}
}

// Starter is the settings file vox setup writes when there is none: every
// setting, commented out at its default, with what it does.
const Starter = `# Vox settings. Each setting here can also be set with a VOX_ variable or a
# flag, which win over this file. Remove the # from a line to set it; a line
# left commented out means the default.

# The word every spoken phrase starts with.
# trigger = "luma"

# Other words the recognizer hears for the trigger word, each also trimmed
# and given its own phrases by vox setup.
# trigger_aliases = ["uma"]

# How long a switch waits to see its result, in milliseconds.
# switch_timeout = 2000

# Whether Vox pastes dictated text itself, trimming its phrases first.
# paste = true

# How long after pasting your clipboard is put back, in milliseconds, or
# "off" to leave the pasted text on the clipboard.
# paste_restore = 500

# Whether pasted text is followed by a space, so dictations don't run
# together.
# paste_trailing_space = true

# Smart trim: remove Vox's phrase from the end of your text even when it was
# transcribed as another word. Turns on both of the next two settings, which
# can also be set one by one.
# smart_trim = true

# Remove a phrase whose first word is a letter or two from the trigger word,
# such as "Luna over" for "luma over".
# trim_near_misses = true

# When a spoken phrase ended dictation, remove it whatever its first word was
# transcribed as, such as "Boomer over", if it stands apart from your
# sentence: its own sentence, or after a comma.
# trim_misheard_ending = true

# Log the end of each dictation where Vox's phrase is, to help tune the
# trigger word: what was removed as a phrase, or the last three words when a
# phrase ended dictation and nothing was. Nothing else you dictate is logged.
# The log stays on this computer.
# log_phrases = true

# How Vox uses System Settings' window to turn Voice Control on and off: "hide"
# keeps it out of sight while Vox works, "show" lets you watch.
# system_settings_window_on_start = "hide"

# What Vox does when System Settings has a dialog open: "quit" quits System
# Settings and carries on, losing anything typed into the dialog; "stop"
# leaves it alone and doesn't switch Voice Control.
# system_settings_window_on_dialog = "quit"

# What Vox does with System Settings afterwards: "hide" leaves it hidden,
# "show" leaves it visible, "close" quits it, and "restore" puts it back as it
# was, quitting it if Vox opened it.
# system_settings_window_on_done = "hide"
`

// WriteStarter writes Starter to the settings file in dir if there is no
// file there, and says whether it created it or left it unchanged.
func WriteStarter(dir string, dryRun bool) (path, verb string, err error) {
	path = filepath.Join(dir, FileName)
	if _, err := os.Stat(path); err == nil {
		return path, "unchanged", nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", "", err
	}
	if dryRun {
		return path, "created", nil
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", "", err
	}
	return path, "created", os.WriteFile(path, []byte(Starter), 0o600)
}
