---
type: decision
title: Name the lifecycle vox on and vox off
decided: 2026-12-11
stage: provisional
reopen_trigger: People or agents regularly reach for another word, or `<trigger> off` proves easy to trigger by accident.
---

# ADR-0003: Name the lifecycle vox on and vox off

## Summary

`vox on` brings everything up and `vox off` takes it down; spoken to the
command recognizer, `vox off` is `<trigger> off`, matching its command like
every other phrase.

`<trigger>` is the trigger word: a setting, "luma" by default (ADR-0004).

## Problem

Vox needs one command to start everything and one to stop it, said by a
person at a keyboard, by an agent asked to do it, or by voice. 

## Decision

We will use `vox on` and `vox off` on the command line. The spoken phrase for
`vox off` is `<trigger> off`, matching its command like every other phrase.

When activating on, all necessary tools should get started and put into a ready 
state. When activating off, your system should no longer be listening in any way.  
And ideally all related tools are quit to both free up system resources and prove to 
the end-user that no tools can accidently begin listening.

## Why

- "Vox is on" and "Vox is off" read naturally in `vox status`, and the
  glossary's axes already use on and off.
- Agents map "turn Vox on", "start Vox" or "bring Vox up" to the same command,
  so the short words cost nothing there.
- `<trigger> off` matches its command, has one spelling, and was recognized
  more reliably than `<trigger> shutdown`, which can be written as one word or
  two. It is short, so it is easier to say by accident; the reopen trigger
  watches for that.

## Alternatives

- **up / down,** as in Docker: reads like a server, and "down" is a common
  word in dictated text.
- **start / stop:** "stop" reads as ending dictation, the ambiguity the
  phrases avoid.
- **`<trigger> shutdown`:** the phrase until 2026-12-16. Harder to say by
  accident, but Voice Control matched it less reliably.
- **`<trigger> goodbye` or `<trigger> power down`:** no less likely in dictation than
  `<trigger> shutdown`, and less clear.

## Revisit When

People or agents regularly reach for another word, or `<trigger> off` proves
easy to trigger by accident.
