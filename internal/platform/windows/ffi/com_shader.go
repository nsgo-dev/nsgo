//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// Leaves: Direct3D 11's device, immediate context and DXGI's adapters run no application code.
//
//c0:com noreenter
type shaderDirect3d interface {
	//c0:slot 3
	BlobGetBufferPointer(self uintptr) uintptr
	//c0:slot 4
	BlobGetBufferSize(self uintptr) uintptr
	//c0:slot 50
	CtxClearRenderTargetView(self uintptr, r uintptr, clear *float32)
	//c0:slot 13
	CtxDraw(self uintptr, u0 uintptr, u1 uintptr)
	//c0:slot 17
	CtxIASetInputLayout(self uintptr, ilPtr uintptr)
	//c0:slot 24
	CtxIASetPrimitiveTopology(self uintptr, d3dTriangleList uintptr)
	//c0:slot 33
	CtxOMSetRenderTargets(self uintptr, numRTVs uintptr, rtv *uintptr, dsvPtr uintptr)
	//c0:slot 16
	CtxPSSetConstantBuffers(self uintptr, a0 uintptr, a1 uintptr, cb *uintptr)
	//c0:slot 9
	CtxPSSetShader(self uintptr, ps uintptr, a1 uintptr, a2 uintptr)
	//c0:slot 8
	CtxPSSetShaderResources(self uintptr, register uintptr, maxPSSRV uintptr, none *uintptr)
	//c0:slot 44
	CtxRSSetViewports(self uintptr, a0 uintptr, vp unsafe.Pointer)
	//c0:slot 48
	CtxUpdateSubresource(self uintptr, tex uintptr, mipLevel uintptr, dboxPtr unsafe.Pointer, cbShadow unsafe.Pointer, rowPitch uintptr, sliceBytes uintptr)
	//c0:slot 11
	CtxVSSetShader(self uintptr, vs uintptr, a1 uintptr, a2 uintptr)
	//c0:slot 3
	D3DCreateBuffer(self uintptr, desc unsafe.Pointer, subPtr unsafe.Pointer, cb unsafe.Pointer) uintptr
	//c0:slot 15
	D3DCreatePixelShader(self uintptr, ps *byte, a1 uintptr, a2 uintptr, ps2 unsafe.Pointer) uintptr
	//c0:slot 9
	D3DCreateRenderTargetView(self uintptr, tex uintptr, rd unsafe.Pointer, rtv unsafe.Pointer) uintptr
	//c0:slot 7
	D3DCreateShaderResourceView(self uintptr, tex uintptr, srv unsafe.Pointer, srv2 unsafe.Pointer) uintptr
	//c0:slot 12
	D3DCreateVertexShader(self uintptr, vs *byte, a1 uintptr, a2 uintptr, vs2 unsafe.Pointer) uintptr
	//c0:slot 40
	D3DGetImmediateContext(self uintptr, ctx unsafe.Pointer)
}
