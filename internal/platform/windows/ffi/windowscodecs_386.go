//go:build windows

package ffi

import (
	"unsafe"
)

func WICConvertBitmapSource(dstFormat unsafe.Pointer, pISrc uintptr, ppIDst unsafe.Pointer) uintptr {
	r, _, _ := procWICConvertBitmapSource.Call(uintptr(dstFormat), pISrc, uintptr(ppIDst))
	return r
}
