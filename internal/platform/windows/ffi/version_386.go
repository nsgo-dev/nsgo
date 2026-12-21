//go:build windows

package ffi

import (
	"unsafe"
)

func GetFileVersionInfoSizeW(lptstrFilename *uint16, lpdwHandle uintptr) uintptr {
	r, _, _ := procGetFileVersionInfoSizeW.Call(uintptr(unsafe.Pointer(lptstrFilename)), lpdwHandle)
	return r
}

func GetFileVersionInfoW(lptstrFilename *uint16, dwHandle uintptr, dwLen uintptr, lpData *byte) uintptr {
	r, _, _ := procGetFileVersionInfoW.Call(uintptr(unsafe.Pointer(lptstrFilename)), dwHandle, dwLen, uintptr(unsafe.Pointer(lpData)))
	return r
}

func VerQueryValueW(pBlock *byte, lpSubBlock *uint16, lplpBuffer *unsafe.Pointer, puLen *uint32) uintptr {
	r, _, _ := procVerQueryValueW.Call(uintptr(unsafe.Pointer(pBlock)), uintptr(unsafe.Pointer(lpSubBlock)), uintptr(unsafe.Pointer(lplpBuffer)), uintptr(unsafe.Pointer(puLen)))
	return r
}
