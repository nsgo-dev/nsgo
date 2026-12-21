//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// The COM methods of capture_composited.go reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:com
type captureCompositedMethods interface {
	//c0:slot 6
	CaptureClose(self uintptr)
	//c0:slot 47
	CaptureCopyResource(self uintptr, readable uintptr, texture uintptr)
	//c0:slot 3
	CaptureCreateForWindow(self uintptr, hwnd uintptr, iidCaptureItem unsafe.Pointer, item unsafe.Pointer) uintptr
	//c0:slot 6
	CaptureCreateFreeThread(self uintptr, winrt uintptr, dxgiFormatBGRA uintptr, a2 uintptr, extent uintptr, pool unsafe.Pointer) uintptr
	//c0:slot 10
	CaptureCreateSession(self uintptr, item uintptr, session unsafe.Pointer) uintptr
	//c0:slot 8
	CaptureGetContentSize(self uintptr, size unsafe.Pointer) uintptr
	//c0:slot 3
	CaptureGetInterface(self uintptr, iidCaptureTexture unsafe.Pointer, texture unsafe.Pointer) uintptr
	//c0:slot 6
	CaptureGetSurface(self uintptr, surface unsafe.Pointer) uintptr
	//c0:slot 7
	CaptureItemSize(self uintptr, size unsafe.Pointer) uintptr
	//c0:slot 14
	CaptureMap(self uintptr, readable uintptr, a1 uintptr, mapRead uintptr, a3 uintptr, mapped unsafe.Pointer) uintptr
	//c0:slot 7
	CaptureNextFrame(self uintptr, frame unsafe.Pointer) uintptr
	//c0:slot 7
	CaptureSetCursor(self uintptr, a0 uintptr)
	//c0:slot 6
	CaptureStart(self uintptr) uintptr
	//c0:slot 10
	CaptureTextureDesc(self uintptr, desc unsafe.Pointer)
	//c0:slot 15
	CaptureUnmap(self uintptr, readable uintptr, a1 uintptr)
}
