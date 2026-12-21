//go:build windows

package ffi

import (
	"unsafe"
)

func DXGIResource1CreateSharedHandle(self uintptr, a0 uintptr, a1 uintptr, a2 uintptr, handle *uintptr) uintptr {
	return comCall(self, 13, a0, a1, a2, uintptr(unsafe.Pointer(handle)))
}
