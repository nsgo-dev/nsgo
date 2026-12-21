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
	MF2DBufferLock(self uintptr, scan0 *unsafe.Pointer, pitch *int32) uintptr
	//c0:slot 4
	MF2DBufferUnlock(self uintptr)
	//c0:slot 15
	MFGetBlob(self uintptr, mfMinimumDisplayAperture unsafe.Pointer, area unsafe.Pointer, a2 uintptr, areaSize *uint32) uintptr
	//c0:slot 8
	MFGetUINT64(self uintptr, mfFrameSize unsafe.Pointer, size *uint64) uintptr
	//c0:slot 5
	MFReaderNativeType(self uintptr, mfFirstVideoStream uintptr, a1 uintptr, native unsafe.Pointer) uintptr
	//c0:slot 12
	MFReaderPresentationAttr(self uintptr, mfMediaSource uintptr, mfPresentationDuration unsafe.Pointer, length unsafe.Pointer) uintptr
	//c0:slot 8
	MFReaderSetPosition(self uintptr, a0 unsafe.Pointer, position unsafe.Pointer)
	//c0:slot 21
	MFSetUINT32(self uintptr, mfReaderVideoProcessing unsafe.Pointer, a1 uintptr)
}
