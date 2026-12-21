//go:build windows && (amd64 || arm64)

package ffi

import "unsafe"

// foundCalls are functions the backend finds itself, by ordinal or as a
// filter it replaces, and passes the address of. They reenter: what they
// run is not known.
//
//c0:c
type foundCalls interface {
	// CallExceptionFilter calls an unhandled exception filter.
	CallExceptionFilter(fn uintptr, pointers unsafe.Pointer) uintptr
	// SetPreferredAppMode is uxtheme's ordinal 135.
	SetPreferredAppMode(fn uintptr, mode uintptr) uintptr
	// FlushMenuThemes is uxtheme's ordinal 136.
	FlushMenuThemes(fn uintptr)
}
