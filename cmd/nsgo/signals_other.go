//go:build !unix

package main

import "os"

// hangupSignals are the signals besides an interrupt and SIGTERM that end a command as an interrupt does: none here.
var hangupSignals []os.Signal
