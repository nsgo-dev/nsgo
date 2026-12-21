//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// The functions of mf.dll reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:c
type mfCalls interface {
	//c0:fn ProcMFEnumDeviceSources.Addr()
	MFEnumDeviceSources(pAttributes uintptr, pppSourceActivate unsafe.Pointer, pcSourceActivate *uint32) uintptr
}
