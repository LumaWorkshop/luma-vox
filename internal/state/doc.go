// Package state finds where Vox keeps its settings and state, and holds the
// lock that lets only one switch run at a time.
//
// Settings live in $XDG_CONFIG_HOME/vox and state in $XDG_STATE_HOME/vox,
// defaulting to ~/.config/vox and ~/.local/state/vox on every platform
// (ADR-0014).
package state
