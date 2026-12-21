//go:build windows

package ffi

import (
	"unsafe"
)

func MFAttributesSetUINT32(self uintptr, guidKey unsafe.Pointer, unValue uintptr) {
	comCall(self, 21, uintptr(guidKey), unValue)
}

func MFBufferSetLength(self uintptr, cbCurrentLength uintptr) {
	comCall(self, 6, cbCurrentLength)
}

func MFSampleAddBuffer(self uintptr, pBuffer uintptr) {
	comCall(self, 42, pBuffer)
}

func MFTGetInputStatus(self uintptr, dwInputStreamID uintptr, pdwFlags *uint32) {
	comCall(self, 19, dwInputStreamID, uintptr(unsafe.Pointer(pdwFlags)))
}

func MFTGetOutputAvailableType(self uintptr, dwOutputStreamID uintptr, dwTypeIndex uintptr, ppType unsafe.Pointer) uintptr {
	return comCall(self, 14, dwOutputStreamID, dwTypeIndex, uintptr(ppType))
}

func MFTGetOutputStreamInfo(self uintptr, dwOutputStreamID uintptr, pStreamInfo unsafe.Pointer) {
	comCall(self, 7, dwOutputStreamID, uintptr(pStreamInfo))
}

func MFTProcessInput(self uintptr, dwInputStreamID uintptr, pSample uintptr, dwFlags uintptr) uintptr {
	return comCall(self, 24, dwInputStreamID, pSample, dwFlags)
}

func MFTProcessMessage(self uintptr, eMessage uintptr, ulParam uintptr) {
	comCall(self, 23, eMessage, ulParam)
}

func MFTProcessOutput(self uintptr, dwFlags uintptr, cOutputBufferCount uintptr, pOutputSamples unsafe.Pointer, pdwStatus *uint32) uintptr {
	return comCall(self, 25, dwFlags, cOutputBufferCount, uintptr(pOutputSamples), uintptr(unsafe.Pointer(pdwStatus)))
}

func MFTSetInputType(self uintptr, dwInputStreamID uintptr, pType uintptr, dwFlags uintptr) uintptr {
	return comCall(self, 15, dwInputStreamID, pType, dwFlags)
}

func MFTSetOutputType(self uintptr, dwOutputStreamID uintptr, pType uintptr, dwFlags uintptr) uintptr {
	return comCall(self, 16, dwOutputStreamID, pType, dwFlags)
}
