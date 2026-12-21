//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// The COM methods of audiomono_native.go reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:com
type audiomonoNativeMethods interface {
	//c0:slot 21
	MFAttributesSetUINT32(self uintptr, mfAudioBits unsafe.Pointer, bits uintptr)
	//c0:slot 6
	MFBufferSetLength(self uintptr, size uintptr)
	//c0:slot 42
	MFSampleAddBuffer(self uintptr, buffer uintptr)
	//c0:slot 19
	MFTGetInputStatus(self uintptr, a0 uintptr, status *uint32)
	//c0:slot 14
	MFTGetOutputAvailableType(self uintptr, a0 uintptr, a1 uintptr, offered unsafe.Pointer) uintptr
	//c0:slot 7
	MFTGetOutputStreamInfo(self uintptr, a0 uintptr, info unsafe.Pointer)
	//c0:slot 24
	MFTProcessInput(self uintptr, a0 uintptr, sample uintptr, a2 uintptr) uintptr
	//c0:slot 23
	MFTProcessMessage(self uintptr, mftMessageFlush uintptr, a1 uintptr)
	//c0:slot 25
	MFTProcessOutput(self uintptr, a0 uintptr, a1 uintptr, out unsafe.Pointer, status *uint32) uintptr
	//c0:slot 15
	MFTSetInputType(self uintptr, a0 uintptr, mp3 uintptr, mftSetTypeTestOnly uintptr) uintptr
	//c0:slot 16
	MFTSetOutputType(self uintptr, a0 uintptr, mono uintptr, a2 uintptr) uintptr
}
