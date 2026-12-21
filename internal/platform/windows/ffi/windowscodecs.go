//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// The functions of windowscodecs.dll reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:c
type windowscodecsCalls interface {
	//c0:fn procWICConvertBitmapSource.Addr()
	WICConvertBitmapSource(guidWICPixelFormat32bppPBGRA unsafe.Pointer, frame uintptr, source unsafe.Pointer) uintptr
}
