//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// Leaves: Windows.UI.Composition builds a popup's host backdrop from the
// compositor's own objects, which NSGo implements none of; the slots count
// IInspectable's six methods, and the desktop interop's IUnknown's three.
//
//c0:com noreenter
type hostBackdropComposition interface {
	//c0:slot 9
	CompositorCreateContainerVisual(self uintptr, result unsafe.Pointer) uintptr
	//c0:slot 22
	CompositorCreateSpriteVisual(self uintptr, result unsafe.Pointer) uintptr
	//c0:slot 6
	Compositor3CreateHostBackdropBrush(self uintptr, result unsafe.Pointer) uintptr
	//c0:slot 20
	Compositor5CreateRoundedRectangleGeometry(self uintptr, result unsafe.Pointer) uintptr
	//c0:slot 7
	Compositor6CreateGeometricClipWithGeometry(self uintptr, geometry uintptr, result unsafe.Pointer) uintptr
	//c0:slot 3
	CompositorDesktopInteropCreateDesktopWindowTarget(self uintptr, hwndTarget uintptr, isTopmost uintptr, result unsafe.Pointer) uintptr
	//c0:slot 7
	CompositionTargetPutRoot(self uintptr, value uintptr) uintptr
	//c0:slot 15
	WUCVisualPutClip(self uintptr, value uintptr) uintptr
	//c0:slot 23
	WUCVisualPutOpacity(self uintptr, value float32) uintptr
	//c0:slot 36
	WUCVisualPutSize(self uintptr, value Point2F) uintptr
	//c0:slot 6
	ContainerVisualGetChildren(self uintptr, value unsafe.Pointer) uintptr
	//c0:slot 9
	VisualCollectionInsertAtTop(self uintptr, newChild uintptr) uintptr
	//c0:slot 11
	VisualCollectionRemove(self uintptr, child uintptr) uintptr
	//c0:slot 7
	SpriteVisualPutBrush(self uintptr, value uintptr) uintptr
	//c0:slot 7
	RoundedRectangleGeometryPutCornerRadius(self uintptr, value Point2F) uintptr
	//c0:slot 9
	RoundedRectangleGeometryPutOffset(self uintptr, value Point2F) uintptr
	//c0:slot 11
	RoundedRectangleGeometryPutSize(self uintptr, value Point2F) uintptr
}
