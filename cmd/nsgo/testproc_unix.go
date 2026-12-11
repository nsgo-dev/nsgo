//go:build unix

package main

import (
	"errors"
	"os/exec"
	"syscall"
)

// prepareTestProcess puts go test and every test binary it starts in a process group of its own, so a fail-fast run can end them together, and the group's watchdog ends them should nsgo die first.
func prepareTestProcess(cmd *exec.Cmd) {
	guardProcessGroup(cmd)
}

// stopTestProcess ends go test and the test binaries it started. The group's
// id is the go test process's pid.
func stopTestProcess(cmd *exec.Cmd) error {
	if cmd.Process == nil {
		return nil
	}
	if err := syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL); err != nil && !errors.Is(err, syscall.ESRCH) {
		return cmd.Process.Kill()
	}
	return nil
}
