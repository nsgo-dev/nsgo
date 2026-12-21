//go:build windows

package ffi

import (
	"unsafe"
)

func CategoryMgrGetGUID(self uintptr, atom uintptr, g unsafe.Pointer) uintptr {
	return comCall(self, 15, atom, uintptr(g))
}

func CompositionViewGetRange(self uintptr, rng unsafe.Pointer) uintptr {
	return comCall(self, 4, uintptr(rng))
}

func ContextEnumCompositions(self uintptr, enum unsafe.Pointer) uintptr {
	return comCall(self, 4, uintptr(enum))
}

func ContextGetProperty(self uintptr, guidPropAttribute unsafe.Pointer, prop unsafe.Pointer) uintptr {
	return comCall(self, 12, uintptr(guidPropAttribute), uintptr(prop))
}

func ContextGetSelection(self uintptr, ec uintptr, tfDefaultSelection uintptr, a2 uintptr, sel unsafe.Pointer, fetched *uint32) uintptr {
	return comCall(self, 5, ec, tfDefaultSelection, a2, uintptr(sel), uintptr(unsafe.Pointer(fetched)))
}

func ContextTerminateComposition(self uintptr, a0 uintptr) {
	comCall(self, 7, a0)
}

func DisplayAttributeInfoGetAttrInf(self uintptr, da unsafe.Pointer) uintptr {
	return comCall(self, 5, uintptr(da))
}

func DisplayAttributeMgrGetInfo(self uintptr, g unsafe.Pointer, info unsafe.Pointer, a2 uintptr) uintptr {
	return comCall(self, 5, uintptr(g), uintptr(info), a2)
}

func DocumentMgrGetTop(self uintptr, context unsafe.Pointer) uintptr {
	return comCall(self, 6, uintptr(context))
}

func EnumNext(self uintptr, a0 uintptr, rng unsafe.Pointer, fetched *uint32) uintptr {
	return comCall(self, 4, a0, uintptr(rng), uintptr(unsafe.Pointer(fetched)))
}

func PropertyEnumRanges(self uintptr, ec uintptr, ranges unsafe.Pointer, composition uintptr) uintptr {
	return comCall(self, 4, ec, uintptr(ranges), composition)
}

func PropertyGetValue(self uintptr, ec uintptr, rng uintptr, v unsafe.Pointer) uintptr {
	return comCall(self, 5, ec, rng, uintptr(v))
}

func RangeACPGetExtent(self uintptr, s *int32, n *int32) uintptr {
	return comCall(self, 25, uintptr(unsafe.Pointer(s)), uintptr(unsafe.Pointer(n)))
}

func RangeGetText(self uintptr, ec uintptr, a1 uintptr, buf *uint16, a3 uintptr, got *uint32) uintptr {
	return comCall(self, 3, ec, a1, uintptr(unsafe.Pointer(buf)), a3, uintptr(unsafe.Pointer(got)))
}

func SourceAdviseSink(self uintptr, iidTfTextEditSink unsafe.Pointer, s unsafe.Pointer, cookie *uint32) uintptr {
	return comCall(self, 3, uintptr(iidTfTextEditSink), uintptr(s), uintptr(unsafe.Pointer(cookie)))
}

func SourceUnadviseSink(self uintptr, cookie uintptr) {
	comCall(self, 4, cookie)
}

func ThreadMgrGetFocus(self uintptr, docMgr unsafe.Pointer) uintptr {
	return comCall(self, 7, uintptr(docMgr))
}
