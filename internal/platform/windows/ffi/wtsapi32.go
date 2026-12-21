//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// The functions of wtsapi32.dll reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:c
type wtsapi32Calls interface {
	//c0:fn procWTSFreeMemory.Addr()
	WTSFreeMemory(buf *int32)
	//c0:fn procWTSQuerySessionInformationW.Addr()
	WTSQuerySessionInformationW(currentServer uintptr, currentSession uintptr, connectState uintptr, buf unsafe.Pointer, size *uint32) uintptr
}
