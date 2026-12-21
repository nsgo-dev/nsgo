//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// The functions of ntdll.dll reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:c
type ntdllCalls interface {
	//c0:fn procRtlGetVersion.Addr()
	RtlGetVersion(v unsafe.Pointer) uintptr
}
