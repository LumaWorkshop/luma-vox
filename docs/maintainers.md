# For maintainers

How to build Vox from source, check a change, and work on the project. To
install a released version instead, see [setup.md](setup.md).

## Build and install from your clone

```bash
go install ./cmd/vox
vox setup
```

This builds whatever is in your working folder, including uncommitted
changes, and replaces any `vox` already installed. `vox setup` then updates
the Vox app and helper if they changed. Your clone's build and a released
version share the same place, so the last one installed wins.

## Check a change

```bash
scripts/check
```

Everything that must pass before a change lands: the build, `go vet`, the
tests, `golangci-lint` and `gofmt`. Install the linter once with:

```bash
go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0
```

and make sure Go's bin folder is on your `PATH`.

## Check the whole of Vox on a Mac

After a macOS, Superwhisper or Vox update, and before a release:

```bash
scripts/system-check
```

It switches Voice Control off and on, shows System Settings briefly, and
puts everything back at the end. Its report goes to `docs/reports/`, which
git ignores. The `vox-test-run` skill in `skills/maintainer/` runs it along
with the spoken checks only a person can do.

## Generated files

Two files are committed built, so users don't need Apple's tools:

- **vox-helper:** after changing `internal/helper/macos/main.swift`, run
  `scripts/build-helper`. It needs a Swift compiler.
- **The Vox app's icon:** after changing the brand image, run
  `scripts/build-icon`. It needs Xcode.

`scripts/check` fails if either is out of date with its source.

## Working on the project

- Decisions are recorded in [docs/decisions](decisions/README.md); terms
  in the [glossary](glossary.md); the plan in the
  [MVP roadmap](design/mvp-roadmap.md).
- [CLAUDE.md](../CLAUDE.md) holds the rules agents follow here, including
  the privacy rule, which applies to people too.
