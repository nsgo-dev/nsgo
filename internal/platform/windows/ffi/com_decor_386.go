//go:build windows

package ffi

import (
	"unsafe"
)

func DCGetTarget(self uintptr, target unsafe.Pointer) {
	comCall(self, 75, uintptr(target))
}

func RTCreateGradientStopCollection(self uintptr, stops unsafe.Pointer, a1 uintptr, d2dGamma22 uintptr, d2dExtendClamp uintptr, collection unsafe.Pointer) uintptr {
	return comCall(self, 9, uintptr(stops), a1, d2dGamma22, d2dExtendClamp, uintptr(collection))
}

func RTCreateLinearGradientBrush(self uintptr, linear unsafe.Pointer, props unsafe.Pointer, collection uintptr, b unsafe.Pointer) uintptr {
	return comCall(self, 10, uintptr(linear), uintptr(props), collection, uintptr(b))
}

func RTCreateRadialGradientBrush(self uintptr, props unsafe.Pointer, props2 unsafe.Pointer, collection uintptr, b unsafe.Pointer) uintptr {
	return comCall(self, 11, uintptr(props), uintptr(props2), collection, uintptr(b))
}
