//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// The functions of dxgi.dll reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:c
type dxgiCalls interface {
	//c0:fn ProcCreateDXGIFactory1.Addr()
	CreateDXGIFactory1(iidIDXGIFactory1 unsafe.Pointer, factory unsafe.Pointer) uintptr
}
