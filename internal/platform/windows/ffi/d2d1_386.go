//go:build windows

package ffi

import (
	"unsafe"
)

func D2D1CreateFactory(singleThreaded uintptr, iidD2D1Factory1 unsafe.Pointer, a2 uintptr, factory unsafe.Pointer) uintptr {
	r, _, _ := procD2D1CreateFactory.Call(singleThreaded, uintptr(iidD2D1Factory1), a2, uintptr(factory))
	return r
}
