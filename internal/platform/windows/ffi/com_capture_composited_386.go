//go:build windows

package ffi

import (
	"unsafe"
)

func CaptureClose(self uintptr) {
	comCall(self, 6)
}

func CaptureCopyResource(self uintptr, readable uintptr, texture uintptr) {
	comCall(self, 47, readable, texture)
}

func CaptureCreateForWindow(self uintptr, hwnd uintptr, iidCaptureItem unsafe.Pointer, item unsafe.Pointer) uintptr {
	return comCall(self, 3, hwnd, uintptr(iidCaptureItem), uintptr(item))
}

func CaptureCreateFreeThread(self uintptr, winrt uintptr, dxgiFormatBGRA uintptr, a2 uintptr, extent uintptr, pool unsafe.Pointer) uintptr {
	return comCall(self, 6, winrt, dxgiFormatBGRA, a2, extent, uintptr(pool))
}

func CaptureCreateSession(self uintptr, item uintptr, session unsafe.Pointer) uintptr {
	return comCall(self, 10, item, uintptr(session))
}

func CaptureGetContentSize(self uintptr, size unsafe.Pointer) uintptr {
	return comCall(self, 8, uintptr(size))
}

func CaptureGetInterface(self uintptr, iidCaptureTexture unsafe.Pointer, texture unsafe.Pointer) uintptr {
	return comCall(self, 3, uintptr(iidCaptureTexture), uintptr(texture))
}

func CaptureGetSurface(self uintptr, surface unsafe.Pointer) uintptr {
	return comCall(self, 6, uintptr(surface))
}

func CaptureItemSize(self uintptr, size unsafe.Pointer) uintptr {
	return comCall(self, 7, uintptr(size))
}

func CaptureMap(self uintptr, readable uintptr, a1 uintptr, mapRead uintptr, a3 uintptr, mapped unsafe.Pointer) uintptr {
	return comCall(self, 14, readable, a1, mapRead, a3, uintptr(mapped))
}

func CaptureNextFrame(self uintptr, frame unsafe.Pointer) uintptr {
	return comCall(self, 7, uintptr(frame))
}

func CaptureSetCursor(self uintptr, a0 uintptr) {
	comCall(self, 7, a0)
}

func CaptureStart(self uintptr) uintptr {
	return comCall(self, 6)
}

func CaptureTextureDesc(self uintptr, desc unsafe.Pointer) {
	comCall(self, 10, uintptr(desc))
}

func CaptureUnmap(self uintptr, readable uintptr, a1 uintptr) {
	comCall(self, 15, readable, a1)
}
