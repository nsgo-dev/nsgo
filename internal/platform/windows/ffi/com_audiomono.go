//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// The COM methods of audiomono.go reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:com
type audiomonoMethods interface {
	//c0:slot 10
	MFGetGUID(self uintptr, mfMajorType unsafe.Pointer, major unsafe.Pointer) uintptr
	//c0:slot 61
	MeInsertAudioEffect(self uintptr, t uintptr, a1 uintptr) uintptr
}
