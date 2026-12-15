---
type: decision
title: Name Vox's agent skills vox-<area>-<action>, kept in skills/
decided: 2026-12-12
stage: draft
reopen_trigger: Vox ships as a plugin, or skills need a different home to be found.
---

# ADR-0032: Name Vox's agent skills vox-<area>-<action>, kept in skills/

## Summary

Vox's agent skills are named `vox-<area>-<action>`, such as
`vox-trigger-tune`, and live in `skills/` at the repository's root.

## Problem

Vox's skills sit beside skills from other tools and projects, so their names
need to say they are Vox's and what they are for. They also need a home that
generated files won't overwrite.

## Decision

We will name every Vox skill `vox-`, then the area it works on, then what it
does: `vox-trigger-tune`. A skill that covers all of Vox leaves out the area:
`vox-walkthrough`. Skill names allow only lowercase letters, digits and
hyphens, so the parts are joined by hyphens. Each skill is a folder in
`skills/` holding its `SKILL.md`, listed in `skills/README.md`, which says how
to make them available to an agent.

Skills for maintaining Vox, such as `vox-test-run`, live in
`skills/maintainer/` and are listed separately, so only maintainers link
them; anything that installs Vox's skills installs only the top-level ones.
A skill that is both a tutorial and a test stays one skill until the tests
need steps a newcomer shouldn't sit through; then the tests move into a
maintainer skill that runs the tutorial's steps and adds its own.

## Why

- The `vox-` prefix groups Vox's skills together wherever they are listed,
  and says whose they are.
- Area, then action, reads as a command does: `vox-trigger-tune` is like
  `vox trigger tune`.
- `skills/` keeps them apart from the agent's own folder, whose other
  contents are generated.

## Alternatives

- **In `.claude/skills/`:** found with no setup, but mixed with generated
  skills that aren't committed.
