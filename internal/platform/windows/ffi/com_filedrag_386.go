//go:build windows

package ffi

import (
	"unsafe"
)

func ShellItemArrayBindToHandler(self uintptr, a0 uintptr, bhidDataObject unsafe.Pointer, iidDataObject unsafe.Pointer, data unsafe.Pointer) uintptr {
	return comCall(self, 3, a0, uintptr(bhidDataObject), uintptr(iidDataObject), uintptr(data))
}
