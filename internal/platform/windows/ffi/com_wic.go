//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// The COM methods of wic.go reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:com
type wicMethods interface {
	//c0:slot 4
	WICCreateDecoderFromStream(self uintptr, stream uintptr, a1 uintptr, a2 uintptr, decoder unsafe.Pointer) uintptr
	//c0:slot 11
	WICCreateScaler(self uintptr, scaler unsafe.Pointer) uintptr
	//c0:slot 14
	WICCreateStream(self uintptr, stream unsafe.Pointer) uintptr
	//c0:slot 13
	WICDecoderFrame(self uintptr, index uintptr, frame unsafe.Pointer) uintptr
	//c0:slot 12
	WICDecoderGetFrameCount(self uintptr, count *uint32) uintptr
	//c0:slot 3
	WICFactoryCreateDecoderFromFilename(self uintptr, pathUTF16 *uint16, a1 uintptr, genericRead uintptr, wicDecodeMetadataCacheOnDemand uintptr, decoder unsafe.Pointer) uintptr
	//c0:slot 8
	WICScalerInitialize(self uintptr, source uintptr, outW uintptr, outH uintptr, interpolationFant uintptr) uintptr
	//c0:slot 7
	WICSourceCopyPixels(self uintptr, a0 uintptr, a1 uintptr, a2 uintptr, mem unsafe.Pointer) uintptr
	//c0:slot 3
	WICSourceSize(self uintptr, width *uint32, height *uint32) uintptr
	//c0:slot 16
	WICStreamFromMemory(self uintptr, mem uintptr, n uintptr) uintptr
}
