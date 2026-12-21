//go:build windows

package ffi

import (
	"unsafe"
)

func DWriteCreateFactory(dwFactoryShared uintptr, iidDWriteFactory unsafe.Pointer, f unsafe.Pointer) uintptr {
	r, _, _ := procDWriteCreateFactory.Call(dwFactoryShared, uintptr(iidDWriteFactory), uintptr(f))
	return r
}
