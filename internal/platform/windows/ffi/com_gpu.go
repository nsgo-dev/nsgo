//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// Leaves: Direct3D 11's device, immediate context and DXGI's adapters run no application code.
//
//c0:com noreenter
type gpuDirect3d interface {
	//c0:slot 27
	CtxBegin(self uintptr, q uintptr)
	//c0:slot 53
	CtxClearDepthStencilView(self uintptr, dsvPtr uintptr, clearFlags uintptr, clearDepth float32, clearStencil uintptr)
	//c0:slot 47
	CtxCopyResource(self uintptr, back uintptr, swapTex uintptr)
	//c0:slot 46
	CtxCopySubresourceRegion(self uintptr, stage uintptr, mipLevel uintptr, originX uintptr, originY uintptr, originZ uintptr, buf uintptr, srcSub uintptr, box unsafe.Pointer)
	//c0:slot 12
	CtxDrawIndexed(self uintptr, u0 uintptr, u1 uintptr, i0 uintptr)
	//c0:slot 20
	CtxDrawIndexedInstanced(self uintptr, u0 uintptr, u1 uintptr, u2 uintptr, i0 uintptr, u3 uintptr)
	//c0:slot 39
	CtxDrawIndexedInstancedIndirect(self uintptr, buf uintptr, offset uintptr)
	//c0:slot 21
	CtxDrawInstanced(self uintptr, u0 uintptr, u1 uintptr, u2 uintptr, u3 uintptr)
	//c0:slot 40
	CtxDrawInstancedIndirect(self uintptr, buf uintptr, offset uintptr)
	//c0:slot 28
	CtxEnd(self uintptr, q uintptr)
	//c0:slot 111
	CtxFlush(self uintptr)
	//c0:slot 29
	CtxGetData(self uintptr, q uintptr, dst uintptr, size uintptr, d3d11AsyncGetDataDoNotFlush uintptr) uintptr
	//c0:slot 19
	CtxIASetIndexBuffer(self uintptr, buf uintptr, dxgiFmtR16Uint uintptr, offset uintptr)
	//c0:slot 18
	CtxIASetVertexBuffers(self uintptr, slot uintptr, maxVB uintptr, ptr *uintptr, st *uint32, off *uint32)
	//c0:slot 14
	CtxMap(self uintptr, stage uintptr, a1 uintptr, d3d11MapRead uintptr, a3 uintptr, mapped unsafe.Pointer) uintptr
	//c0:slot 35
	CtxOMSetBlendState(self uintptr, bs uintptr, blendFactor *float32, a2 uintptr)
	//c0:slot 36
	CtxOMSetDepthStencilState(self uintptr, dss uintptr, stencilRef uintptr)
	//c0:slot 10
	CtxPSSetSamplers(self uintptr, register uintptr, a1 uintptr, ptr *uintptr)
	//c0:slot 45
	CtxRSSetScissorRects(self uintptr, a0 uintptr, r unsafe.Pointer)
	//c0:slot 43
	CtxRSSetState(self uintptr, rs uintptr)
	//c0:slot 57
	CtxResolveSubresource(self uintptr, dst uintptr, dstSub uintptr, msaaTex uintptr, srcSub uintptr, dxgiFmt uintptr)
	//c0:slot 15
	CtxUnmap(self uintptr, stage uintptr, a1 uintptr)
	//c0:slot 26
	CtxVSSetSamplers(self uintptr, register uintptr, a1 uintptr, ptr *uintptr)
	//c0:slot 25
	CtxVSSetShaderResources(self uintptr, register uintptr, maxVSSRV uintptr, ptr *uintptr)
	//c0:slot 20
	D3DCreateBlendState(self uintptr, bs unsafe.Pointer, bs2 unsafe.Pointer) uintptr
	//c0:slot 21
	D3DCreateDepthStencilState(self uintptr, dss unsafe.Pointer, dss2 unsafe.Pointer) uintptr
	//c0:slot 10
	D3DCreateDepthStencilView(self uintptr, depthTex uintptr, dsv unsafe.Pointer, depthDSV unsafe.Pointer) uintptr
	//c0:slot 11
	D3DCreateInputLayout(self uintptr, nativeElems unsafe.Pointer, a1 uintptr, vsBC *byte, a3 uintptr, inputLayout unsafe.Pointer) uintptr
	//c0:slot 24
	D3DCreateQuery(self uintptr, desc unsafe.Pointer, q unsafe.Pointer) uintptr
	//c0:slot 22
	D3DCreateRasterizerState(self uintptr, rs unsafe.Pointer, rs2 unsafe.Pointer) uintptr
	//c0:slot 23
	D3DCreateSamplerState(self uintptr, desc unsafe.Pointer, state unsafe.Pointer) uintptr
	//c0:slot 6
	D3DCreateTexture3D(self uintptr, stageDesc unsafe.Pointer, a1 uintptr, stage unsafe.Pointer) uintptr
	//c0:slot 39
	D3DGetDeviceRemovedReason(self uintptr) uintptr
	//c0:slot 8
	DXGIAdapterGetDesc(self uintptr, desc unsafe.Pointer) uintptr
}
