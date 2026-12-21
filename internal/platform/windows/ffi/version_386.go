//go:build windows

package ffi

import (
	"unsafe"
)

func GetFileVersionInfoSizeW(file *uint16, a1 uintptr) uintptr {
	r, _, _ := procGetFileVersionInfoSizeW.Call(uintptr(unsafe.Pointer(file)), a1)
	return r
}

func GetFileVersionInfoW(file *uint16, a1 uintptr, size uintptr, data *byte) uintptr {
	r, _, _ := procGetFileVersionInfoW.Call(uintptr(unsafe.Pointer(file)), a1, size, uintptr(unsafe.Pointer(data)))
	return r
}

func VerQueryValueW(data *byte, a1 *uint16, block *unsafe.Pointer, n *uint32) uintptr {
	r, _, _ := procVerQueryValueW.Call(uintptr(unsafe.Pointer(data)), uintptr(unsafe.Pointer(a1)), uintptr(unsafe.Pointer(block)), uintptr(unsafe.Pointer(n)))
	return r
}
