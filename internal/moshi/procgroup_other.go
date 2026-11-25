//go:build !unix

package moshi

import "os/exec"

// setProcessGroup is a no-op where process groups are not available: a
// cancelled context kills the command alone.
func setProcessGroup(cmd *exec.Cmd) {}

// killGroup kills the command alone.
func killGroup(cmd *exec.Cmd) {
	if cmd.Process != nil {
		_ = cmd.Process.Kill()
	}
}
