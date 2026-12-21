//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// The COM methods of wic_codecs.go reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:com
type wicCodecsMethods interface {
	//c0:slot 3
	EnumUnknownNext(self uintptr, celt uintptr, rgelt unsafe.Pointer, pceltFetched uintptr) uintptr
	//c0:slot 22
	WICCodecMatchesMimeType(self uintptr, wzMimeType *uint16, pfMatches *int32) uintptr
	//c0:slot 23
	WICCreateComponentEnumerator(self uintptr, componentTypes uintptr, options uintptr, ppIEnumUnknown unsafe.Pointer) uintptr
}
