//go:build linux && !android

package ffi

// icuSymbols holds the addresses of ICU's break iterator functions, whose
// names carry the library's major version.
type icuSymbols struct {
	UbrkOpen      uintptr // ubrk_open
	UbrkClose     uintptr // ubrk_close
	UbrkFirst     uintptr // ubrk_first
	UbrkNext      uintptr // ubrk_next
	UbrkFollowing uintptr // ubrk_following
	UbrkPreceding uintptr // ubrk_preceding
}

// icuLeaves are leaves: ICU's break iterators compute on the text they
// are given.
//
//c0:c noreenter
type icuLeaves interface {
	//c0:fn Sym.UbrkOpen
	UbrkOpen(kind int32, locale *byte, text *uint16, length int32, status *int32) uintptr
	//c0:fn Sym.UbrkClose
	UbrkClose(bi uintptr)
	//c0:fn Sym.UbrkFirst
	UbrkFirst(bi uintptr) int32
	//c0:fn Sym.UbrkNext
	UbrkNext(bi uintptr) int32
	//c0:fn Sym.UbrkFollowing
	UbrkFollowing(bi uintptr, offset int32) int32
	//c0:fn Sym.UbrkPreceding
	UbrkPreceding(bi uintptr, offset int32) int32
}
