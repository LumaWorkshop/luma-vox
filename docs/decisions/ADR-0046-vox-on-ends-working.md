---
type: decision
title: vox on always ends in a working state
decided: 2026-12-13
stage: draft
reopen_trigger: Vox gains a way to wake Voice Control from the command line, or the command recognizer is one that can't be woken.
---

# ADR-0046: vox on always ends in a working state

## Summary

From any state, `vox on` ends with the command recognizer on, awake, acting on
its commands and in Command Mode, and the dictation tool's app running.

## Decision

- **Off:** turn it on (ADR-0041).
- **Suspended:** resume (ADR-0044).
- **Asleep:** wake it. Waking is hard: Voice Control's sleep can only be left
  from the command line through its menu, which flashes on screen, so until
  there is an acceptable way, `vox on` says that Voice Control is asleep and
  how to wake it.
- **Already on:** change nothing.

## Why

`vox on` is the one command that gets everything working, whatever state it
starts in. Anything less leaves people working out what's wrong.

## Revisit When

Vox gains a way to wake Voice Control from the command line, or the command
recognizer is one that can't be woken.
