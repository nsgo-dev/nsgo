//go:build windows

package ffi

import (
	"unsafe"
)

func MF2DBufferLock(self uintptr, scan0 *unsafe.Pointer, pitch *int32) uintptr {
	return comCall(self, 3, uintptr(unsafe.Pointer(scan0)), uintptr(unsafe.Pointer(pitch)))
}

func MF2DBufferUnlock(self uintptr) {
	comCall(self, 4)
}

func MFGetBlob(self uintptr, mfMinimumDisplayAperture unsafe.Pointer, area unsafe.Pointer, a2 uintptr, areaSize *uint32) uintptr {
	return comCall(self, 15, uintptr(mfMinimumDisplayAperture), uintptr(area), a2, uintptr(unsafe.Pointer(areaSize)))
}

func MFGetUINT64(self uintptr, mfFrameSize unsafe.Pointer, size *uint64) uintptr {
	return comCall(self, 8, uintptr(mfFrameSize), uintptr(unsafe.Pointer(size)))
}

func MFReaderNativeType(self uintptr, mfFirstVideoStream uintptr, a1 uintptr, native unsafe.Pointer) uintptr {
	return comCall(self, 5, mfFirstVideoStream, a1, uintptr(native))
}

func MFReaderPresentationAttr(self uintptr, mfMediaSource uintptr, mfPresentationDuration unsafe.Pointer, length unsafe.Pointer) uintptr {
	return comCall(self, 12, mfMediaSource, uintptr(mfPresentationDuration), uintptr(length))
}

func MFReaderSetPosition(self uintptr, a0 unsafe.Pointer, position unsafe.Pointer) {
	comCall(self, 8, uintptr(a0), uintptr(position))
}

func MFSetUINT32(self uintptr, mfReaderVideoProcessing unsafe.Pointer, a1 uintptr) {
	comCall(self, 21, uintptr(mfReaderVideoProcessing), a1)
}
