---
type: decision
title: Build vox-helper into the vox binary
decided: 2026-12-12
stage: draft
reopen_trigger: The embedded helper makes vox too large, or a platform's helper can't be built where vox is built.
---

# ADR-0029: Build vox-helper into the vox binary

## Summary

`vox-helper` is compiled when Vox is built and embedded in the `vox` binary;
`vox setup` writes it out and installs it.

Built and in use: pasting dictation relies on it, and `vox setup` installs
it. The options weighed are in
[helper-options.md](../design/helper-options.md).

## Problem

`vox-helper` (ADR-0028) is native code: Swift on macOS, while Vox is Go.
Someone installing Vox shouldn't need a Swift compiler, or a second download
to keep in step with `vox`.

## Decision

We will keep the helper's source in the repository, compile it with a build
script, embed the compiled helper in `vox` for its platform, and have
`vox setup` write it to `~/.local/share/vox/bin/vox-helper`, replacing it when
it differs. The compiled macOS helper is committed beside its source, with a
fingerprint of the source it was built from, so `go install` works without a
Swift compiler and `scripts/check` fails when the source changes without a
rebuild. A platform with no helper embeds none.

## Why

- One download, as clig.dev advises, and `vox setup` always installs the
  helper that matches its `vox`.
- Only whoever builds Vox needs Apple's Swift compiler, not the people who use
  it.

## Alternatives

- **`vox setup` compiles it:** every user would need Xcode's command-line
  tools.
- **A separate download:** two files to install and keep in step.

## Tradeoffs

**Cons**
- A compiled file in the repository, which must be rebuilt when its source
  changes; `scripts/check` enforces that.

## Revisit When

The embedded helper makes vox too large, or a platform's helper can't be built
where vox is built.
