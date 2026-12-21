//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// The functions of mfplat.dll reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:c
type mfplatCalls interface {
	//c0:fn ProcMFCreateAttributes.Addr()
	MFCreateAttributes(ppMFAttributes unsafe.Pointer, cInitialSize uintptr) uintptr
	//c0:fn procMFCreateDXGIDeviceManager.Addr()
	MFCreateDXGIDeviceManager(resetToken *uint32, ppDeviceManager unsafe.Pointer) uintptr
	//c0:fn ProcMFCreateMFByteStreamOnStream.Addr()
	MFCreateMFByteStreamOnStream(pStream uintptr, ppByteStream unsafe.Pointer) uintptr
	//c0:fn ProcMFCreateMediaType.Addr()
	MFCreateMediaType(ppMFType unsafe.Pointer) uintptr
	//c0:fn procMFCreateMemoryBuffer.Addr()
	MFCreateMemoryBuffer(cbMaxLength uintptr, ppBuffer unsafe.Pointer) uintptr
	//c0:fn procMFCreateSample.Addr()
	MFCreateSample(ppIMFSample unsafe.Pointer) uintptr
	//c0:fn ProcMFStartup.Addr()
	MFStartup(version uintptr, dwFlags uintptr) uintptr
	//c0:fn procMFShutdown.Addr()
	MFShutdown() uintptr
}
