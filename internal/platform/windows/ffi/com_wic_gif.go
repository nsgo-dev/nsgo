//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// The COM methods of wic_gif.go reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:com
type wicGifMethods interface {
	//c0:slot 12
	WICDecoderFrameCount(self uintptr, pCount *uint32) uintptr
	//c0:slot 8
	WICDecoderMetadata(self uintptr, ppIMetadataQueryReader unsafe.Pointer) uintptr
	//c0:slot 8
	WICFrameMetadata(self uintptr, ppIMetadataQueryReader unsafe.Pointer) uintptr
	//c0:slot 5
	WICMetadataByName(self uintptr, wzName *uint16, pvarValue unsafe.Pointer) uintptr
}
