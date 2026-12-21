//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// The COM methods of hdr.go reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:com
type hdrMethods interface {
	//c0:slot 7
	DXGIAdapterEnumOutputs(self uintptr, oi uintptr, output unsafe.Pointer) uintptr
	//c0:slot 12
	DXGIFactory1EnumAdapters1(self uintptr, ai uintptr, adapter unsafe.Pointer) uintptr
	//c0:slot 27
	DXGIOutput6GetDesc1(self uintptr, desc unsafe.Pointer) uintptr
	//c0:slot 37
	Swap3CheckColorSpaceSupport(self uintptr, dxgiCS uintptr, support *uint32) uintptr
	//c0:slot 38
	Swap3SetColorSpace1(self uintptr, dxgiCS uintptr) uintptr
}
