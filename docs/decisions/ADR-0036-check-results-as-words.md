---
type: decision
title: Mark checks and changes with bracketed words, in colour on a terminal
decided: 2026-12-12
stage: provisional
reopen_trigger: People misread the words, or a result needs a state these four don't cover.
---

# ADR-0036: Mark checks and changes with bracketed words, in colour on a terminal

## Summary

In a report of checks, such as `vox doctor`'s, Vox marks each result with a
bracketed word: `[ok]`, `[warning]`, `[problem]` or `[skipped]`. In a report of
changes, such as `vox setup`'s and `vox uninstall`'s, it marks each change the
same way. Both are coloured on a terminal. ADR-0011's glyphs remain Vox's
go-to marks elsewhere.

## Problem

A report of checks is read for one thing: whether Vox works, and what to fix
if it doesn't. Words suit that well: they read without a legend and aloud,
and they can say the distinction people act on, whether Vox can work at all
or works with something to look at.

## Decision

- **Four results:**
  - `[ok]`;
  - `[warning]`: it matters, but Vox still works;
  - `[problem]`: Vox can't work properly;
  - `[skipped]`: it couldn't be checked, and the report says why. Skipped
    isn't a bad result.
- **A report** lists every check in a table under `RESULT`, `CHECK` and
  `FOUND`, with the fix under the check that needs it, and ends with a
  closing line: "All checks passed.", "All checks passed, with N warnings.",
  or "N problems found, and M warnings."
- **Changes:** `[added]` for something new, whether a file or a phrase;
  `[updated]` for something changed; `[removed]`; `[restored]` for a backup
  put back, blue like other changes; `[conflict]` for a change Vox couldn't
  make because something of the person's is in the way, red when Vox needs it
  and yellow when it's optional, with the fix under it; `[kept]` for
  something left on purpose, such as the person's settings file during an
  uninstall, dim like `[unchanged]`; `[unchanged]`; and
  `[backed up]` for a backup, with its folder. A dry run says `[would add]`,
  `[would update]` and so on.
- **Colour marks the word and leaves the message in the normal colour,** as
  Homebrew does: green for something new and for `[ok]`, blue for something
  changed or for information, dim for unchanged and skipped, yellow for
  warnings only, and red for problems only. `[removed]` keeps the normal
  colour, since a removal that was asked for isn't a problem. A report's
  heading is bold, uncoloured. Colour appears only where ADR-0013 allows it
  (not with `--no-color`, `NO_COLOR`, `TERM=dumb`, or output that isn't a
  terminal).
- **Problems decide the exit code** (ADR-0017): 3 with any problem; warnings
  alone exit 0.
- **`--json`** gives each check's `name`, `status`, `detail` and `fix`, with
  `problems` and `warnings` counts.

## Why

- A word reads without a legend, in any font, and aloud.
- Warning or problem is the distinction people act on: whether Vox works.
- A table with a closing line is what well-regarded doctor tools print
  (Flutter, pnpm, chezmoi).

## Alternatives

- **ADR-0011's glyphs:** Vox's usual choice, and a good one for showing state
  at a glance; for a report like this, words say more.
- **Bracketed symbols**, such as `[x]` and `[!]`: plain text, though still
  something to learn.

## Revisit When

People misread the words, or a result needs a state these four don't cover.
