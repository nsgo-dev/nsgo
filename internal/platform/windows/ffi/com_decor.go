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
	DCGetTarget(self uintptr, target unsafe.Pointer)
	//c0:slot 9
	RTCreateGradientStopCollection(self uintptr, stops unsafe.Pointer, a1 uintptr, d2dGamma22 uintptr, d2dExtendClamp uintptr, collection unsafe.Pointer) uintptr
	//c0:slot 10
	RTCreateLinearGradientBrush(self uintptr, linear unsafe.Pointer, props unsafe.Pointer, collection uintptr, b unsafe.Pointer) uintptr
	//c0:slot 11
	RTCreateRadialGradientBrush(self uintptr, props unsafe.Pointer, props2 unsafe.Pointer, collection uintptr, b unsafe.Pointer) uintptr
}
