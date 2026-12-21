//go:build windows

package ffi

import (
	"unsafe"
)

func CreateTextServices(punkOuter uintptr, pITextHost unsafe.Pointer, ppUnk unsafe.Pointer) uintptr {
	r, _, _ := ProcCreateTextServices.Call(punkOuter, uintptr(pITextHost), uintptr(ppUnk))
	return r
}

func ShutdownTextServices(pTextServices uintptr) {
	ProcShutdownTextServices.Call(pTextServices)
}
