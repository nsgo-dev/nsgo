//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// The COM methods of tsf.go reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:com
type tsfMethods interface {
	//c0:slot 15
	CategoryMgrGetGUID(self uintptr, atom uintptr, g unsafe.Pointer) uintptr
	//c0:slot 4
	CompositionViewGetRange(self uintptr, rng unsafe.Pointer) uintptr
	//c0:slot 4
	ContextEnumCompositions(self uintptr, enum unsafe.Pointer) uintptr
	//c0:slot 12
	ContextGetProperty(self uintptr, guidPropAttribute unsafe.Pointer, prop unsafe.Pointer) uintptr
	//c0:slot 5
	ContextGetSelection(self uintptr, ec uintptr, tfDefaultSelection uintptr, a2 uintptr, sel unsafe.Pointer, fetched *uint32) uintptr
	//c0:slot 7
	ContextTerminateComposition(self uintptr, a0 uintptr)
	//c0:slot 5
	DisplayAttributeInfoGetAttrInf(self uintptr, da unsafe.Pointer) uintptr
	//c0:slot 5
	DisplayAttributeMgrGetInfo(self uintptr, g unsafe.Pointer, info unsafe.Pointer, a2 uintptr) uintptr
	//c0:slot 6
	DocumentMgrGetTop(self uintptr, context unsafe.Pointer) uintptr
	//c0:slot 4
	EnumNext(self uintptr, a0 uintptr, rng unsafe.Pointer, fetched *uint32) uintptr
	//c0:slot 4
	PropertyEnumRanges(self uintptr, ec uintptr, ranges unsafe.Pointer, composition uintptr) uintptr
	//c0:slot 5
	PropertyGetValue(self uintptr, ec uintptr, rng uintptr, v unsafe.Pointer) uintptr
	//c0:slot 25
	RangeACPGetExtent(self uintptr, s *int32, n *int32) uintptr
	//c0:slot 3
	RangeGetText(self uintptr, ec uintptr, a1 uintptr, buf *uint16, a3 uintptr, got *uint32) uintptr
	//c0:slot 3
	SourceAdviseSink(self uintptr, iidTfTextEditSink unsafe.Pointer, s unsafe.Pointer, cookie *uint32) uintptr
	//c0:slot 4
	SourceUnadviseSink(self uintptr, cookie uintptr)
	//c0:slot 7
	ThreadMgrGetFocus(self uintptr, docMgr unsafe.Pointer) uintptr
}
