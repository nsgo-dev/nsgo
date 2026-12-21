//go:build windows

package ffi

import (
	"unsafe"
)

func MFCreateAttributes(ppMFAttributes unsafe.Pointer, cInitialSize uintptr) uintptr {
	r, _, _ := ProcMFCreateAttributes.Call(uintptr(ppMFAttributes), cInitialSize)
	return r
}

func MFCreateDXGIDeviceManager(resetToken *uint32, ppDeviceManager unsafe.Pointer) uintptr {
	r, _, _ := procMFCreateDXGIDeviceManager.Call(uintptr(unsafe.Pointer(resetToken)), uintptr(ppDeviceManager))
	return r
}

func MFCreateMFByteStreamOnStream(pStream uintptr, ppByteStream unsafe.Pointer) uintptr {
	r, _, _ := ProcMFCreateMFByteStreamOnStream.Call(pStream, uintptr(ppByteStream))
	return r
}

func MFCreateMediaType(ppMFType unsafe.Pointer) uintptr {
	r, _, _ := ProcMFCreateMediaType.Call(uintptr(ppMFType))
	return r
}

func MFCreateMemoryBuffer(cbMaxLength uintptr, ppBuffer unsafe.Pointer) uintptr {
	r, _, _ := procMFCreateMemoryBuffer.Call(cbMaxLength, uintptr(ppBuffer))
	return r
}

func MFCreateSample(ppIMFSample unsafe.Pointer) uintptr {
	r, _, _ := procMFCreateSample.Call(uintptr(ppIMFSample))
	return r
}

func MFStartup(version uintptr, dwFlags uintptr) uintptr {
	r, _, _ := ProcMFStartup.Call(version, dwFlags)
	return r
}

func MFShutdown() uintptr {
	r, _, _ := procMFShutdown.Call()
	return r
}
