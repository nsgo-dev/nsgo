//go:build windows

package ffi

import (
	"unsafe"
)

func CtxIASetVertexBuffersCanvas(self uintptr, a0 uintptr, a1 uintptr, nullBuffer *uintptr, stride *uint32, offset *uint32) {
	comCall(self, 18, a0, a1, uintptr(unsafe.Pointer(nullBuffer)), uintptr(unsafe.Pointer(stride)), uintptr(unsafe.Pointer(offset)))
}

func CtxOMSetBlendStateCanvas(self uintptr, blend uintptr, blendFactor *float32, a2 uintptr) {
	comCall(self, 35, blend, uintptr(unsafe.Pointer(blendFactor)), a2)
}

func CtxRSSetStateCanvas(self uintptr, raster uintptr) {
	comCall(self, 43, raster)
}

func D3DCreateBlendStateCanvas(self uintptr, bd unsafe.Pointer, blend unsafe.Pointer) uintptr {
	return comCall(self, 20, uintptr(bd), uintptr(blend))
}

func D3DCreateInputLayoutCanvas(self uintptr, elems unsafe.Pointer, a1 uintptr, vs *byte, a3 uintptr, layout unsafe.Pointer) uintptr {
	return comCall(self, 11, uintptr(elems), a1, uintptr(unsafe.Pointer(vs)), a3, uintptr(layout))
}

func D3DCreateRasterizerCanvas(self uintptr, rd unsafe.Pointer, raster unsafe.Pointer) uintptr {
	return comCall(self, 22, uintptr(rd), uintptr(raster))
}
