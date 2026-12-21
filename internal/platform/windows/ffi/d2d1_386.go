//go:build windows

package ffi

import (
	"unsafe"
)

func D2D1CreateFactory(factoryType uintptr, riid unsafe.Pointer, pFactoryOptions uintptr, ppIFactory unsafe.Pointer) uintptr {
	r, _, _ := procD2D1CreateFactory.Call(factoryType, uintptr(riid), pFactoryOptions, uintptr(ppIFactory))
	return r
}
