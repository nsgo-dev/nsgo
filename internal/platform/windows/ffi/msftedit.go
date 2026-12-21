//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// The functions of msftedit.dll reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:c
type msfteditCalls interface {
	//c0:fn ProcCreateTextServices.Addr()
	CreateTextServices(punkOuter uintptr, pITextHost unsafe.Pointer, ppUnk unsafe.Pointer) uintptr
	//c0:fn ProcShutdownTextServices.Addr()
	ShutdownTextServices(pTextServices uintptr)
}
