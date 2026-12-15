//go:build !unix

package runner

import "os/exec"

// killGroupOnCancel keeps exec's default on platforms without process groups:
// only the command itself is killed when its context ends.
func killGroupOnCancel(*exec.Cmd) {}
