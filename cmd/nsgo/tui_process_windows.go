package main

import (
	"fmt"
	"os/exec"
	"syscall"

	"golang.org/x/sys/windows"
)

func setupTUIProcess(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: syscall.CREATE_NEW_PROCESS_GROUP}
}
func stopTUIProcess(cmd *exec.Cmd) error {
	// A console break reaches this child's process group, so its signal
	// handler restores terminal modes before exiting. A GUI taskkill cannot.
	if err := windows.GenerateConsoleCtrlEvent(windows.CTRL_BREAK_EVENT, uint32(cmd.Process.Pid)); err != nil {
		return fmt.Errorf("terminal console break: %w", err)
	}
	return nil
}
