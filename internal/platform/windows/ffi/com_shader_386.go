//go:build windows

package ffi

import (
	"unsafe"
)

func CtxClearRenderTargetView(self uintptr, r uintptr, clear *float32) {
	comCall(self, 50, r, uintptr(unsafe.Pointer(clear)))
}

func CtxDraw(self uintptr, u0 uintptr, u1 uintptr) {
	comCall(self, 13, u0, u1)
}

func CtxIASetInputLayout(self uintptr, ilPtr uintptr) {
	comCall(self, 17, ilPtr)
}

func CtxIASetPrimitiveTopology(self uintptr, d3dTriangleList uintptr) {
	comCall(self, 24, d3dTriangleList)
}

func CtxOMSetRenderTargets(self uintptr, numRTVs uintptr, rtv *uintptr, dsvPtr uintptr) {
	comCall(self, 33, numRTVs, uintptr(unsafe.Pointer(rtv)), dsvPtr)
}

func CtxPSSetConstantBuffers(self uintptr, a0 uintptr, a1 uintptr, cb *uintptr) {
	comCall(self, 16, a0, a1, uintptr(unsafe.Pointer(cb)))
}

func CtxPSSetShader(self uintptr, ps uintptr, a1 uintptr, a2 uintptr) {
	comCall(self, 9, ps, a1, a2)
}

func CtxPSSetShaderResources(self uintptr, register uintptr, maxPSSRV uintptr, none *uintptr) {
	comCall(self, 8, register, maxPSSRV, uintptr(unsafe.Pointer(none)))
}

func CtxRSSetViewports(self uintptr, a0 uintptr, vp unsafe.Pointer) {
	comCall(self, 44, a0, uintptr(vp))
}

func CtxUpdateSubresource(self uintptr, tex uintptr, mipLevel uintptr, dboxPtr unsafe.Pointer, cbShadow unsafe.Pointer, rowPitch uintptr, sliceBytes uintptr) {
	comCall(self, 48, tex, mipLevel, uintptr(dboxPtr), uintptr(cbShadow), rowPitch, sliceBytes)
}

func CtxVSSetShader(self uintptr, vs uintptr, a1 uintptr, a2 uintptr) {
	comCall(self, 11, vs, a1, a2)
}

func D3DCreateBuffer(self uintptr, desc unsafe.Pointer, subPtr unsafe.Pointer, cb unsafe.Pointer) uintptr {
	return comCall(self, 3, uintptr(desc), uintptr(subPtr), uintptr(cb))
}

func D3DCreatePixelShader(self uintptr, ps *byte, a1 uintptr, a2 uintptr, ps2 unsafe.Pointer) uintptr {
	return comCall(self, 15, uintptr(unsafe.Pointer(ps)), a1, a2, uintptr(ps2))
}

func D3DCreateRenderTargetView(self uintptr, tex uintptr, rd unsafe.Pointer, rtv unsafe.Pointer) uintptr {
	return comCall(self, 9, tex, uintptr(rd), uintptr(rtv))
}

func D3DCreateShaderResourceView(self uintptr, tex uintptr, srv unsafe.Pointer, srv2 unsafe.Pointer) uintptr {
	return comCall(self, 7, tex, uintptr(srv), uintptr(srv2))
}

func D3DCreateVertexShader(self uintptr, vs *byte, a1 uintptr, a2 uintptr, vs2 unsafe.Pointer) uintptr {
	return comCall(self, 12, uintptr(unsafe.Pointer(vs)), a1, a2, uintptr(vs2))
}

func D3DGetImmediateContext(self uintptr, ctx unsafe.Pointer) {
	comCall(self, 40, uintptr(ctx))
}

func BlobGetBufferPointer(self uintptr) uintptr {
	return comCall(self, 3)
}

func BlobGetBufferSize(self uintptr) uintptr {
	return comCall(self, 4)
}
