//go:build windows

package ffi

import (
	"unsafe"
)

func MF2DBufferLock(self uintptr, ppbScanline0 *unsafe.Pointer, plPitch *int32) uintptr {
	return comCall(self, 3, uintptr(unsafe.Pointer(ppbScanline0)), uintptr(unsafe.Pointer(plPitch)))
}

func MF2DBufferUnlock(self uintptr) {
	comCall(self, 4)
}

func MFGetBlob(self uintptr, guidKey unsafe.Pointer, pBuf unsafe.Pointer, cbBufSize uintptr, pcbBlobSize *uint32) uintptr {
	return comCall(self, 15, uintptr(guidKey), uintptr(pBuf), cbBufSize, uintptr(unsafe.Pointer(pcbBlobSize)))
}

func MFGetUINT64(self uintptr, guidKey unsafe.Pointer, punValue *uint64) uintptr {
	return comCall(self, 8, uintptr(guidKey), uintptr(unsafe.Pointer(punValue)))
}

func MFReaderNativeType(self uintptr, dwStreamIndex uintptr, dwMediaTypeIndex uintptr, ppMediaType unsafe.Pointer) uintptr {
	return comCall(self, 5, dwStreamIndex, dwMediaTypeIndex, uintptr(ppMediaType))
}

func MFReaderPresentationAttr(self uintptr, dwStreamIndex uintptr, guidAttribute unsafe.Pointer, pvarAttribute unsafe.Pointer) uintptr {
	return comCall(self, 12, dwStreamIndex, uintptr(guidAttribute), uintptr(pvarAttribute))
}

func MFReaderSetPosition(self uintptr, guidTimeFormat unsafe.Pointer, varPosition unsafe.Pointer) {
	comCall(self, 8, uintptr(guidTimeFormat), uintptr(varPosition))
}

func MFSetUINT32(self uintptr, guidKey unsafe.Pointer, unValue uintptr) {
	comCall(self, 21, uintptr(guidKey), unValue)
}
