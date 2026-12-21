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
	D2D1CreateFactory(factoryType uintptr, riid unsafe.Pointer, pFactoryOptions uintptr, ppIFactory unsafe.Pointer) uintptr
}
