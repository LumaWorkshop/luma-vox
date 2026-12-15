# Building and installing vox-helper

`vox-helper` is the small program `vox` runs for native work it can't do from
Go: on macOS the clipboard and pressing keys, later Voice Control's messages
and menu (ADR-0028). On macOS it is Swift, while Vox is Go. This document
records how it could be built and installed.

**We lean towards A, but it's a soft lean at this point**, recorded as the
draft ADR-0029 and open to change as the build and releases take shape.

Terms are the [glossary](../glossary.md)'s.

## Options

| Option | How | For | Against |
|---|---|---|---|
| **A. Build it into `vox`** | The Swift helper is compiled when `vox` is built and embedded in the `vox` binary; `vox setup` writes it out to `~/.local/share/vox/bin/` | People need only `vox`, a single download as clig.dev advises; `vox setup` can always install the helper that matches its `vox` | Building `vox` on a Mac needs Apple's Swift compiler, which a release build has anyway |
| **B. `vox setup` compiles it** | `vox setup` runs Apple's Swift compiler on the person's Mac | Nothing extra in the binary | Every user needs Xcode's command-line tools installed, an extra install most won't have |
| **C. A separate download** | Shipped next to `vox` | Simple to build | Two files to install and keep in step |

## How A works, if it holds

- The source is `internal/helper/macos/main.swift`; `scripts/build-helper`
  compiles it into a universal binary for Apple silicon and Intel.
- The compiled helper is committed beside its source, with a fingerprint of
  the source it was built from, so `go install` works without a Swift
  compiler, and `scripts/check` fails when the source changes without a
  rebuild.
- `vox` embeds it for its platform; a platform with no helper embeds none.
- `vox setup` writes it to `~/.local/share/vox/bin/vox-helper`, replacing it
  when it differs.

## What would move the lean

- **Towards C:** if the embedded helper makes `vox` noticeably larger, or
  committing a compiled file proves a burden.
- **Towards B:** if most people turn out to have Xcode's command-line tools
  anyway, and a smaller `vox` matters.
