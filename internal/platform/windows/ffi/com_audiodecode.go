//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// The COM methods of audiodecode.go reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:com
type audiodecodeMethods interface {
	//c0:slot 3
	MFBufferLock(self uintptr, data unsafe.Pointer, a1 uintptr, size *uint32) uintptr
	//c0:slot 4
	MFBufferUnlock(self uintptr)
	//c0:slot 7
	MFGetUINT32(self uintptr, mfAudioRate unsafe.Pointer, channels *uint32) uintptr
	//c0:slot 6
	MFReaderCurrentType(self uintptr, mfFirstAudioStream uintptr, actual unsafe.Pointer) uintptr
	//c0:slot 9
	MFReaderReadSample(self uintptr, mfFirstAudioStream uintptr, a1 uintptr, a2 uintptr, flags *uint32, ts *int64, next unsafe.Pointer) uintptr
	//c0:slot 4
	MFReaderSelectStream(self uintptr, mfAllStreams uintptr, a1 uintptr) uintptr
	//c0:slot 7
	MFReaderSetType(self uintptr, mfFirstAudioStream uintptr, a1 uintptr, want uintptr) uintptr
	//c0:slot 41
	MFSampleBuffer(self uintptr, buffer unsafe.Pointer) uintptr
	//c0:slot 24
	MFSetGUID(self uintptr, mfMajorType unsafe.Pointer, mfAudioType unsafe.Pointer) uintptr
	//c0:slot 25
	MFSetString(self uintptr, mfByteStreamOriginName unsafe.Pointer, a1 *uint16)
}
