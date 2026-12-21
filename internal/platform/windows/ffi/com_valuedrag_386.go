//go:build windows

package ffi

import (
	"unsafe"
)

func DragSourceInitBitmap(self uintptr, sdi unsafe.Pointer, dataObj unsafe.Pointer) uintptr {
	return comCall(self, 3, uintptr(sdi), uintptr(dataObj))
}

func DropTargetHelperDrop(self uintptr, data uintptr, screenAt unsafe.Pointer, eff uintptr) {
	comCall(self, 6, data, uintptr(screenAt), eff)
}

func DropTargetHelperEnter(self uintptr, hwnd uintptr, data uintptr, screenAt unsafe.Pointer, eff uintptr) {
	comCall(self, 3, hwnd, data, uintptr(screenAt), eff)
}

func DropTargetHelperLeave(self uintptr) {
	comCall(self, 4)
}

func DropTargetHelperOver(self uintptr, screenAt unsafe.Pointer, eff uintptr) {
	comCall(self, 5, uintptr(screenAt), eff)
}
