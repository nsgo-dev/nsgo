//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// Leaves: Direct3D 11's device, immediate context and DXGI's adapters run no application code.
//
//c0:com noreenter
type canvasshadeDirect3d interface {
	//c0:slot 18
	CtxIASetVertexBuffersCanvas(self uintptr, a0 uintptr, a1 uintptr, nullBuffer *uintptr, stride *uint32, offset *uint32)
	//c0:slot 35
	CtxOMSetBlendStateCanvas(self uintptr, blend uintptr, blendFactor *float32, a2 uintptr)
	//c0:slot 43
	CtxRSSetStateCanvas(self uintptr, raster uintptr)
	//c0:slot 20
	D3DCreateBlendStateCanvas(self uintptr, bd unsafe.Pointer, blend unsafe.Pointer) uintptr
	//c0:slot 11
	D3DCreateInputLayoutCanvas(self uintptr, elems unsafe.Pointer, a1 uintptr, vs *byte, a3 uintptr, layout unsafe.Pointer) uintptr
	//c0:slot 22
	D3DCreateRasterizerCanvas(self uintptr, rd unsafe.Pointer, raster unsafe.Pointer) uintptr
}
