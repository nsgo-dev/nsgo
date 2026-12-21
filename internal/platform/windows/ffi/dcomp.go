//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// The functions of dcomp.dll reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:c
type dcompCalls interface {
	//c0:fn ProcDCompositionCreateDevice2.Addr()
	DCompositionCreateDevice2(renderingDevice uintptr, iid unsafe.Pointer, dcompositionDevice unsafe.Pointer) uintptr
}
