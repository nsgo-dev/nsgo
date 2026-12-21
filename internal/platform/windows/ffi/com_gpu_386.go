//go:build windows

package ffi

import (
	"math"
	"unsafe"
)

func CtxBegin(self uintptr, q uintptr) {
	comCall(self, 27, q)
}

func CtxClearDepthStencilView(self uintptr, dsvPtr uintptr, clearFlags uintptr, clearDepth float32, clearStencil uintptr) {
	comCall(self, 53, dsvPtr, clearFlags, uintptr(math.Float32bits(clearDepth)), clearStencil)
}

func CtxCopyResource(self uintptr, back uintptr, swapTex uintptr) {
	comCall(self, 47, back, swapTex)
}

func CtxCopySubresourceRegion(self uintptr, stage uintptr, mipLevel uintptr, originX uintptr, originY uintptr, originZ uintptr, buf uintptr, srcSub uintptr, box unsafe.Pointer) {
	comCall(self, 46, stage, mipLevel, originX, originY, originZ, buf, srcSub, uintptr(box))
}

func CtxDrawIndexed(self uintptr, u0 uintptr, u1 uintptr, i0 uintptr) {
	comCall(self, 12, u0, u1, i0)
}

func CtxDrawIndexedInstanced(self uintptr, u0 uintptr, u1 uintptr, u2 uintptr, i0 uintptr, u3 uintptr) {
	comCall(self, 20, u0, u1, u2, i0, u3)
}

func CtxDrawIndexedInstancedIndirect(self uintptr, buf uintptr, offset uintptr) {
	comCall(self, 39, buf, offset)
}

func CtxDrawInstanced(self uintptr, u0 uintptr, u1 uintptr, u2 uintptr, u3 uintptr) {
	comCall(self, 21, u0, u1, u2, u3)
}

func CtxDrawInstancedIndirect(self uintptr, buf uintptr, offset uintptr) {
	comCall(self, 40, buf, offset)
}

func CtxEnd(self uintptr, q uintptr) {
	comCall(self, 28, q)
}

func CtxFlush(self uintptr) {
	comCall(self, 111)
}

func CtxGetData(self uintptr, q uintptr, dst uintptr, size uintptr, d3d11AsyncGetDataDoNotFlush uintptr) uintptr {
	return comCall(self, 29, q, dst, size, d3d11AsyncGetDataDoNotFlush)
}

func CtxIASetIndexBuffer(self uintptr, buf uintptr, dxgiFmtR16Uint uintptr, offset uintptr) {
	comCall(self, 19, buf, dxgiFmtR16Uint, offset)
}

func CtxIASetVertexBuffers(self uintptr, slot uintptr, maxVB uintptr, ptr *uintptr, st *uint32, off *uint32) {
	comCall(self, 18, slot, maxVB, uintptr(unsafe.Pointer(ptr)), uintptr(unsafe.Pointer(st)), uintptr(unsafe.Pointer(off)))
}

func CtxMap(self uintptr, stage uintptr, a1 uintptr, d3d11MapRead uintptr, a3 uintptr, mapped unsafe.Pointer) uintptr {
	return comCall(self, 14, stage, a1, d3d11MapRead, a3, uintptr(mapped))
}

func CtxOMSetBlendState(self uintptr, bs uintptr, blendFactor *float32, a2 uintptr) {
	comCall(self, 35, bs, uintptr(unsafe.Pointer(blendFactor)), a2)
}

func CtxOMSetDepthStencilState(self uintptr, dss uintptr, stencilRef uintptr) {
	comCall(self, 36, dss, stencilRef)
}

func CtxPSSetSamplers(self uintptr, register uintptr, a1 uintptr, ptr *uintptr) {
	comCall(self, 10, register, a1, uintptr(unsafe.Pointer(ptr)))
}

func CtxRSSetScissorRects(self uintptr, a0 uintptr, r unsafe.Pointer) {
	comCall(self, 45, a0, uintptr(r))
}

func CtxRSSetState(self uintptr, rs uintptr) {
	comCall(self, 43, rs)
}

func CtxResolveSubresource(self uintptr, dst uintptr, dstSub uintptr, msaaTex uintptr, srcSub uintptr, dxgiFmt uintptr) {
	comCall(self, 57, dst, dstSub, msaaTex, srcSub, dxgiFmt)
}

func CtxUnmap(self uintptr, stage uintptr, a1 uintptr) {
	comCall(self, 15, stage, a1)
}

func CtxVSSetSamplers(self uintptr, register uintptr, a1 uintptr, ptr *uintptr) {
	comCall(self, 26, register, a1, uintptr(unsafe.Pointer(ptr)))
}

func CtxVSSetShaderResources(self uintptr, register uintptr, maxVSSRV uintptr, ptr *uintptr) {
	comCall(self, 25, register, maxVSSRV, uintptr(unsafe.Pointer(ptr)))
}

func D3DCreateBlendState(self uintptr, bs unsafe.Pointer, bs2 unsafe.Pointer) uintptr {
	return comCall(self, 20, uintptr(bs), uintptr(bs2))
}

func D3DCreateDepthStencilState(self uintptr, dss unsafe.Pointer, dss2 unsafe.Pointer) uintptr {
	return comCall(self, 21, uintptr(dss), uintptr(dss2))
}

func D3DCreateDepthStencilView(self uintptr, depthTex uintptr, dsv unsafe.Pointer, depthDSV unsafe.Pointer) uintptr {
	return comCall(self, 10, depthTex, uintptr(dsv), uintptr(depthDSV))
}

func D3DCreateInputLayout(self uintptr, nativeElems unsafe.Pointer, a1 uintptr, vsBC *byte, a3 uintptr, inputLayout unsafe.Pointer) uintptr {
	return comCall(self, 11, uintptr(nativeElems), a1, uintptr(unsafe.Pointer(vsBC)), a3, uintptr(inputLayout))
}

func D3DCreateQuery(self uintptr, desc unsafe.Pointer, q unsafe.Pointer) uintptr {
	return comCall(self, 24, uintptr(desc), uintptr(q))
}

func D3DCreateRasterizerState(self uintptr, rs unsafe.Pointer, rs2 unsafe.Pointer) uintptr {
	return comCall(self, 22, uintptr(rs), uintptr(rs2))
}

func D3DCreateSamplerState(self uintptr, desc unsafe.Pointer, state unsafe.Pointer) uintptr {
	return comCall(self, 23, uintptr(desc), uintptr(state))
}

func D3DCreateTexture3D(self uintptr, stageDesc unsafe.Pointer, a1 uintptr, stage unsafe.Pointer) uintptr {
	return comCall(self, 6, uintptr(stageDesc), a1, uintptr(stage))
}

func D3DGetDeviceRemovedReason(self uintptr) uintptr {
	return comCall(self, 39)
}

func DXGIAdapterGetDesc(self uintptr, desc unsafe.Pointer) uintptr {
	return comCall(self, 8, uintptr(desc))
}
