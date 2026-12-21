//go:build windows

package ffi

import (
	"unsafe"
)

func CommDlgExtendedError() uintptr {
	r, _, _ := procCommDlgExtendedError.Call()
	return r
}

func GetOpenFileNameW(lpofn unsafe.Pointer) uintptr {
	r, _, _ := procGetOpenFileNameW.Call(uintptr(lpofn))
	return r
}
