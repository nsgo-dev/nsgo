//go:build windows

package ffi

import (
	"unsafe"
)

func CaptureClose(self uintptr) {
	comCall(self, 6)
}

func CaptureCopyResource(self uintptr, pDstResource uintptr, pSrcResource uintptr) {
	comCall(self, 47, pDstResource, pSrcResource)
}

func CaptureCreateForWindow(self uintptr, window uintptr, riid unsafe.Pointer, result unsafe.Pointer) uintptr {
	return comCall(self, 3, window, uintptr(riid), uintptr(result))
}

func CaptureCreateFreeThread(self uintptr, device uintptr, pixelFormat uintptr, numberOfBuffers uintptr, size uintptr, result unsafe.Pointer) uintptr {
	return comCall(self, 6, device, pixelFormat, numberOfBuffers, size, uintptr(result))
}

func CaptureCreateSession(self uintptr, item uintptr, result unsafe.Pointer) uintptr {
	return comCall(self, 10, item, uintptr(result))
}

func CaptureGetContentSize(self uintptr, value unsafe.Pointer) uintptr {
	return comCall(self, 8, uintptr(value))
}

func CaptureGetInterface(self uintptr, iid unsafe.Pointer, p unsafe.Pointer) uintptr {
	return comCall(self, 3, uintptr(iid), uintptr(p))
}

func CaptureGetSurface(self uintptr, lplpSurface unsafe.Pointer) uintptr {
	return comCall(self, 6, uintptr(lplpSurface))
}

func CaptureItemSize(self uintptr, value unsafe.Pointer) uintptr {
	return comCall(self, 7, uintptr(value))
}

func CaptureMap(self uintptr, pResource uintptr, subresource uintptr, mapType uintptr, mapFlags uintptr, pMappedResource unsafe.Pointer) uintptr {
	return comCall(self, 14, pResource, subresource, mapType, mapFlags, uintptr(pMappedResource))
}

func CaptureNextFrame(self uintptr, result unsafe.Pointer) uintptr {
	return comCall(self, 7, uintptr(result))
}

func CaptureSetCursor(self uintptr, value uintptr) {
	comCall(self, 7, value)
}

func CaptureStart(self uintptr) uintptr {
	return comCall(self, 6)
}

func CaptureTextureDesc(self uintptr, pDesc unsafe.Pointer) {
	comCall(self, 10, uintptr(pDesc))
}

func CaptureUnmap(self uintptr, pResource uintptr, subresource uintptr) {
	comCall(self, 15, pResource, subresource)
}
