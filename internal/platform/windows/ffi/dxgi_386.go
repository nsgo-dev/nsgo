//go:build windows

package ffi

import (
	"unsafe"
)

func CreateDXGIFactory1(riid unsafe.Pointer, ppFactory unsafe.Pointer) uintptr {
	r, _, _ := ProcCreateDXGIFactory1.Call(uintptr(riid), uintptr(ppFactory))
	return r
}
