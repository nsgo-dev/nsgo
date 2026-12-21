//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// The COM methods of valuedrag.go reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:com
type valuedragMethods interface {
	//c0:slot 3
	DragSourceInitBitmap(self uintptr, pshdi unsafe.Pointer, pDataObject unsafe.Pointer) uintptr
	//c0:slot 6
	DropTargetHelperDrop(self uintptr, pDataObject uintptr, ppt unsafe.Pointer, dwEffect uintptr)
	//c0:slot 3
	DropTargetHelperEnter(self uintptr, hwndTarget uintptr, pDataObject uintptr, ppt unsafe.Pointer, dwEffect uintptr)
	//c0:slot 4
	DropTargetHelperLeave(self uintptr)
	//c0:slot 5
	DropTargetHelperOver(self uintptr, ppt unsafe.Pointer, dwEffect uintptr)
}
