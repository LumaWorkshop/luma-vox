//go:build unix

package runner

import (
	"os/exec"
	"syscall"
)

// killGroupOnCancel starts the command in its own process group and, when its
// context ends, kills the whole group, so a hung command can't leave children
// running behind it.
func killGroupOnCancel(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error {
		return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	}
}
