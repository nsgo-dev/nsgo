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
	CategoryMgrGetGUID(self uintptr, guidatom uintptr, pguid unsafe.Pointer) uintptr
	//c0:slot 4
	CompositionViewGetRange(self uintptr, ppRange unsafe.Pointer) uintptr
	//c0:slot 4
	ContextEnumCompositions(self uintptr, ppEnum unsafe.Pointer) uintptr
	//c0:slot 12
	ContextGetProperty(self uintptr, guidProp unsafe.Pointer, ppProp unsafe.Pointer) uintptr
	//c0:slot 5
	ContextGetSelection(self uintptr, ec uintptr, ulIndex uintptr, ulCount uintptr, pSelection unsafe.Pointer, pcFetched *uint32) uintptr
	//c0:slot 7
	ContextTerminateComposition(self uintptr, pComposition uintptr)
	//c0:slot 5
	DisplayAttributeInfoGetAttrInf(self uintptr, pda unsafe.Pointer) uintptr
	//c0:slot 5
	DisplayAttributeMgrGetInfo(self uintptr, guid unsafe.Pointer, ppInfo unsafe.Pointer, pclsidOwner uintptr) uintptr
	//c0:slot 6
	DocumentMgrGetTop(self uintptr, ppic unsafe.Pointer) uintptr
	//c0:slot 4
	EnumNext(self uintptr, ulCount uintptr, ppRange unsafe.Pointer, pcFetched *uint32) uintptr
	//c0:slot 4
	PropertyEnumRanges(self uintptr, ec uintptr, ppEnum unsafe.Pointer, pTargetRange uintptr) uintptr
	//c0:slot 5
	PropertyGetValue(self uintptr, ec uintptr, pRange uintptr, pvarValue unsafe.Pointer) uintptr
	//c0:slot 25
	RangeACPGetExtent(self uintptr, pacpAnchor *int32, pcch *int32) uintptr
	//c0:slot 3
	RangeGetText(self uintptr, ec uintptr, dwFlags uintptr, pchText *uint16, cchMax uintptr, pcch *uint32) uintptr
	//c0:slot 3
	SourceAdviseSink(self uintptr, riid unsafe.Pointer, punk unsafe.Pointer, pdwCookie *uint32) uintptr
	//c0:slot 4
	SourceUnadviseSink(self uintptr, dwCookie uintptr)
	//c0:slot 7
	ThreadMgrGetFocus(self uintptr, ppdimFocus unsafe.Pointer) uintptr
}
