//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// The COM methods of videoframe.go reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:com
type videoframeMethods interface {
	//c0:slot 3
	MF2DBufferLock(self uintptr, ppbScanline0 *unsafe.Pointer, plPitch *int32) uintptr
	//c0:slot 4
	MF2DBufferUnlock(self uintptr)
	//c0:slot 15
	MFGetBlob(self uintptr, guidKey unsafe.Pointer, pBuf unsafe.Pointer, cbBufSize uintptr, pcbBlobSize *uint32) uintptr
	//c0:slot 8
	MFGetUINT64(self uintptr, guidKey unsafe.Pointer, punValue *uint64) uintptr
	//c0:slot 5
	MFReaderNativeType(self uintptr, dwStreamIndex uintptr, dwMediaTypeIndex uintptr, ppMediaType unsafe.Pointer) uintptr
	//c0:slot 12
	MFReaderPresentationAttr(self uintptr, dwStreamIndex uintptr, guidAttribute unsafe.Pointer, pvarAttribute unsafe.Pointer) uintptr
	//c0:slot 8
	MFReaderSetPosition(self uintptr, guidTimeFormat unsafe.Pointer, varPosition unsafe.Pointer)
	//c0:slot 21
	MFSetUINT32(self uintptr, guidKey unsafe.Pointer, unValue uintptr)
}
