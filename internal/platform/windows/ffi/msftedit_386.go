//go:build windows

package ffi

import (
	"unsafe"
)

func CreateTextServices(a0 uintptr, h unsafe.Pointer, unk unsafe.Pointer) uintptr {
	r, _, _ := ProcCreateTextServices.Call(a0, uintptr(h), uintptr(unk))
	return r
}

func ShutdownTextServices(unk uintptr) {
	ProcShutdownTextServices.Call(unk)
}
