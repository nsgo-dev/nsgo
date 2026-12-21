//go:build windows

package ffi

import (
	"unsafe"
)

func WTSFreeMemory(pMemory *int32) {
	procWTSFreeMemory.Call(uintptr(unsafe.Pointer(pMemory)))
}

func WTSQuerySessionInformationW(hServer uintptr, sessionId uintptr, wTSInfoClass uintptr, ppBuffer unsafe.Pointer, pBytesReturned *uint32) uintptr {
	r, _, _ := procWTSQuerySessionInformationW.Call(hServer, sessionId, wTSInfoClass, uintptr(ppBuffer), uintptr(unsafe.Pointer(pBytesReturned)))
	return r
}
