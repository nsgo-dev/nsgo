//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// The functions of d3dcompiler_47.dll reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:c
type d3dcompiler47Calls interface {
	//c0:fn ProcD3DCompile.Addr()
	D3DCompile(code *byte, a1 uintptr, name *byte, a3 uintptr, a4 uintptr, e *byte, t *byte, flags uintptr, a8 uintptr, blob unsafe.Pointer, errs unsafe.Pointer) uintptr
}
