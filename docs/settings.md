# Settings

Every setting Vox reads, what it does, and its default. Each can be set in
three places, and the first that sets it wins (ADR-0022):

1. a flag, where the setting has one;
2. its `VOX_` variable;
3. its entry in the settings file, `~/.config/vox/config.toml` (ADR-0030),
   which `vox setup` creates with every setting commented out.

A phrase runs Vox through the Vox app, which doesn't see shell variables, so
for phrases, use the settings file.

In the settings file, on and off are `true` and `false`, and a list is
`["uma", "looma"]`. In a variable they are `on` and `off`, and a list is
`uma,looma`. Times are whole milliseconds.

## The trigger word

| Setting | Variable | Flag | Default | What it does |
|---|---|---|---|---|
| `trigger` | `VOX_TRIGGER` | `--trigger` | `"luma"` | The word every phrase starts with (ADR-0004) |
| `trigger_aliases` | `VOX_TRIGGER_ALIASES` | `--trigger-alias` | none | Other words the recognizer hears for it, treated like it when trimming and given their own phrases by `vox setup` |

## Switching

| Setting | Variable | Flag | Default | What it does |
|---|---|---|---|---|
| `switch_timeout` | `VOX_SWITCH_TIMEOUT` | `--switch-timeout` | `2000` | How long a switch waits to see its result, in milliseconds |

## System Settings' window

How the `system-settings-window` routine uses System Settings to turn Voice
Control on and off (ADR-0041).

| Setting | Variable | Default | What it does |
|---|---|---|---|
| `system_settings_window_on_start` | `VOX_SYSTEM_SETTINGS_WINDOW_ON_START` | `"hide"` | `"hide"` keeps System Settings out of sight while Vox works; `"show"` lets you watch |
| `system_settings_window_on_dialog` | `VOX_SYSTEM_SETTINGS_WINDOW_ON_DIALOG` | `"quit"` | When System Settings has a dialog open: `"quit"` quits it and carries on, losing anything typed into the dialog; `"stop"` leaves it alone and doesn't switch Voice Control |
| `system_settings_window_on_done` | `VOX_SYSTEM_SETTINGS_WINDOW_ON_DONE` | `"hide"` | Afterwards: `"hide"` leaves System Settings hidden, `"show"` leaves it visible, `"close"` quits it, and `"restore"` puts it back as it was, quitting it if Vox opened it |

## Pasting

| Setting | Variable | Default | What it does |
|---|---|---|---|
| `paste` | `VOX_PASTE` | `true` | Whether Vox pastes dictated text itself, trimmed (ADR-0026) |
| `paste_restore` | `VOX_PASTE_RESTORE` | `500` | How long after pasting your clipboard is put back, in milliseconds, or `"off"` to leave the pasted text on it |
| `paste_trailing_space` | `VOX_PASTE_TRAILING_SPACE` | `true` | Follow pasted text with a space, so dictations don't run together |

## Trimming

Vox always removes `<trigger> over`, `<trigger> command`,
`<trigger> shutdown` and `<trigger> suspend` from the end of dictated text,
aliases included. Smart trim also removes the phrase when it
was transcribed as another word. It bundles the two settings below it: it sets
their default, and each one's own setting wins over it (ADR-0031).

| Setting | Variable | Default | What it does |
|---|---|---|---|
| `smart_trim` | `VOX_SMART_TRIM` | `true` | Turns both settings below on or off together |
| `trim_near_misses` | `VOX_TRIM_NEAR_MISSES` | as `smart_trim` | Also remove a phrase whose first word is a letter or two from the trigger word, such as "Luna over" |
| `trim_misheard_ending` | `VOX_TRIM_MISHEARD_ENDING` | as `smart_trim` | When a spoken phrase ended dictation, remove the last phrase whatever its first word was transcribed as, such as "Boomer over", if it is its own sentence or follows a comma |

`vox trim` doesn't know whether a phrase ended dictation; give it
`--ended-by-phrase` to trim as Vox does after a phrase.

## Logging

| Setting | Variable | Default | What it does |
|---|---|---|---|
| `log_phrases` | `VOX_LOG_PHRASES` | `true` | Log the end of each dictation where Vox's phrase is, to help tune the trigger word: what was removed as a phrase and what matched it, or the last three words when a phrase ended dictation and nothing was removed (ADR-0033). Nothing else you dictate is logged, and the log stays on your computer |
