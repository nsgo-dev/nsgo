//go:build windows

package ffi

import (
	"unsafe"
)

func MFCreateAttributes(attributes unsafe.Pointer, a1 uintptr) uintptr {
	r, _, _ := ProcMFCreateAttributes.Call(uintptr(attributes), a1)
	return r
}

func MFCreateDXGIDeviceManager(mfManagerToken *uint32, mfManager unsafe.Pointer) uintptr {
	r, _, _ := procMFCreateDXGIDeviceManager.Call(uintptr(unsafe.Pointer(mfManagerToken)), uintptr(mfManager))
	return r
}

func MFCreateMFByteStreamOnStream(stream uintptr, bytes unsafe.Pointer) uintptr {
	r, _, _ := ProcMFCreateMFByteStreamOnStream.Call(stream, uintptr(bytes))
	return r
}

func MFCreateMediaType(mt unsafe.Pointer) uintptr {
	r, _, _ := ProcMFCreateMediaType.Call(uintptr(mt))
	return r
}

func MFCreateMemoryBuffer(size uintptr, buffer unsafe.Pointer) uintptr {
	r, _, _ := procMFCreateMemoryBuffer.Call(size, uintptr(buffer))
	return r
}

func MFCreateSample(sample unsafe.Pointer) uintptr {
	r, _, _ := procMFCreateSample.Call(uintptr(sample))
	return r
}

func MFStartup(mfVersion uintptr, mfStartupFull uintptr) uintptr {
	r, _, _ := ProcMFStartup.Call(mfVersion, mfStartupFull)
	return r
}

func MFShutdown() uintptr {
	r, _, _ := procMFShutdown.Call()
	return r
}
