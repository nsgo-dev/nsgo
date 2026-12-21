//go:build windows

package ffi

import (
	"unsafe"
)

func MFEnumDeviceSources(attrs uintptr, devices unsafe.Pointer, count *uint32) uintptr {
	r, _, _ := ProcMFEnumDeviceSources.Call(attrs, uintptr(devices), uintptr(unsafe.Pointer(count)))
	return r
}
