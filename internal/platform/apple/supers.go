//go:build darwin

package apple

import (
	"unsafe"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

// Sends to a superclass: each function sends cmd to self as its NSGo
// class's superclass would receive it (ownClass), named as ffi names
// messages (ffi/messages.go).

var _ unsafe.Pointer

func Super(self objc.ID, cmd objc.SEL)              { ffi.Super(self, ownClass(self), cmd) }
func SuperBool(self objc.ID, cmd objc.SEL, a0 bool) { ffi.SuperBool(self, ownClass(self), cmd, a0) }
func SuperDoubles6(self objc.ID, cmd objc.SEL, a0 ffi.Doubles6) {
	ffi.SuperDoubles6(self, ownClass(self), cmd, a0)
}
func SuperGetBool(self objc.ID, cmd objc.SEL) bool {
	return ffi.SuperGetBool(self, ownClass(self), cmd)
}
func SuperGetBoolOfID(self objc.ID, cmd objc.SEL, a0 objc.ID) bool {
	return ffi.SuperGetBoolOfID(self, ownClass(self), cmd, a0)
}
func SuperGetBoolOfIDID(self objc.ID, cmd objc.SEL, a0 objc.ID, a1 objc.ID) bool {
	return ffi.SuperGetBoolOfIDID(self, ownClass(self), cmd, a0, a1)
}
func SuperGetBoolOfIDRangeID(self objc.ID, cmd objc.SEL, a0 objc.ID, a1 ffi.NSRange, a2 objc.ID) bool {
	return ffi.SuperGetBoolOfIDRangeID(self, ownClass(self), cmd, a0, a1, a2)
}
func SuperGetBoolOfSel(self objc.ID, cmd objc.SEL, a0 objc.SEL) bool {
	return ffi.SuperGetBoolOfSel(self, ownClass(self), cmd, a0)
}
func SuperGetBoolOfSelID(self objc.ID, cmd objc.SEL, a0 objc.SEL, a1 objc.ID) bool {
	return ffi.SuperGetBoolOfSelID(self, ownClass(self), cmd, a0, a1)
}
func SuperGetID(self objc.ID, cmd objc.SEL) objc.ID { return ffi.SuperGetID(self, ownClass(self), cmd) }
func SuperGetIDOfID(self objc.ID, cmd objc.SEL, a0 objc.ID) objc.ID {
	return ffi.SuperGetIDOfID(self, ownClass(self), cmd, a0)
}
func SuperGetIDOfIDID(self objc.ID, cmd objc.SEL, a0 objc.ID, a1 objc.ID) objc.ID {
	return ffi.SuperGetIDOfIDID(self, ownClass(self), cmd, a0, a1)
}
func SuperGetIDOfIDIDID(self objc.ID, cmd objc.SEL, a0 objc.ID, a1 objc.ID, a2 objc.ID) objc.ID {
	return ffi.SuperGetIDOfIDIDID(self, ownClass(self), cmd, a0, a1, a2)
}
func SuperGetIDOfPointID(self objc.ID, cmd objc.SEL, a0 ffi.CGPoint, a1 objc.ID) objc.ID {
	return ffi.SuperGetIDOfPointID(self, ownClass(self), cmd, a0, a1)
}
func SuperGetIDOfRect(self objc.ID, cmd objc.SEL, a0 ffi.CGRect) objc.ID {
	return ffi.SuperGetIDOfRect(self, ownClass(self), cmd, a0)
}
func SuperGetIDOfSel(self objc.ID, cmd objc.SEL, a0 objc.SEL) objc.ID {
	return ffi.SuperGetIDOfSel(self, ownClass(self), cmd, a0)
}
func SuperGetRange(self objc.ID, cmd objc.SEL) ffi.NSRange {
	return ffi.SuperGetRange(self, ownClass(self), cmd)
}
func SuperGetRect(self objc.ID, cmd objc.SEL) ffi.CGRect {
	return ffi.SuperGetRect(self, ownClass(self), cmd)
}
func SuperGetRectOfID(self objc.ID, cmd objc.SEL, a0 objc.ID) ffi.CGRect {
	return ffi.SuperGetRectOfID(self, ownClass(self), cmd, a0)
}
func SuperGetRectOfRangePtr(self objc.ID, cmd objc.SEL, a0 ffi.NSRange, a1 unsafe.Pointer) ffi.CGRect {
	return ffi.SuperGetRectOfRangePtr(self, ownClass(self), cmd, a0, a1)
}
func SuperGetUint(self objc.ID, cmd objc.SEL) uint {
	return ffi.SuperGetUint(self, ownClass(self), cmd)
}
func SuperID(self objc.ID, cmd objc.SEL, a0 objc.ID) { ffi.SuperID(self, ownClass(self), cmd, a0) }
func SuperIDID(self objc.ID, cmd objc.SEL, a0 objc.ID, a1 objc.ID) {
	ffi.SuperIDID(self, ownClass(self), cmd, a0, a1)
}
func SuperInt(self objc.ID, cmd objc.SEL, a0 int) { ffi.SuperInt(self, ownClass(self), cmd, a0) }
func SuperIntInt(self objc.ID, cmd objc.SEL, a0 int, a1 int) {
	ffi.SuperIntInt(self, ownClass(self), cmd, a0, a1)
}
func SuperPoint(self objc.ID, cmd objc.SEL, a0 ffi.CGPoint) {
	ffi.SuperPoint(self, ownClass(self), cmd, a0)
}
func SuperRectID(self objc.ID, cmd objc.SEL, a0 ffi.CGRect, a1 objc.ID) {
	ffi.SuperRectID(self, ownClass(self), cmd, a0, a1)
}
func SuperSize(self objc.ID, cmd objc.SEL, a0 ffi.CGSize) {
	ffi.SuperSize(self, ownClass(self), cmd, a0)
}
func SuperTransform3D(self objc.ID, cmd objc.SEL, a0 ffi.Transform3D) {
	ffi.SuperTransform3D(self, ownClass(self), cmd, a0)
}
