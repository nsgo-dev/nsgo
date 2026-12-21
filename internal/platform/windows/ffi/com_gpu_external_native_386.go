//go:build windows

package ffi

import (
	"unsafe"
)

func DXGIResource1CreateSharedHandle(self uintptr, pAttributes uintptr, dwAccess uintptr, lpName uintptr, pHandle *uintptr) uintptr {
	return comCall(self, 13, pAttributes, dwAccess, lpName, uintptr(unsafe.Pointer(pHandle)))
}
