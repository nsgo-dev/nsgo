//go:build windows

package ffi

import (
	"unsafe"
)

func DCGetTarget(self uintptr, image unsafe.Pointer) {
	comCall(self, 75, uintptr(image))
}

func RTCreateGradientStopCollection(self uintptr, gradientStops unsafe.Pointer, gradientStopsCount uintptr, colorInterpolationGamma uintptr, extendMode uintptr, gradientStopCollection unsafe.Pointer) uintptr {
	return comCall(self, 9, uintptr(gradientStops), gradientStopsCount, colorInterpolationGamma, extendMode, uintptr(gradientStopCollection))
}

func RTCreateLinearGradientBrush(self uintptr, linearGradientBrushProperties unsafe.Pointer, brushProperties unsafe.Pointer, gradientStopCollection uintptr, linearGradientBrush unsafe.Pointer) uintptr {
	return comCall(self, 10, uintptr(linearGradientBrushProperties), uintptr(brushProperties), gradientStopCollection, uintptr(linearGradientBrush))
}

func RTCreateRadialGradientBrush(self uintptr, radialGradientBrushProperties unsafe.Pointer, brushProperties unsafe.Pointer, gradientStopCollection uintptr, radialGradientBrush unsafe.Pointer) uintptr {
	return comCall(self, 11, uintptr(radialGradientBrushProperties), uintptr(brushProperties), gradientStopCollection, uintptr(radialGradientBrush))
}
