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
	CaptureCopyResource(self uintptr, pDstResource uintptr, pSrcResource uintptr)
	//c0:slot 3
	CaptureCreateForWindow(self uintptr, window uintptr, riid unsafe.Pointer, result unsafe.Pointer) uintptr
	//c0:slot 6
	CaptureCreateFreeThread(self uintptr, device uintptr, pixelFormat uintptr, numberOfBuffers uintptr, size uintptr, result unsafe.Pointer) uintptr
	//c0:slot 10
	CaptureCreateSession(self uintptr, item uintptr, result unsafe.Pointer) uintptr
	//c0:slot 8
	CaptureGetContentSize(self uintptr, value unsafe.Pointer) uintptr
	//c0:slot 3
	CaptureGetInterface(self uintptr, iid unsafe.Pointer, p unsafe.Pointer) uintptr
	//c0:slot 6
	CaptureGetSurface(self uintptr, lplpSurface unsafe.Pointer) uintptr
	//c0:slot 7
	CaptureItemSize(self uintptr, value unsafe.Pointer) uintptr
	//c0:slot 14
	CaptureMap(self uintptr, pResource uintptr, subresource uintptr, mapType uintptr, mapFlags uintptr, pMappedResource unsafe.Pointer) uintptr
	//c0:slot 7
	CaptureNextFrame(self uintptr, result unsafe.Pointer) uintptr
	//c0:slot 7
	CaptureSetCursor(self uintptr, value uintptr)
	//c0:slot 6
	CaptureStart(self uintptr) uintptr
	//c0:slot 10
	CaptureTextureDesc(self uintptr, pDesc unsafe.Pointer)
	//c0:slot 15
	CaptureUnmap(self uintptr, pResource uintptr, subresource uintptr)
}
