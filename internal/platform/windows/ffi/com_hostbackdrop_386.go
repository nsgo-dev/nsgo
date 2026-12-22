//go:build windows

package ffi

import (
	"math"
	"unsafe"
)

func CompositorCreateContainerVisual(self uintptr, result unsafe.Pointer) uintptr {
	return comCall(self, 9, uintptr(result))
}

func CompositorCreateSpriteVisual(self uintptr, result unsafe.Pointer) uintptr {
	return comCall(self, 22, uintptr(result))
}

func Compositor3CreateHostBackdropBrush(self uintptr, result unsafe.Pointer) uintptr {
	return comCall(self, 6, uintptr(result))
}

func Compositor5CreateRoundedRectangleGeometry(self uintptr, result unsafe.Pointer) uintptr {
	return comCall(self, 20, uintptr(result))
}

func Compositor6CreateGeometricClipWithGeometry(self uintptr, geometry uintptr, result unsafe.Pointer) uintptr {
	return comCall(self, 7, geometry, uintptr(result))
}

func CompositorDesktopInteropCreateDesktopWindowTarget(self uintptr, hwndTarget uintptr, isTopmost uintptr, result unsafe.Pointer) uintptr {
	return comCall(self, 3, hwndTarget, isTopmost, uintptr(result))
}

func CompositionTargetPutRoot(self uintptr, value uintptr) uintptr {
	return comCall(self, 7, value)
}

func WUCVisualPutClip(self uintptr, value uintptr) uintptr {
	return comCall(self, 15, value)
}

func WUCVisualPutOpacity(self uintptr, value float32) uintptr {
	return comCall(self, 23, uintptr(math.Float32bits(value)))
}

func WUCVisualPutSize(self uintptr, value Point2F) uintptr {
	return comCall(self, 36, uintptr(math.Float32bits(value.X)), uintptr(math.Float32bits(value.Y)))
}

func ContainerVisualGetChildren(self uintptr, value unsafe.Pointer) uintptr {
	return comCall(self, 6, uintptr(value))
}

func VisualCollectionInsertAtTop(self uintptr, newChild uintptr) uintptr {
	return comCall(self, 9, newChild)
}

func VisualCollectionRemove(self uintptr, child uintptr) uintptr {
	return comCall(self, 11, child)
}

func SpriteVisualPutBrush(self uintptr, value uintptr) uintptr {
	return comCall(self, 7, value)
}

func RoundedRectangleGeometryPutCornerRadius(self uintptr, value Point2F) uintptr {
	return comCall(self, 7, uintptr(math.Float32bits(value.X)), uintptr(math.Float32bits(value.Y)))
}

func RoundedRectangleGeometryPutOffset(self uintptr, value Point2F) uintptr {
	return comCall(self, 9, uintptr(math.Float32bits(value.X)), uintptr(math.Float32bits(value.Y)))
}

func RoundedRectangleGeometryPutSize(self uintptr, value Point2F) uintptr {
	return comCall(self, 11, uintptr(math.Float32bits(value.X)), uintptr(math.Float32bits(value.Y)))
}
