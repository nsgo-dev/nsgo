//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// Leaves: Direct2D draws, fills, clips, transforms and makes resources on its own targets, as NSGo implements no Direct2D effect, geometry, sink, brush or bitmap, and a target's text is drawn only by DrawTextLayout and IDWriteTextLayout::Draw, which reenter.
//
//c0:com noreenter
type canvasVerticesDrawing interface {
	//c0:slot 14
	BitmapMap(self uintptr, options uintptr, mappedRect unsafe.Pointer) uintptr
	//c0:slot 15
	BitmapUnmap(self uintptr)
}
