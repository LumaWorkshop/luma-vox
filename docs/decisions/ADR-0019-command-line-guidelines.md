---
type: decision
title: Design the command line against clig.dev, with Vox's records winning
decided: 2026-12-11
stage: provisional
reopen_trigger: clig.dev or the command-line style guide changes in a way Vox should take up.
---

# ADR-0019: Design the command line against clig.dev, with Vox's records winning

## Summary

Vox's commands, flags and messages are designed against
[clig.dev](https://clig.dev) and LumaStack's command-line style guide, and
where Vox has recorded a decision, the decision wins.

## Problem

A command line needs a reference for the questions no record answers yet.
LumaStack's
[command-line-interface](https://github.com/LumaStack/luma-catalog-prototype/tree/main/catalog/bundles/command-line-interface)
guidelines supply one, but the tooling that installs them is a prototype, so
Vox shouldn't depend on it being installed.

## Decision

We will design every command, flag and message against clig.dev, and against
the command-line-interface guidelines' style guide, output patterns, exit-code
rules and ASCII marks (0.6.0). These apply through this record, not through
installing anything. Where a Vox decision record says otherwise, the record
wins; where Vox departs from clig.dev, a record says why.

## Why

- clig.dev is the widely used reference for command-line design, and reading
  it whole before designing commands is what found the changes in ADR-0010
  to ADR-0016.
- The style guide and output patterns answer what clig.dev leaves open, such
  as how help is laid out and how a refusal is phrased.
- Keeping the authority in records means a newcomer finds it in
  `docs/decisions/`, with or without any tooling.

## Revisit When

clig.dev or the command-line style guide changes in a way Vox should take up.
