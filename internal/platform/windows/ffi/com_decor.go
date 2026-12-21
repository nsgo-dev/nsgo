//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// Leaves: Direct2D draws, fills, clips, transforms and makes resources on its own targets, as NSGo implements no Direct2D effect, geometry, sink, brush or bitmap, and a target's text is drawn only by DrawTextLayout and IDWriteTextLayout::Draw, which reenter.
//
//c0:com noreenter
type decorDrawing interface {
	//c0:slot 75
	DCGetTarget(self uintptr, image unsafe.Pointer)
	//c0:slot 9
	RTCreateGradientStopCollection(self uintptr, gradientStops unsafe.Pointer, gradientStopsCount uintptr, colorInterpolationGamma uintptr, extendMode uintptr, gradientStopCollection unsafe.Pointer) uintptr
	//c0:slot 10
	RTCreateLinearGradientBrush(self uintptr, linearGradientBrushProperties unsafe.Pointer, brushProperties unsafe.Pointer, gradientStopCollection uintptr, linearGradientBrush unsafe.Pointer) uintptr
	//c0:slot 11
	RTCreateRadialGradientBrush(self uintptr, radialGradientBrushProperties unsafe.Pointer, brushProperties unsafe.Pointer, gradientStopCollection uintptr, radialGradientBrush unsafe.Pointer) uintptr
}
