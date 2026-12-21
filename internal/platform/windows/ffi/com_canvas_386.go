//go:build windows

package ffi

import (
	"math"
	"unsafe"
)

func BitmapCopyFromBitmap(self uintptr, a0 uintptr, target uintptr, r unsafe.Pointer) uintptr {
	return comCall(self, 8, a0, target, uintptr(r))
}

func BitmapCopyFromMemory(self uintptr, a0 uintptr, pix *byte, a2 uintptr) uintptr {
	return comCall(self, 10, a0, uintptr(unsafe.Pointer(pix)), a2)
}

func DCGetImageLocalBounds(self uintptr, list uintptr, bounds unsafe.Pointer) {
	comCall(self, 70, list, uintptr(bounds))
}

func DCSetPrimitiveBlend(self uintptr, d2dBlendCopy uintptr) {
	comCall(self, 78, d2dBlendCopy)
}

func FontFaceGlyphOutline(self uintptr, emSize float32, indices uintptr, advances uintptr, offsets uintptr, count uintptr, sideways uintptr, a6 uintptr, sink uintptr) {
	comCall(self, 14, uintptr(math.Float32bits(emSize)), indices, advances, offsets, count, sideways, a6, sink)
}

func LayoutDraw(self uintptr, ctx unsafe.Pointer, textRendererObj unsafe.Pointer, x float32, shift float32) {
	comCall(self, 58, uintptr(ctx), uintptr(textRendererObj), uintptr(math.Float32bits(x)), uintptr(math.Float32bits(shift)))
}

func RTCreateBitmapBrush(self uintptr, bmp uintptr, bitmapProps unsafe.Pointer, brushProps unsafe.Pointer, b unsafe.Pointer) {
	comCall(self, 7, bmp, uintptr(bitmapProps), uintptr(brushProps), uintptr(b))
}

func RTFlush(self uintptr, a0 uintptr, a1 uintptr) {
	comCall(self, 42, a0, a1)
}
