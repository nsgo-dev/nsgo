//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// The COM methods of canvas.go reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:com
type canvasMethods interface {
	//c0:slot 58
	LayoutDraw(self uintptr, clientDrawingContext unsafe.Pointer, renderer unsafe.Pointer, originX float32, originY float32)
	//c0:slot 42
	RTFlush(self uintptr, tag1 uintptr, tag2 uintptr)
}

// Leaves: Direct2D draws, fills, clips, transforms and makes resources on its own targets, as NSGo implements no Direct2D effect, geometry, sink, brush or bitmap, and a target's text is drawn only by DrawTextLayout and IDWriteTextLayout::Draw, which reenter.
//
//c0:com noreenter
type canvasDrawing interface {
	//c0:slot 8
	BitmapCopyFromBitmap(self uintptr, destPoint uintptr, bitmap uintptr, srcRect unsafe.Pointer) uintptr
	//c0:slot 10
	BitmapCopyFromMemory(self uintptr, dstRect uintptr, srcData *byte, pitch uintptr) uintptr
	//c0:slot 70
	DCGetImageLocalBounds(self uintptr, image uintptr, localBounds unsafe.Pointer)
	//c0:slot 78
	DCSetPrimitiveBlend(self uintptr, primitiveBlend uintptr)
	//c0:slot 7
	RTCreateBitmapBrush(self uintptr, bitmap uintptr, bitmapBrushProperties unsafe.Pointer, brushProperties unsafe.Pointer, bitmapBrush unsafe.Pointer)
}

// Leaves: DirectWrite's factories, formats, typographies, fonts, families, collections and fallbacks involve no NSGo object; NSGo's are only a layout's inline objects and drawing effects.
//
//c0:com noreenter
type canvasFonts interface {
	//c0:slot 14
	FontFaceGlyphOutline(self uintptr, emSize float32, glyphIndices uintptr, glyphAdvances uintptr, glyphOffsets uintptr, glyphCount uintptr, isSideways uintptr, isRightToLeft uintptr, geometrySink uintptr)
}
