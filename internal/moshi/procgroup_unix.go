//go:build unix

package moshi

import (
	"os/exec"
	"syscall"
	"time"
)

// killGroupDelay bounds how long Wait keeps waiting for a child that exited
// but left its stdout or stderr open. Past it, Wait closes the pipes and returns.
var killGroupDelay = 2 * time.Second

// setProcessGroup starts the command in a new session, so it is its own
// process group with no controlling terminal. A cancelled context kills the
// whole group, so children the command started die with it.
func setProcessGroup(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	cmd.Cancel = func() error {
		return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	}
	cmd.WaitDelay = killGroupDelay
}

// killGroup kills the command's whole process group. A group that already
// exited is not an error.
func killGroup(cmd *exec.Cmd) {
	if cmd.Process != nil {
		_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	}
}
