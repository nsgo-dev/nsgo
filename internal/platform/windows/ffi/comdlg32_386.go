//go:build windows

package ffi

import (
	"unsafe"
)

func CommDlgExtendedError() uintptr {
	r, _, _ := procCommDlgExtendedError.Call()
	return r
}

func GetOpenFileNameW(ofn unsafe.Pointer) uintptr {
	r, _, _ := procGetOpenFileNameW.Call(uintptr(ofn))
	return r
}
