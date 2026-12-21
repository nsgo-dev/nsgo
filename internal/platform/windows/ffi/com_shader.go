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
	CtxClearRenderTargetView(self uintptr, pRenderTargetView uintptr, colorRGBA *float32)
	//c0:slot 13
	CtxDraw(self uintptr, vertexCount uintptr, startVertexLocation uintptr)
	//c0:slot 17
	CtxIASetInputLayout(self uintptr, pInputLayout uintptr)
	//c0:slot 24
	CtxIASetPrimitiveTopology(self uintptr, topology uintptr)
	//c0:slot 33
	CtxOMSetRenderTargets(self uintptr, numViews uintptr, ppRenderTargetViews *uintptr, pDepthStencilView uintptr)
	//c0:slot 16
	CtxPSSetConstantBuffers(self uintptr, startSlot uintptr, numBuffers uintptr, ppConstantBuffers *uintptr)
	//c0:slot 9
	CtxPSSetShader(self uintptr, pPixelShader uintptr, ppClassInstances uintptr, numClassInstances uintptr)
	//c0:slot 8
	CtxPSSetShaderResources(self uintptr, startSlot uintptr, numViews uintptr, ppShaderResourceViews *uintptr)
	//c0:slot 44
	CtxRSSetViewports(self uintptr, numViewports uintptr, pViewports unsafe.Pointer)
	//c0:slot 48
	CtxUpdateSubresource(self uintptr, pDstResource uintptr, dstSubresource uintptr, pDstBox unsafe.Pointer, pSrcData unsafe.Pointer, srcRowPitch uintptr, srcDepthPitch uintptr)
	//c0:slot 11
	CtxVSSetShader(self uintptr, pVertexShader uintptr, ppClassInstances uintptr, numClassInstances uintptr)
	//c0:slot 3
	D3DCreateBuffer(self uintptr, pDesc unsafe.Pointer, pInitialData unsafe.Pointer, ppBuffer unsafe.Pointer) uintptr
	//c0:slot 15
	D3DCreatePixelShader(self uintptr, pShaderBytecode *byte, bytecodeLength uintptr, pClassLinkage uintptr, ppPixelShader unsafe.Pointer) uintptr
	//c0:slot 9
	D3DCreateRenderTargetView(self uintptr, pResource uintptr, pDesc unsafe.Pointer, ppRTView unsafe.Pointer) uintptr
	//c0:slot 7
	D3DCreateShaderResourceView(self uintptr, pResource uintptr, pDesc unsafe.Pointer, ppSRView unsafe.Pointer) uintptr
	//c0:slot 12
	D3DCreateVertexShader(self uintptr, pShaderBytecode *byte, bytecodeLength uintptr, pClassLinkage uintptr, ppVertexShader unsafe.Pointer) uintptr
	//c0:slot 40
	D3DGetImmediateContext(self uintptr, ppImmediateContext unsafe.Pointer)
}
