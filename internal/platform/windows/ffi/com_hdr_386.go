//go:build windows

package ffi

import (
	"unsafe"
)

func DXGIAdapterEnumOutputs(self uintptr, output uintptr, ppOutput unsafe.Pointer) uintptr {
	return comCall(self, 7, output, uintptr(ppOutput))
}

func DXGIFactory1EnumAdapters1(self uintptr, adapter uintptr, ppAdapter unsafe.Pointer) uintptr {
	return comCall(self, 12, adapter, uintptr(ppAdapter))
}

func DXGIOutput6GetDesc1(self uintptr, pDesc unsafe.Pointer) uintptr {
	return comCall(self, 27, uintptr(pDesc))
}

func Swap3CheckColorSpaceSupport(self uintptr, colorSpace uintptr, pColorSpaceSupport *uint32) uintptr {
	return comCall(self, 37, colorSpace, uintptr(unsafe.Pointer(pColorSpaceSupport)))
}

func Swap3SetColorSpace1(self uintptr, colorSpace uintptr) uintptr {
	return comCall(self, 38, colorSpace)
}
