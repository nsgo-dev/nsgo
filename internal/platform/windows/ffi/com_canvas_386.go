//go:build windows

package ffi

import (
	"math"
	"unsafe"
)

func BitmapCopyFromBitmap(self uintptr, destPoint uintptr, bitmap uintptr, srcRect unsafe.Pointer) uintptr {
	return comCall(self, 8, destPoint, bitmap, uintptr(srcRect))
}

func BitmapCopyFromMemory(self uintptr, dstRect uintptr, srcData *byte, pitch uintptr) uintptr {
	return comCall(self, 10, dstRect, uintptr(unsafe.Pointer(srcData)), pitch)
}

func DCGetImageLocalBounds(self uintptr, image uintptr, localBounds unsafe.Pointer) {
	comCall(self, 70, image, uintptr(localBounds))
}

func DCSetPrimitiveBlend(self uintptr, primitiveBlend uintptr) {
	comCall(self, 78, primitiveBlend)
}

func FontFaceGlyphOutline(self uintptr, emSize float32, glyphIndices uintptr, glyphAdvances uintptr, glyphOffsets uintptr, glyphCount uintptr, isSideways uintptr, isRightToLeft uintptr, geometrySink uintptr) {
	comCall(self, 14, uintptr(math.Float32bits(emSize)), glyphIndices, glyphAdvances, glyphOffsets, glyphCount, isSideways, isRightToLeft, geometrySink)
}

func LayoutDraw(self uintptr, clientDrawingContext unsafe.Pointer, renderer unsafe.Pointer, originX float32, originY float32) {
	comCall(self, 58, uintptr(clientDrawingContext), uintptr(renderer), uintptr(math.Float32bits(originX)), uintptr(math.Float32bits(originY)))
}

func RTCreateBitmapBrush(self uintptr, bitmap uintptr, bitmapBrushProperties unsafe.Pointer, brushProperties unsafe.Pointer, bitmapBrush unsafe.Pointer) {
	comCall(self, 7, bitmap, uintptr(bitmapBrushProperties), uintptr(brushProperties), uintptr(bitmapBrush))
}

func RTFlush(self uintptr, tag1 uintptr, tag2 uintptr) {
	comCall(self, 42, tag1, tag2)
}
