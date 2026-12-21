//go:build windows

package ffi

import (
	"unsafe"
)

func WICConvertBitmapSource(guidWICPixelFormat32bppPBGRA unsafe.Pointer, frame uintptr, source unsafe.Pointer) uintptr {
	r, _, _ := procWICConvertBitmapSource.Call(uintptr(guidWICPixelFormat32bppPBGRA), frame, uintptr(source))
	return r
}
