---
type: decision
title: Take each setting from the flag, then the environment, then the settings file, then the default
decided: 2026-12-11
stage: provisional
reopen_trigger: A setting needs a source this order doesn't cover, such as one per project.
---

# ADR-0022: Take each setting from the flag, then the environment, then the settings file, then the default

## Summary

Every setting is read from its sources in one order: `--flag`, then `VOX_…`
environment variable, then the settings file, then the built-in default; the
first one set wins.

## Problem

Settings such as how long a switch waits can come from several places. If
each setting picks its own order, nobody can predict which value is in force.

## Decision

We will read every setting from the sources it has, in this order:

1. its `--flag`, on the commands it affects;
2. its `VOX_…` environment variable;
3. its entry in the settings file, `config.toml` in the settings directory
   (ADR-0014, ADR-0030);
4. its default.

The order is the rule; which sources a setting has is decided per setting. A
flag is added where changing the setting for one run makes sense, and a
variable where it makes sense for a session or a script; a setting needn't
have both. Where a setting has several, they are named alike
(`--switch-timeout`, `VOX_SWITCH_TIMEOUT`, `switch_timeout`), and its
command's help names them. An invalid value is refused, naming where it came
from, rather than silently replaced by the next source.

Settings for a length of time are whole milliseconds (`--switch-timeout 3000`,
`VOX_PASTE_RESTORE=300`), and so are their defaults in the code, named with
`Ms` (`DefaultSwitchTimeoutMs = 2000`); one function turns milliseconds into a
duration. `off`, where a setting allows it, turns the behaviour off, and an
unset value means the default.

## Why

- It is clig.dev's precedence order, so it is what people expect: the most
  specific and most temporary source wins.
- One order for every setting means a value can always be traced.
- Refusing a bad value instead of skipping it means a typo is noticed rather
  than quietly ignored.

## Tradeoffs

**Cons**
- Deciding per setting which sources it has is a judgement each time, not a
  rule that settles itself.

## Revisit When

A setting needs a source this order doesn't cover, such as one per project.
