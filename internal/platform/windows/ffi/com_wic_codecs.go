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
	EnumUnknownNext(self uintptr, a0 uintptr, decoder unsafe.Pointer, a2 uintptr) uintptr
	//c0:slot 22
	WICCodecMatchesMimeType(self uintptr, name *uint16, matches *int32) uintptr
	//c0:slot 23
	WICCreateComponentEnumerator(self uintptr, wicDecoderComponent uintptr, wicEnumerateDefault uintptr, decoders unsafe.Pointer) uintptr
}
