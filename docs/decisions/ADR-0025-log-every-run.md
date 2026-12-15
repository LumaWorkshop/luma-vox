---
type: decision
title: Keep an activity log, with no dictated text beyond Vox's phrases
decided: 2026-12-11
stage: provisional
reopen_trigger: The log is too sparse to explain a failure, or grows into something people must manage.
---

# ADR-0025: Keep an activity log, with no dictated text beyond Vox's phrases

## Summary

Vox keeps an activity log, `activity.log` in the state directory: one line
for every `vox` run, saying what ran, how it was started, how it ended and what
each voice system did, and, once the background service is built, a
line for each change it sees, such as Voice Control going to sleep.

## Problem

Most runs are started by a phrase, through the Vox app, so their messages go
nowhere anyone sees. When a phrase seems to do nothing, there is no way to
tell whether `vox` ran at all, or what it found.

## Decision

We will append one line per run, and later one per change the background
service sees, to `$XDG_STATE_HOME/vox/activity.log` (ADR-0014), in `key=value`
form: the time, the command, its source (`link`, `terminal` or `program`), the
exit code, how long it took, the outcome's heading, and the details per voice
system. When the log passes 512 KB it is moved to `activity.log.1`, replacing
any older one. It records no dictated text except, when Vox pastes a
dictation, the phrase it removed and the words next to it: the last three
words before trimming, with their punctuation (ADR-0033). These show how
phrases are heard, to improve accuracy, and `log_phrases` turns them off. A
failure to write the log never changes what `vox` does or its exit code.

## Why

- A phrase that seems to fail can be traced: whether `vox` ran, when, from
  where, and what each voice system did.
- One line per run is readable by a person and searchable by an agent.
- Dictated text is the most private thing near Vox. Vox needs only the phrase
  at its end and the words beside it, to improve how phrases are heard, and
  nothing more.
- Keeping one previous file bounds the log without anyone tending it.

## Revisit When

The log is too sparse to explain a failure, or grows into something people
must manage.
