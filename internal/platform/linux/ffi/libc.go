//go:build linux && !android

package ffi

import "unsafe"

// libcSymbols holds the addresses of the C library's functions.
type libcSymbols struct {
	NlLanginfo uintptr // nl_langinfo
	Setlocale  uintptr // setlocale
	Statvfs    uintptr // statvfs
}

// libcLeaves are leaves: The C library calls no callback here.
//
//c0:c noreenter
type libcLeaves interface {
	//c0:fn Sym.NlLanginfo
	NlLanginfo(a0 int32) uintptr
	//c0:fn Sym.Setlocale
	Setlocale(a0 int32, a1 *byte) uintptr
	//c0:fn Sym.Statvfs
	Statvfs(a0 *byte, a1 unsafe.Pointer) int32
}
