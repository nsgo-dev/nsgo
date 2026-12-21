//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// The COM methods of compose.go reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:com
type composeMethods interface {
	//c0:slot 24
	DCOMPCreateTargetForHwnd(self uintptr, hwnd uintptr, topmost uintptr, target unsafe.Pointer) uintptr
	//c0:slot 24
	DXGIFactoryCreateSwapChainForComposition(self uintptr, pDevice uintptr, pDesc unsafe.Pointer, pRestrictToOutput uintptr, ppSwapChain unsafe.Pointer) uintptr
}

// Leaves: DirectComposition builds and commits its own visual tree.
//
//c0:com noreenter
type composeComposition interface {
	//c0:slot 3
	DCOMPCommit(self uintptr)
	//c0:slot 22
	DCOMPCreateRectangleClip(self uintptr, clip unsafe.Pointer) uintptr
	//c0:slot 6
	DCOMPCreateVisual(self uintptr, visual unsafe.Pointer) uintptr
	//c0:slot 3
	DCOMPTargetSetRoot(self uintptr, visual uintptr)
	//c0:slot 16
	VisualAddVisual(self uintptr, visual uintptr, insertAbove uintptr, referenceVisual uintptr)
	//c0:slot 18
	VisualRemoveAllVisuals(self uintptr)
	//c0:slot 17
	VisualRemoveVisual(self uintptr, visual uintptr)
	//c0:slot 13
	VisualSetClip(self uintptr, clip uintptr)
	//c0:slot 14
	VisualSetClipRect(self uintptr, rect unsafe.Pointer)
	//c0:slot 15
	VisualSetContent(self uintptr, content uintptr)
	//c0:slot 30
	VisualSetOpacity(self uintptr, opacity float32)
	//c0:slot 8
	VisualSetTransformMatrix(self uintptr, matrix unsafe.Pointer)
}

// Leaves: Direct2D draws, fills, clips, transforms and makes resources on its own targets, as NSGo implements no Direct2D effect, geometry, sink, brush or bitmap, and a target's text is drawn only by DrawTextLayout and IDWriteTextLayout::Draw, which reenter.
//
//c0:com noreenter
type composeDrawing interface {
	//c0:slot 4
	GeometryGetBounds(self uintptr, worldTransform unsafe.Pointer, bounds unsafe.Pointer) uintptr
}
