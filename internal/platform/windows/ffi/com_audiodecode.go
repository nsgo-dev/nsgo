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
	MFBufferLock(self uintptr, ppbBuffer unsafe.Pointer, pcbMaxLength uintptr, pcbCurrentLength *uint32) uintptr
	//c0:slot 4
	MFBufferUnlock(self uintptr)
	//c0:slot 7
	MFGetUINT32(self uintptr, guidKey unsafe.Pointer, punValue *uint32) uintptr
	//c0:slot 6
	MFReaderCurrentType(self uintptr, dwStreamIndex uintptr, ppMediaType unsafe.Pointer) uintptr
	//c0:slot 9
	MFReaderReadSample(self uintptr, dwStreamIndex uintptr, dwControlFlags uintptr, pdwActualStreamIndex uintptr, pdwStreamFlags *uint32, pllTimestamp *int64, ppSample unsafe.Pointer) uintptr
	//c0:slot 4
	MFReaderSelectStream(self uintptr, dwStreamIndex uintptr, fSelected uintptr) uintptr
	//c0:slot 7
	MFReaderSetType(self uintptr, dwStreamIndex uintptr, pdwReserved uintptr, pMediaType uintptr) uintptr
	//c0:slot 41
	MFSampleBuffer(self uintptr, ppBuffer unsafe.Pointer) uintptr
	//c0:slot 24
	MFSetGUID(self uintptr, guidKey unsafe.Pointer, guidValue unsafe.Pointer) uintptr
	//c0:slot 25
	MFSetString(self uintptr, guidKey unsafe.Pointer, wszValue *uint16)
}
