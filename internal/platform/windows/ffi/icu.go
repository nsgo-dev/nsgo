//go:build windows && (amd64 || arm64)

package ffi

// The functions of icu.dll reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:c
type icuCalls interface {
	//c0:fn ProcUcalGetTimeZoneIDForWindowsID.Addr()
	UcalGetTimeZoneIDForWindowsID(winid *uint16, lenArg uintptr, region uintptr, id *uint16, idCapacity uintptr, status *int32) uintptr
}

// icuLeaves are leaves: ICU's break iterators compute on the text they
// are given.
//
//c0:c noreenter
type icuLeaves interface {
	//c0:fn ProcUbrkOpen.Addr()
	UbrkOpen(typ int32, locale *byte, text *uint16, textLength int32, status *int32) uintptr
	//c0:fn ProcUbrkClose.Addr()
	UbrkClose(bi uintptr)
	//c0:fn ProcUbrkFirst.Addr()
	UbrkFirst(bi uintptr) int32
	//c0:fn ProcUbrkNext.Addr()
	UbrkNext(bi uintptr) int32
	//c0:fn ProcUbrkFollowing.Addr()
	UbrkFollowing(bi uintptr, offset int32) int32
	//c0:fn ProcUbrkPreceding.Addr()
	UbrkPreceding(bi uintptr, offset int32) int32
}
