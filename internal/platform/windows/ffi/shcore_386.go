//go:build windows

package ffi

import (
	"unsafe"
)

func CreateRandomAccessStreamOverStream(stream uintptr, a1 uintptr, iidCoverStream unsafe.Pointer, random unsafe.Pointer) uintptr {
	r, _, _ := ProcCreateRandomAccessStreamOverStream.Call(stream, a1, uintptr(iidCoverStream), uintptr(random))
	return r
}

func GetDpiForMonitor(monitor uintptr, a1 uintptr, dpi *uint32, dpiY *uint32) uintptr {
	r, _, _ := procGetDpiForMonitor.Call(monitor, a1, uintptr(unsafe.Pointer(dpi)), uintptr(unsafe.Pointer(dpiY)))
	return r
}
