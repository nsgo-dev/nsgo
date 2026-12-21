//go:build windows

package ffi

import (
	"unsafe"
)

func MFCreateSourceReaderFromByteStream(bytes uintptr, a1 uintptr, reader unsafe.Pointer) uintptr {
	r, _, _ := ProcMFCreateSourceReaderFromByteStream.Call(bytes, a1, uintptr(reader))
	return r
}

func MFCreateSourceReaderFromURL(url *uint16, attributes uintptr, reader unsafe.Pointer) uintptr {
	r, _, _ := ProcMFCreateSourceReaderFromURL.Call(uintptr(unsafe.Pointer(url)), attributes, uintptr(reader))
	return r
}

func MFCreateSourceReaderFromMediaSource(source uintptr, attributes uintptr, reader unsafe.Pointer) uintptr {
	r, _, _ := ProcMFCreateSourceReaderFromMediaSource.Call(source, attributes, uintptr(reader))
	return r
}
