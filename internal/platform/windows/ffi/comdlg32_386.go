//go:build windows

package ffi

import (
	"unsafe"
)

func CommDlgExtendedError() uintptr {
	r, _, _ := procCommDlgExtendedError.Call()
	return r
}

func GetOpenFileNameW(param0 unsafe.Pointer) uintptr {
	r, _, _ := procGetOpenFileNameW.Call(uintptr(param0))
	return r
}
