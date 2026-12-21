//go:build windows

package ffi

import (
	"unsafe"
)

func GetConnectivity(self uintptr, pConnectivity *uint32) uintptr {
	return comCall(self, 13, uintptr(unsafe.Pointer(pConnectivity)))
}

func GetCost(self uintptr, pCost *uint32, pDestIPAddr uintptr) uintptr {
	return comCall(self, 3, uintptr(unsafe.Pointer(pCost)), pDestIPAddr)
}
