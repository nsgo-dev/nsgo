//go:build windows

package ffi

import (
	"math"
	"unsafe"
)

func DCOMPCommit(self uintptr) {
	comCall(self, 3)
}

func DCOMPCreateRectangleClip(self uintptr, clip unsafe.Pointer) uintptr {
	return comCall(self, 22, uintptr(clip))
}

func DCOMPCreateTargetForHwnd(self uintptr, hwnd uintptr, topmost uintptr, target unsafe.Pointer) uintptr {
	return comCall(self, 24, hwnd, topmost, uintptr(target))
}

func DCOMPCreateVisual(self uintptr, visual unsafe.Pointer) uintptr {
	return comCall(self, 6, uintptr(visual))
}

func DCOMPTargetSetRoot(self uintptr, visual uintptr) {
	comCall(self, 3, visual)
}

func DXGIFactoryCreateSwapChainForComposition(self uintptr, pDevice uintptr, pDesc unsafe.Pointer, pRestrictToOutput uintptr, ppSwapChain unsafe.Pointer) uintptr {
	return comCall(self, 24, pDevice, uintptr(pDesc), pRestrictToOutput, uintptr(ppSwapChain))
}

func GeometryGetBounds(self uintptr, worldTransform unsafe.Pointer, bounds unsafe.Pointer) uintptr {
	return comCall(self, 4, uintptr(worldTransform), uintptr(bounds))
}

func VisualAddVisual(self uintptr, visual uintptr, insertAbove uintptr, referenceVisual uintptr) {
	comCall(self, 16, visual, insertAbove, referenceVisual)
}

func VisualRemoveAllVisuals(self uintptr) {
	comCall(self, 18)
}

func VisualRemoveVisual(self uintptr, visual uintptr) {
	comCall(self, 17, visual)
}

func VisualSetClip(self uintptr, clip uintptr) {
	comCall(self, 13, clip)
}

func VisualSetClipRect(self uintptr, rect unsafe.Pointer) {
	comCall(self, 14, uintptr(rect))
}

func VisualSetContent(self uintptr, content uintptr) {
	comCall(self, 15, content)
}

func VisualSetOpacity(self uintptr, opacity float32) {
	comCall(self, 30, uintptr(math.Float32bits(opacity)))
}

func VisualSetTransformMatrix(self uintptr, matrix unsafe.Pointer) {
	comCall(self, 8, uintptr(matrix))
}
