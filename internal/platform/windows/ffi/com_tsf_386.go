//go:build windows

package ffi

import (
	"unsafe"
)

func CategoryMgrGetGUID(self uintptr, guidatom uintptr, pguid unsafe.Pointer) uintptr {
	return comCall(self, 15, guidatom, uintptr(pguid))
}

func CompositionViewGetRange(self uintptr, ppRange unsafe.Pointer) uintptr {
	return comCall(self, 4, uintptr(ppRange))
}

func ContextEnumCompositions(self uintptr, ppEnum unsafe.Pointer) uintptr {
	return comCall(self, 4, uintptr(ppEnum))
}

func ContextGetProperty(self uintptr, guidProp unsafe.Pointer, ppProp unsafe.Pointer) uintptr {
	return comCall(self, 12, uintptr(guidProp), uintptr(ppProp))
}

func ContextGetSelection(self uintptr, ec uintptr, ulIndex uintptr, ulCount uintptr, pSelection unsafe.Pointer, pcFetched *uint32) uintptr {
	return comCall(self, 5, ec, ulIndex, ulCount, uintptr(pSelection), uintptr(unsafe.Pointer(pcFetched)))
}

func ContextTerminateComposition(self uintptr, pComposition uintptr) {
	comCall(self, 7, pComposition)
}

func DisplayAttributeInfoGetAttrInf(self uintptr, pda unsafe.Pointer) uintptr {
	return comCall(self, 5, uintptr(pda))
}

func DisplayAttributeMgrGetInfo(self uintptr, guid unsafe.Pointer, ppInfo unsafe.Pointer, pclsidOwner uintptr) uintptr {
	return comCall(self, 5, uintptr(guid), uintptr(ppInfo), pclsidOwner)
}

func DocumentMgrGetTop(self uintptr, ppic unsafe.Pointer) uintptr {
	return comCall(self, 6, uintptr(ppic))
}

func EnumNext(self uintptr, ulCount uintptr, ppRange unsafe.Pointer, pcFetched *uint32) uintptr {
	return comCall(self, 4, ulCount, uintptr(ppRange), uintptr(unsafe.Pointer(pcFetched)))
}

func PropertyEnumRanges(self uintptr, ec uintptr, ppEnum unsafe.Pointer, pTargetRange uintptr) uintptr {
	return comCall(self, 4, ec, uintptr(ppEnum), pTargetRange)
}

func PropertyGetValue(self uintptr, ec uintptr, pRange uintptr, pvarValue unsafe.Pointer) uintptr {
	return comCall(self, 5, ec, pRange, uintptr(pvarValue))
}

func RangeACPGetExtent(self uintptr, pacpAnchor *int32, pcch *int32) uintptr {
	return comCall(self, 25, uintptr(unsafe.Pointer(pacpAnchor)), uintptr(unsafe.Pointer(pcch)))
}

func RangeGetText(self uintptr, ec uintptr, dwFlags uintptr, pchText *uint16, cchMax uintptr, pcch *uint32) uintptr {
	return comCall(self, 3, ec, dwFlags, uintptr(unsafe.Pointer(pchText)), cchMax, uintptr(unsafe.Pointer(pcch)))
}

func SourceAdviseSink(self uintptr, riid unsafe.Pointer, punk unsafe.Pointer, pdwCookie *uint32) uintptr {
	return comCall(self, 3, uintptr(riid), uintptr(punk), uintptr(unsafe.Pointer(pdwCookie)))
}

func SourceUnadviseSink(self uintptr, dwCookie uintptr) {
	comCall(self, 4, dwCookie)
}

func ThreadMgrGetFocus(self uintptr, ppdimFocus unsafe.Pointer) uintptr {
	return comCall(self, 7, uintptr(ppdimFocus))
}
