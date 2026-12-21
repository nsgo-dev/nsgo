//go:build windows

package ffi

import (
	"unsafe"
)

func GetConnectivity(self uintptr, flags *uint32) uintptr {
	return comCall(self, 13, uintptr(unsafe.Pointer(flags)))
}

func GetCost(self uintptr, amount *uint32, a1 uintptr) uintptr {
	return comCall(self, 3, uintptr(unsafe.Pointer(amount)), a1)
}
