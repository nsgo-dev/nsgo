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
	WICCreateDecoderFromStream(self uintptr, pIStream uintptr, pguidVendor uintptr, metadataOptions uintptr, ppIDecoder unsafe.Pointer) uintptr
	//c0:slot 11
	WICCreateScaler(self uintptr, ppIBitmapScaler unsafe.Pointer) uintptr
	//c0:slot 14
	WICCreateStream(self uintptr, ppIWICStream unsafe.Pointer) uintptr
	//c0:slot 13
	WICDecoderFrame(self uintptr, index uintptr, ppIBitmapFrame unsafe.Pointer) uintptr
	//c0:slot 12
	WICDecoderGetFrameCount(self uintptr, pCount *uint32) uintptr
	//c0:slot 3
	WICFactoryCreateDecoderFromFilename(self uintptr, wzFilename *uint16, pguidVendor uintptr, dwDesiredAccess uintptr, metadataOptions uintptr, ppIDecoder unsafe.Pointer) uintptr
	//c0:slot 8
	WICScalerInitialize(self uintptr, pISource uintptr, uiWidth uintptr, uiHeight uintptr, mode uintptr) uintptr
	//c0:slot 7
	WICSourceCopyPixels(self uintptr, prc uintptr, cbStride uintptr, cbBufferSize uintptr, pbBuffer unsafe.Pointer) uintptr
	//c0:slot 3
	WICSourceSize(self uintptr, puiWidth *uint32, puiHeight *uint32) uintptr
	//c0:slot 16
	WICStreamFromMemory(self uintptr, pbBuffer uintptr, cbBufferSize uintptr) uintptr
}
