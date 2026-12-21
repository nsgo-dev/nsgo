//go:build windows

package ffi

import (
	"unsafe"
)

func MFBufferLock(self uintptr, data unsafe.Pointer, a1 uintptr, size *uint32) uintptr {
	return comCall(self, 3, uintptr(data), a1, uintptr(unsafe.Pointer(size)))
}

func MFBufferUnlock(self uintptr) {
	comCall(self, 4)
}

func MFGetUINT32(self uintptr, mfAudioRate unsafe.Pointer, channels *uint32) uintptr {
	return comCall(self, 7, uintptr(mfAudioRate), uintptr(unsafe.Pointer(channels)))
}

func MFReaderCurrentType(self uintptr, mfFirstAudioStream uintptr, actual unsafe.Pointer) uintptr {
	return comCall(self, 6, mfFirstAudioStream, uintptr(actual))
}

func MFReaderReadSample(self uintptr, mfFirstAudioStream uintptr, a1 uintptr, a2 uintptr, flags *uint32, ts *int64, next unsafe.Pointer) uintptr {
	return comCall(self, 9, mfFirstAudioStream, a1, a2, uintptr(unsafe.Pointer(flags)), uintptr(unsafe.Pointer(ts)), uintptr(next))
}

func MFReaderSelectStream(self uintptr, mfAllStreams uintptr, a1 uintptr) uintptr {
	return comCall(self, 4, mfAllStreams, a1)
}

func MFReaderSetType(self uintptr, mfFirstAudioStream uintptr, a1 uintptr, want uintptr) uintptr {
	return comCall(self, 7, mfFirstAudioStream, a1, want)
}

func MFSampleBuffer(self uintptr, buffer unsafe.Pointer) uintptr {
	return comCall(self, 41, uintptr(buffer))
}

func MFSetGUID(self uintptr, mfMajorType unsafe.Pointer, mfAudioType unsafe.Pointer) uintptr {
	return comCall(self, 24, uintptr(mfMajorType), uintptr(mfAudioType))
}

func MFSetString(self uintptr, mfByteStreamOriginName unsafe.Pointer, a1 *uint16) {
	comCall(self, 25, uintptr(mfByteStreamOriginName), uintptr(unsafe.Pointer(a1)))
}
