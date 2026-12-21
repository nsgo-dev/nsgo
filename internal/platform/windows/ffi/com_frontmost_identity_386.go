//go:build windows

package ffi

import (
	"unsafe"
)

func PropertyStoreGetValue(self uintptr, pkeyAppUserModelID unsafe.Pointer, value unsafe.Pointer) uintptr {
	return comCall(self, 5, uintptr(pkeyAppUserModelID), uintptr(value))
}

func ShellItemGetDisplayName(self uintptr, a0 uintptr, display **uint16) uintptr {
	return comCall(self, 5, a0, uintptr(unsafe.Pointer(display)))
}
