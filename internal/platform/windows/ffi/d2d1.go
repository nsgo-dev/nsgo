//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// The functions of d2d1.dll reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:c
type d2d1Calls interface {
	//c0:fn procD2D1CreateFactory.Addr()
	D2D1CreateFactory(singleThreaded uintptr, iidD2D1Factory1 unsafe.Pointer, a2 uintptr, factory unsafe.Pointer) uintptr
}
