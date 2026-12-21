//go:build windows

package ffi

import (
	"unsafe"
)

func WTSFreeMemory(buf *int32) {
	procWTSFreeMemory.Call(uintptr(unsafe.Pointer(buf)))
}

func WTSQuerySessionInformationW(currentServer uintptr, currentSession uintptr, connectState uintptr, buf unsafe.Pointer, size *uint32) uintptr {
	r, _, _ := procWTSQuerySessionInformationW.Call(currentServer, currentSession, connectState, uintptr(buf), uintptr(unsafe.Pointer(size)))
	return r
}
