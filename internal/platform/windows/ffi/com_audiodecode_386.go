//go:build windows

package ffi

import (
	"unsafe"
)

func MFBufferLock(self uintptr, ppbBuffer unsafe.Pointer, pcbMaxLength uintptr, pcbCurrentLength *uint32) uintptr {
	return comCall(self, 3, uintptr(ppbBuffer), pcbMaxLength, uintptr(unsafe.Pointer(pcbCurrentLength)))
}

func MFBufferUnlock(self uintptr) {
	comCall(self, 4)
}

func MFGetUINT32(self uintptr, guidKey unsafe.Pointer, punValue *uint32) uintptr {
	return comCall(self, 7, uintptr(guidKey), uintptr(unsafe.Pointer(punValue)))
}

func MFReaderCurrentType(self uintptr, dwStreamIndex uintptr, ppMediaType unsafe.Pointer) uintptr {
	return comCall(self, 6, dwStreamIndex, uintptr(ppMediaType))
}

func MFReaderReadSample(self uintptr, dwStreamIndex uintptr, dwControlFlags uintptr, pdwActualStreamIndex uintptr, pdwStreamFlags *uint32, pllTimestamp *int64, ppSample unsafe.Pointer) uintptr {
	return comCall(self, 9, dwStreamIndex, dwControlFlags, pdwActualStreamIndex, uintptr(unsafe.Pointer(pdwStreamFlags)), uintptr(unsafe.Pointer(pllTimestamp)), uintptr(ppSample))
}

func MFReaderSelectStream(self uintptr, dwStreamIndex uintptr, fSelected uintptr) uintptr {
	return comCall(self, 4, dwStreamIndex, fSelected)
}

func MFReaderSetType(self uintptr, dwStreamIndex uintptr, pdwReserved uintptr, pMediaType uintptr) uintptr {
	return comCall(self, 7, dwStreamIndex, pdwReserved, pMediaType)
}

func MFSampleBuffer(self uintptr, ppBuffer unsafe.Pointer) uintptr {
	return comCall(self, 41, uintptr(ppBuffer))
}

func MFSetGUID(self uintptr, guidKey unsafe.Pointer, guidValue unsafe.Pointer) uintptr {
	return comCall(self, 24, uintptr(guidKey), uintptr(guidValue))
}

func MFSetString(self uintptr, guidKey unsafe.Pointer, wszValue *uint16) {
	comCall(self, 25, uintptr(guidKey), uintptr(unsafe.Pointer(wszValue)))
}
