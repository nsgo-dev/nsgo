//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// The functions of mfreadwrite.dll reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:c
type mfreadwriteCalls interface {
	//c0:fn ProcMFCreateSourceReaderFromByteStream.Addr()
	MFCreateSourceReaderFromByteStream(pByteStream uintptr, pAttributes uintptr, ppSourceReader unsafe.Pointer) uintptr
	//c0:fn ProcMFCreateSourceReaderFromURL.Addr()
	MFCreateSourceReaderFromURL(pwszURL *uint16, pAttributes uintptr, ppSourceReader unsafe.Pointer) uintptr
	//c0:fn ProcMFCreateSourceReaderFromMediaSource.Addr()
	MFCreateSourceReaderFromMediaSource(pMediaSource uintptr, pAttributes uintptr, ppSourceReader unsafe.Pointer) uintptr
}
