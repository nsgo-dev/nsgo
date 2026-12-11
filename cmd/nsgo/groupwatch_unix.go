//go:build unix

package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"sync"
	"syscall"
)

const groupWatchdogCommand = "--nsgo-group-watchdog"

// ownerAlive is the write end of a pipe this process never writes to or closes, so its read end, which every group watchdog holds, reaches EOF only once this process has ended, however it ended. Close-on-exec keeps it out of every other child.
var ownerAlive *os.File

var ownerAliveReader = sync.OnceValues(func() (*os.File, error) {
	r, w, err := os.Pipe()
	ownerAlive = w
	return r, err
})

// The same private entry point works when re-executing either nsgo or its test binary, before main or TestMain can parse the arguments.
func init() {
	if len(os.Args) < 4 || os.Args[1] != groupWatchdogCommand {
		return
	}
	os.Exit(runGroupWatchdog(os.Args[2], os.Args[3:]))
}

// guardProcessGroup makes cmd start in a process group of its own, led by a watchdog: this binary run again, which runs cmd's program in the group, exits as it does, and kills the whole group should this process end first, whether by a signal it does not handle, SIGKILL or a crash. The group's id stays cmd.Process.Pid, and the program keeps cmd's standard input and output.
func guardProcessGroup(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if cmd.Err != nil {
		return
	}
	self, err := os.Executable()
	if err != nil {
		cmd.Err = fmt.Errorf("guarding %s's process group: %w", cmd.Path, err)
		return
	}
	owner, err := ownerAliveReader()
	if err != nil {
		cmd.Err = fmt.Errorf("guarding %s's process group: %w", cmd.Path, err)
		return
	}
	cmd.Args = append([]string{self, groupWatchdogCommand, cmd.Path}, cmd.Args...)
	cmd.Path = self
	// The watchdog finds the owner's pipe as descriptor 3.
	cmd.ExtraFiles = []*os.File{owner}
}

// runGroupWatchdog runs the program at path with args, argv[0] first, in its own process group, and returns its exit code; when the owner's pipe on descriptor 3 reaches EOF first, it kills the group, itself included.
func runGroupWatchdog(path string, args []string) int {
	owner := os.NewFile(3, "owner")
	syscall.CloseOnExec(3)
	// Signals sent to the group, such as the interrupt that stops a service, are the program's to act on: the watchdog lives on until it exits, holding the group's id so no other group can take it while the owner may still signal it. The program starts with their default handling all the same.
	signal.Notify(make(chan os.Signal, 1), syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP, syscall.SIGQUIT)
	cmd := &exec.Cmd{Path: path, Args: args, Stdin: os.Stdin, Stdout: os.Stdout, Stderr: os.Stderr}
	if err := cmd.Start(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	go func() {
		var b [1]byte
		owner.Read(b[:])
		syscall.Kill(-os.Getpid(), syscall.SIGKILL)
	}()
	err := cmd.Wait()
	if exit, ok := errors.AsType[*exec.ExitError](err); ok && exit.ExitCode() != -1 {
		return exit.ExitCode()
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return 0
}
