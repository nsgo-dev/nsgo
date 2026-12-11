//go:build unix

package main

import (
	"os"
	"syscall"
)

// hangupSignals end a command as an interrupt does, so what it started stops too, such as dev.services' process groups: a closed terminal's SIGHUP and Control+\'s SIGQUIT, which would otherwise end nsgo without running its deferred stops.
var hangupSignals = []os.Signal{syscall.SIGHUP, syscall.SIGQUIT}
