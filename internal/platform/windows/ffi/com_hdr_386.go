//go:build windows

package ffi

import (
	"unsafe"
)

func DXGIAdapterEnumOutputs(self uintptr, oi uintptr, output unsafe.Pointer) uintptr {
	return comCall(self, 7, oi, uintptr(output))
}

func DXGIFactory1EnumAdapters1(self uintptr, ai uintptr, adapter unsafe.Pointer) uintptr {
	return comCall(self, 12, ai, uintptr(adapter))
}

func DXGIOutput6GetDesc1(self uintptr, desc unsafe.Pointer) uintptr {
	return comCall(self, 27, uintptr(desc))
}

func Swap3CheckColorSpaceSupport(self uintptr, dxgiCS uintptr, support *uint32) uintptr {
	return comCall(self, 37, dxgiCS, uintptr(unsafe.Pointer(support)))
}

func Swap3SetColorSpace1(self uintptr, dxgiCS uintptr) uintptr {
	return comCall(self, 38, dxgiCS)
}
