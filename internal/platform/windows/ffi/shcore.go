//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// The functions of shcore.dll reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:c
type shcoreCalls interface {
	//c0:fn ProcCreateRandomAccessStreamOverStream.Addr()
	CreateRandomAccessStreamOverStream(stream uintptr, a1 uintptr, iidCoverStream unsafe.Pointer, random unsafe.Pointer) uintptr
}

// Leaves: reading window, input, monitor and keyboard state sends no message to a window, so no window procedure runs.
//
//c0:c noreenter
type shcoreQueries interface {
	//c0:fn procGetDpiForMonitor.Addr()
	GetDpiForMonitor(monitor uintptr, a1 uintptr, dpi *uint32, dpiY *uint32) uintptr
}
