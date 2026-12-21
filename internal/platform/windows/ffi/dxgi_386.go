//go:build windows

package ffi

import (
	"unsafe"
)

func CreateDXGIFactory1(iidIDXGIFactory1 unsafe.Pointer, factory unsafe.Pointer) uintptr {
	r, _, _ := ProcCreateDXGIFactory1.Call(uintptr(iidIDXGIFactory1), uintptr(factory))
	return r
}
