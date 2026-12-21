//go:build windows

package ffi

import (
	"unsafe"
)

func MFGetGUID(self uintptr, mfMajorType unsafe.Pointer, major unsafe.Pointer) uintptr {
	return comCall(self, 10, uintptr(mfMajorType), uintptr(major))
}

func MeInsertAudioEffect(self uintptr, t uintptr, a1 uintptr) uintptr {
	return comCall(self, 61, t, a1)
}
