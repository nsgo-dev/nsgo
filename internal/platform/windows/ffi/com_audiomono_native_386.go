//go:build windows

package ffi

import (
	"unsafe"
)

func MFAttributesSetUINT32(self uintptr, mfAudioBits unsafe.Pointer, bits uintptr) {
	comCall(self, 21, uintptr(mfAudioBits), bits)
}

func MFBufferSetLength(self uintptr, size uintptr) {
	comCall(self, 6, size)
}

func MFSampleAddBuffer(self uintptr, buffer uintptr) {
	comCall(self, 42, buffer)
}

func MFTGetInputStatus(self uintptr, a0 uintptr, status *uint32) {
	comCall(self, 19, a0, uintptr(unsafe.Pointer(status)))
}

func MFTGetOutputAvailableType(self uintptr, a0 uintptr, a1 uintptr, offered unsafe.Pointer) uintptr {
	return comCall(self, 14, a0, a1, uintptr(offered))
}

func MFTGetOutputStreamInfo(self uintptr, a0 uintptr, info unsafe.Pointer) {
	comCall(self, 7, a0, uintptr(info))
}

func MFTProcessInput(self uintptr, a0 uintptr, sample uintptr, a2 uintptr) uintptr {
	return comCall(self, 24, a0, sample, a2)
}

func MFTProcessMessage(self uintptr, mftMessageFlush uintptr, a1 uintptr) {
	comCall(self, 23, mftMessageFlush, a1)
}

func MFTProcessOutput(self uintptr, a0 uintptr, a1 uintptr, out unsafe.Pointer, status *uint32) uintptr {
	return comCall(self, 25, a0, a1, uintptr(out), uintptr(unsafe.Pointer(status)))
}

func MFTSetInputType(self uintptr, a0 uintptr, mp3 uintptr, mftSetTypeTestOnly uintptr) uintptr {
	return comCall(self, 15, a0, mp3, mftSetTypeTestOnly)
}

func MFTSetOutputType(self uintptr, a0 uintptr, mono uintptr, a2 uintptr) uintptr {
	return comCall(self, 16, a0, mono, a2)
}
