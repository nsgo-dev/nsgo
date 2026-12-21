//go:build windows

package ffi

import (
	"unsafe"
)

func MFGetGUID(self uintptr, guidKey unsafe.Pointer, pguidValue unsafe.Pointer) uintptr {
	return comCall(self, 10, uintptr(guidKey), uintptr(pguidValue))
}

func MeInsertAudioEffect(self uintptr, pEffect uintptr, fOptional uintptr) uintptr {
	return comCall(self, 61, pEffect, fOptional)
}
