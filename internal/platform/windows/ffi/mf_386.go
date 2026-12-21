//go:build windows

package ffi

import (
	"unsafe"
)

func MFEnumDeviceSources(pAttributes uintptr, pppSourceActivate unsafe.Pointer, pcSourceActivate *uint32) uintptr {
	r, _, _ := ProcMFEnumDeviceSources.Call(pAttributes, uintptr(pppSourceActivate), uintptr(unsafe.Pointer(pcSourceActivate)))
	return r
}
