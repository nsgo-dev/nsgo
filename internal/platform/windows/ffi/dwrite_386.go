//go:build windows

package ffi

import (
	"unsafe"
)

func DWriteCreateFactory(factoryType uintptr, iid unsafe.Pointer, factory unsafe.Pointer) uintptr {
	r, _, _ := procDWriteCreateFactory.Call(factoryType, uintptr(iid), uintptr(factory))
	return r
}
