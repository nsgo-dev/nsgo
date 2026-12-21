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
	MFAttributesSetUINT32(self uintptr, guidKey unsafe.Pointer, unValue uintptr)
	//c0:slot 6
	MFBufferSetLength(self uintptr, cbCurrentLength uintptr)
	//c0:slot 42
	MFSampleAddBuffer(self uintptr, pBuffer uintptr)
	//c0:slot 19
	MFTGetInputStatus(self uintptr, dwInputStreamID uintptr, pdwFlags *uint32)
	//c0:slot 14
	MFTGetOutputAvailableType(self uintptr, dwOutputStreamID uintptr, dwTypeIndex uintptr, ppType unsafe.Pointer) uintptr
	//c0:slot 7
	MFTGetOutputStreamInfo(self uintptr, dwOutputStreamID uintptr, pStreamInfo unsafe.Pointer)
	//c0:slot 24
	MFTProcessInput(self uintptr, dwInputStreamID uintptr, pSample uintptr, dwFlags uintptr) uintptr
	//c0:slot 23
	MFTProcessMessage(self uintptr, eMessage uintptr, ulParam uintptr)
	//c0:slot 25
	MFTProcessOutput(self uintptr, dwFlags uintptr, cOutputBufferCount uintptr, pOutputSamples unsafe.Pointer, pdwStatus *uint32) uintptr
	//c0:slot 15
	MFTSetInputType(self uintptr, dwInputStreamID uintptr, pType uintptr, dwFlags uintptr) uintptr
	//c0:slot 16
	MFTSetOutputType(self uintptr, dwOutputStreamID uintptr, pType uintptr, dwFlags uintptr) uintptr
}
