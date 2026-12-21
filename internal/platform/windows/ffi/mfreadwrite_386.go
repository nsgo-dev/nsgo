//go:build windows

package ffi

import (
	"unsafe"
)

func MFCreateSourceReaderFromByteStream(pByteStream uintptr, pAttributes uintptr, ppSourceReader unsafe.Pointer) uintptr {
	r, _, _ := ProcMFCreateSourceReaderFromByteStream.Call(pByteStream, pAttributes, uintptr(ppSourceReader))
	return r
}

func MFCreateSourceReaderFromURL(pwszURL *uint16, pAttributes uintptr, ppSourceReader unsafe.Pointer) uintptr {
	r, _, _ := ProcMFCreateSourceReaderFromURL.Call(uintptr(unsafe.Pointer(pwszURL)), pAttributes, uintptr(ppSourceReader))
	return r
}

func MFCreateSourceReaderFromMediaSource(pMediaSource uintptr, pAttributes uintptr, ppSourceReader unsafe.Pointer) uintptr {
	r, _, _ := ProcMFCreateSourceReaderFromMediaSource.Call(pMediaSource, pAttributes, uintptr(ppSourceReader))
	return r
}
