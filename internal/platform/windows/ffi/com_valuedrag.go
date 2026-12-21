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
	DragSourceInitBitmap(self uintptr, sdi unsafe.Pointer, dataObj unsafe.Pointer) uintptr
	//c0:slot 6
	DropTargetHelperDrop(self uintptr, data uintptr, screenAt unsafe.Pointer, eff uintptr)
	//c0:slot 3
	DropTargetHelperEnter(self uintptr, hwnd uintptr, data uintptr, screenAt unsafe.Pointer, eff uintptr)
	//c0:slot 4
	DropTargetHelperLeave(self uintptr)
	//c0:slot 5
	DropTargetHelperOver(self uintptr, screenAt unsafe.Pointer, eff uintptr)
}
