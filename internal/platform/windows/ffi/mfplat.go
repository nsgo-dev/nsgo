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
	MFCreateAttributes(attributes unsafe.Pointer, a1 uintptr) uintptr
	//c0:fn procMFCreateDXGIDeviceManager.Addr()
	MFCreateDXGIDeviceManager(mfManagerToken *uint32, mfManager unsafe.Pointer) uintptr
	//c0:fn ProcMFCreateMFByteStreamOnStream.Addr()
	MFCreateMFByteStreamOnStream(stream uintptr, bytes unsafe.Pointer) uintptr
	//c0:fn ProcMFCreateMediaType.Addr()
	MFCreateMediaType(mt unsafe.Pointer) uintptr
	//c0:fn procMFCreateMemoryBuffer.Addr()
	MFCreateMemoryBuffer(size uintptr, buffer unsafe.Pointer) uintptr
	//c0:fn procMFCreateSample.Addr()
	MFCreateSample(sample unsafe.Pointer) uintptr
	//c0:fn ProcMFStartup.Addr()
	MFStartup(mfVersion uintptr, mfStartupFull uintptr) uintptr
	//c0:fn procMFShutdown.Addr()
	MFShutdown() uintptr
}
