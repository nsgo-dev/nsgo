//go:build windows

package ffi

import (
	"unsafe"
)

func D3DCompile(code *byte, a1 uintptr, name *byte, a3 uintptr, a4 uintptr, e *byte, t *byte, flags uintptr, a8 uintptr, blob unsafe.Pointer, errs unsafe.Pointer) uintptr {
	r, _, _ := ProcD3DCompile.Call(uintptr(unsafe.Pointer(code)), a1, uintptr(unsafe.Pointer(name)), a3, a4, uintptr(unsafe.Pointer(e)), uintptr(unsafe.Pointer(t)), flags, a8, uintptr(blob), uintptr(errs))
	return r
}
