//go:build windows

package ffi

import (
	"unsafe"
)

func UcalGetTimeZoneIDForWindowsID(winid *uint16, lenArg uintptr, region uintptr, id *uint16, idCapacity uintptr, status *int32) uintptr {
	r, _, _ := ProcUcalGetTimeZoneIDForWindowsID.Call(uintptr(unsafe.Pointer(winid)), lenArg, region, uintptr(unsafe.Pointer(id)), idCapacity, uintptr(unsafe.Pointer(status)))
	return r
}

// ICU's functions are cdecl, which LazyProc.Call makes only off 386; the
// icu package does not load ICU there, so these are never called.

func UbrkOpen(typ int32, locale *byte, text *uint16, textLength int32, status *int32) uintptr {
	r, _, _ := ProcUbrkOpen.Call(uintptr(typ), uintptr(unsafe.Pointer(locale)), uintptr(unsafe.Pointer(text)), uintptr(textLength), uintptr(unsafe.Pointer(status)))
	return r
}

func UbrkClose(bi uintptr) { ProcUbrkClose.Call(bi) }

func UbrkFirst(bi uintptr) int32 {
	r, _, _ := ProcUbrkFirst.Call(bi)
	return int32(r)
}

func UbrkNext(bi uintptr) int32 {
	r, _, _ := ProcUbrkNext.Call(bi)
	return int32(r)
}

func UbrkFollowing(bi uintptr, offset int32) int32 {
	r, _, _ := ProcUbrkFollowing.Call(bi, uintptr(offset))
	return int32(r)
}

func UbrkPreceding(bi uintptr, offset int32) int32 {
	r, _, _ := ProcUbrkPreceding.Call(bi, uintptr(offset))
	return int32(r)
}
