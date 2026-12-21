//go:build windows

package ffi

import (
	"unsafe"
)

func EnumUnknownNext(self uintptr, a0 uintptr, decoder unsafe.Pointer, a2 uintptr) uintptr {
	return comCall(self, 3, a0, uintptr(decoder), a2)
}

func WICCodecMatchesMimeType(self uintptr, name *uint16, matches *int32) uintptr {
	return comCall(self, 22, uintptr(unsafe.Pointer(name)), uintptr(unsafe.Pointer(matches)))
}

func WICCreateComponentEnumerator(self uintptr, wicDecoderComponent uintptr, wicEnumerateDefault uintptr, decoders unsafe.Pointer) uintptr {
	return comCall(self, 23, wicDecoderComponent, wicEnumerateDefault, uintptr(decoders))
}
