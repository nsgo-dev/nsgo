//go:build windows

package ffi

import (
	"unsafe"
)

func DragSourceInitBitmap(self uintptr, pshdi unsafe.Pointer, pDataObject unsafe.Pointer) uintptr {
	return comCall(self, 3, uintptr(pshdi), uintptr(pDataObject))
}

func DropTargetHelperDrop(self uintptr, pDataObject uintptr, ppt unsafe.Pointer, dwEffect uintptr) {
	comCall(self, 6, pDataObject, uintptr(ppt), dwEffect)
}

func DropTargetHelperEnter(self uintptr, hwndTarget uintptr, pDataObject uintptr, ppt unsafe.Pointer, dwEffect uintptr) {
	comCall(self, 3, hwndTarget, pDataObject, uintptr(ppt), dwEffect)
}

func DropTargetHelperLeave(self uintptr) {
	comCall(self, 4)
}

func DropTargetHelperOver(self uintptr, ppt unsafe.Pointer, dwEffect uintptr) {
	comCall(self, 5, uintptr(ppt), dwEffect)
}
