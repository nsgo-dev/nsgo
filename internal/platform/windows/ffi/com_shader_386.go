//go:build windows

package ffi

import (
	"unsafe"
)

func CtxClearRenderTargetView(self uintptr, pRenderTargetView uintptr, colorRGBA *float32) {
	comCall(self, 50, pRenderTargetView, uintptr(unsafe.Pointer(colorRGBA)))
}

func CtxDraw(self uintptr, vertexCount uintptr, startVertexLocation uintptr) {
	comCall(self, 13, vertexCount, startVertexLocation)
}

func CtxIASetInputLayout(self uintptr, pInputLayout uintptr) {
	comCall(self, 17, pInputLayout)
}

func CtxIASetPrimitiveTopology(self uintptr, topology uintptr) {
	comCall(self, 24, topology)
}

func CtxOMSetRenderTargets(self uintptr, numViews uintptr, ppRenderTargetViews *uintptr, pDepthStencilView uintptr) {
	comCall(self, 33, numViews, uintptr(unsafe.Pointer(ppRenderTargetViews)), pDepthStencilView)
}

func CtxPSSetConstantBuffers(self uintptr, startSlot uintptr, numBuffers uintptr, ppConstantBuffers *uintptr) {
	comCall(self, 16, startSlot, numBuffers, uintptr(unsafe.Pointer(ppConstantBuffers)))
}

func CtxPSSetShader(self uintptr, pPixelShader uintptr, ppClassInstances uintptr, numClassInstances uintptr) {
	comCall(self, 9, pPixelShader, ppClassInstances, numClassInstances)
}

func CtxPSSetShaderResources(self uintptr, startSlot uintptr, numViews uintptr, ppShaderResourceViews *uintptr) {
	comCall(self, 8, startSlot, numViews, uintptr(unsafe.Pointer(ppShaderResourceViews)))
}

func CtxRSSetViewports(self uintptr, numViewports uintptr, pViewports unsafe.Pointer) {
	comCall(self, 44, numViewports, uintptr(pViewports))
}

func CtxUpdateSubresource(self uintptr, pDstResource uintptr, dstSubresource uintptr, pDstBox unsafe.Pointer, pSrcData unsafe.Pointer, srcRowPitch uintptr, srcDepthPitch uintptr) {
	comCall(self, 48, pDstResource, dstSubresource, uintptr(pDstBox), uintptr(pSrcData), srcRowPitch, srcDepthPitch)
}

func CtxVSSetShader(self uintptr, pVertexShader uintptr, ppClassInstances uintptr, numClassInstances uintptr) {
	comCall(self, 11, pVertexShader, ppClassInstances, numClassInstances)
}

func D3DCreateBuffer(self uintptr, pDesc unsafe.Pointer, pInitialData unsafe.Pointer, ppBuffer unsafe.Pointer) uintptr {
	return comCall(self, 3, uintptr(pDesc), uintptr(pInitialData), uintptr(ppBuffer))
}

func D3DCreatePixelShader(self uintptr, pShaderBytecode *byte, bytecodeLength uintptr, pClassLinkage uintptr, ppPixelShader unsafe.Pointer) uintptr {
	return comCall(self, 15, uintptr(unsafe.Pointer(pShaderBytecode)), bytecodeLength, pClassLinkage, uintptr(ppPixelShader))
}

func D3DCreateRenderTargetView(self uintptr, pResource uintptr, pDesc unsafe.Pointer, ppRTView unsafe.Pointer) uintptr {
	return comCall(self, 9, pResource, uintptr(pDesc), uintptr(ppRTView))
}

func D3DCreateShaderResourceView(self uintptr, pResource uintptr, pDesc unsafe.Pointer, ppSRView unsafe.Pointer) uintptr {
	return comCall(self, 7, pResource, uintptr(pDesc), uintptr(ppSRView))
}

func D3DCreateVertexShader(self uintptr, pShaderBytecode *byte, bytecodeLength uintptr, pClassLinkage uintptr, ppVertexShader unsafe.Pointer) uintptr {
	return comCall(self, 12, uintptr(unsafe.Pointer(pShaderBytecode)), bytecodeLength, pClassLinkage, uintptr(ppVertexShader))
}

func D3DGetImmediateContext(self uintptr, ppImmediateContext unsafe.Pointer) {
	comCall(self, 40, uintptr(ppImmediateContext))
}

func BlobGetBufferPointer(self uintptr) uintptr {
	return comCall(self, 3)
}

func BlobGetBufferSize(self uintptr) uintptr {
	return comCall(self, 4)
}
