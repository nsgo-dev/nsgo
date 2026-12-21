//go:build windows

package ffi

import (
	"math"
	"unsafe"
)

func DCOMPCommit(self uintptr) {
	comCall(self, 3)
}

func DCOMPCreateRectangleClip(self uintptr, corners unsafe.Pointer) uintptr {
	return comCall(self, 22, uintptr(corners))
}

func DCOMPCreateTargetForHwnd(self uintptr, hwnd uintptr, behindChildren uintptr, target unsafe.Pointer) uintptr {
	return comCall(self, 24, hwnd, behindChildren, uintptr(target))
}

func DCOMPCreateVisual(self uintptr, visual unsafe.Pointer) uintptr {
	return comCall(self, 6, uintptr(visual))
}

func DCOMPTargetSetRoot(self uintptr, root uintptr) {
	comCall(self, 3, root)
}

func DXGIFactoryCreateSwapChainForComposition(self uintptr, d3d uintptr, desc unsafe.Pointer, a2 uintptr, swap unsafe.Pointer) uintptr {
	return comCall(self, 24, d3d, uintptr(desc), a2, uintptr(swap))
}

func GeometryGetBounds(self uintptr, t unsafe.Pointer, b unsafe.Pointer) uintptr {
	return comCall(self, 4, uintptr(t), uintptr(b))
}

func VisualAddVisual(self uintptr, inner uintptr, a1 uintptr, below uintptr) {
	comCall(self, 16, inner, a1, below)
}

func VisualRemoveAllVisuals(self uintptr) {
	comCall(self, 18)
}

func VisualRemoveVisual(self uintptr, outer uintptr) {
	comCall(self, 17, outer)
}

func VisualSetClip(self uintptr, corners uintptr) {
	comCall(self, 13, corners)
}

func VisualSetClipRect(self uintptr, clip unsafe.Pointer) {
	comCall(self, 14, uintptr(clip))
}

func VisualSetContent(self uintptr, swap uintptr) {
	comCall(self, 15, swap)
}

func VisualSetOpacity(self uintptr, a0 float32) {
	comCall(self, 30, uintptr(math.Float32bits(a0)))
}

func VisualSetTransformMatrix(self uintptr, t unsafe.Pointer) {
	comCall(self, 8, uintptr(t))
}
