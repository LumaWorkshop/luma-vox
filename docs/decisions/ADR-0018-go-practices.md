---
type: decision
title: Write Go to the ranked guides, checked by scripts/check
decided: 2026-12-11
stage: provisional
reopen_trigger: A rule here keeps being worked around, or the go-guidelines source changes its ranking or linter list in a way Vox should take up.
---

# ADR-0018: Write Go to the ranked guides, checked by scripts/check

## Summary

Vox's Go follows LumaStack's go-guidelines ranking, `scripts/check` enforces
what a linter can, and the choices the guides leave open are settled here.

## Problem

Four published Go guides disagree on real questions, and about half of what
they say is mechanically checkable. Without a ranking, a check, and answers
to the open questions, each new file answers them differently.

## Decision

We will:

- Follow the
  [go-guidelines](https://github.com/LumaStack/luma-catalog-prototype/tree/main/catalog/bundles/go-guidelines)
  ranking (0.2.0), taken here as Vox's own: Google's Go Style Guide, then Go
  Code Review Comments, then Effective Go, then Uber's guide, with the Go
  Proverbs as tiebreaker. Vox doesn't install the bundle; this record is
  what binds.
- Run `scripts/check` (build, `go vet`, tests, `golangci-lint` with the
  go-guidelines starting configuration, and `gofmt`) before every merge, with
  `golangci-lint` pinned to the version the script names.
- Exclude `fmt.Fprint`, `fmt.Fprintf` and `fmt.Fprintln` from `errcheck`:
  they write to the terminal, where a failure has nowhere better to be
  reported.
- Wrap errors with `%w` where the context helps the reader, and turn them into
  messages and exit codes only in `internal/cli` (ADR-0017).
- Declare interfaces in the package that uses them; the runner and connectors
  return concrete types.
- Build Cobra commands inside a function rather than in package-level
  variables and `init`, so each test gets a fresh command tree.
- Write table-driven tests with short phrase names, and failures in
  "got …, want …" order.

## Why

- A ranking turns four answers into one.
- A rule a linter checks fires on every change without anyone remembering it.
- Excluding terminal writes avoids `_ =` on every line of output, which would
  hide the errors that do matter.
- Commands built per call keep tests independent of each other.

## Tradeoffs

**Cons**
- `golangci-lint` is one more tool to install.

## Revisit When

A rule here keeps being worked around, or the go-guidelines source changes
its ranking or linter list in a way Vox should take up.
