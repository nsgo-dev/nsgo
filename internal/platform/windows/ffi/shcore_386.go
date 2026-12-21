//go:build windows

package ffi

import (
	"unsafe"
)

func CreateRandomAccessStreamOverStream(stream uintptr, options uintptr, riid unsafe.Pointer, ppv unsafe.Pointer) uintptr {
	r, _, _ := ProcCreateRandomAccessStreamOverStream.Call(stream, options, uintptr(riid), uintptr(ppv))
	return r
}

func GetDpiForMonitor(hmonitor uintptr, dpiType uintptr, dpiX *uint32, dpiY *uint32) uintptr {
	r, _, _ := ProcGetDpiForMonitor.Call(hmonitor, dpiType, uintptr(unsafe.Pointer(dpiX)), uintptr(unsafe.Pointer(dpiY)))
	return r
}
