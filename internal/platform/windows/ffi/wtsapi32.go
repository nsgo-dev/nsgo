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
	WTSFreeMemory(pMemory *int32)
	//c0:fn procWTSQuerySessionInformationW.Addr()
	WTSQuerySessionInformationW(hServer uintptr, sessionId uintptr, wTSInfoClass uintptr, ppBuffer unsafe.Pointer, pBytesReturned *uint32) uintptr
}
