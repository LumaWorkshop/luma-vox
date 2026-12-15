# Talon extension

The Vox-side Talon extension will live here and be installed to `~/.talon/user/vox/`.

Two responsibilities, and no others:

- publish Talon's state (awake / asleep) so Vox can read it
- accept wake and sleep instructions from Vox

It defines voice commands that do nothing but execute the `vox` binary. It does
not implement, mirror, or duplicate any part of Vox's state machine.

Talon embeds its own Python interpreter, isolated from system Python. This
extension therefore talks to Vox as a separate process, over exec or local IPC,
and never imports Vox.

Status: not yet written.
