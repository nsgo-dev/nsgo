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
	CtxBegin(self uintptr, pAsync uintptr)
	//c0:slot 53
	CtxClearDepthStencilView(self uintptr, pDepthStencilView uintptr, clearFlags uintptr, depth float32, stencil uintptr)
	//c0:slot 47
	CtxCopyResource(self uintptr, pDstResource uintptr, pSrcResource uintptr)
	//c0:slot 46
	CtxCopySubresourceRegion(self uintptr, pDstResource uintptr, dstSubresource uintptr, dstX uintptr, dstY uintptr, dstZ uintptr, pSrcResource uintptr, srcSubresource uintptr, pSrcBox unsafe.Pointer)
	//c0:slot 12
	CtxDrawIndexed(self uintptr, indexCount uintptr, startIndexLocation uintptr, baseVertexLocation uintptr)
	//c0:slot 20
	CtxDrawIndexedInstanced(self uintptr, indexCountPerInstance uintptr, instanceCount uintptr, startIndexLocation uintptr, baseVertexLocation uintptr, startInstanceLocation uintptr)
	//c0:slot 39
	CtxDrawIndexedInstancedIndirect(self uintptr, pBufferForArgs uintptr, alignedByteOffsetForArgs uintptr)
	//c0:slot 21
	CtxDrawInstanced(self uintptr, vertexCountPerInstance uintptr, instanceCount uintptr, startVertexLocation uintptr, startInstanceLocation uintptr)
	//c0:slot 40
	CtxDrawInstancedIndirect(self uintptr, pBufferForArgs uintptr, alignedByteOffsetForArgs uintptr)
	//c0:slot 28
	CtxEnd(self uintptr, pAsync uintptr)
	//c0:slot 111
	CtxFlush(self uintptr)
	//c0:slot 29
	CtxGetData(self uintptr, pAsync uintptr, pData uintptr, dataSize uintptr, getDataFlags uintptr) uintptr
	//c0:slot 19
	CtxIASetIndexBuffer(self uintptr, pIndexBuffer uintptr, format uintptr, offset uintptr)
	//c0:slot 18
	CtxIASetVertexBuffers(self uintptr, startSlot uintptr, numBuffers uintptr, ppVertexBuffers *uintptr, pStrides *uint32, pOffsets *uint32)
	//c0:slot 14
	CtxMap(self uintptr, pResource uintptr, subresource uintptr, mapType uintptr, mapFlags uintptr, pMappedResource unsafe.Pointer) uintptr
	//c0:slot 35
	CtxOMSetBlendState(self uintptr, pBlendState uintptr, blendFactor *float32, sampleMask uintptr)
	//c0:slot 36
	CtxOMSetDepthStencilState(self uintptr, pDepthStencilState uintptr, stencilRef uintptr)
	//c0:slot 10
	CtxPSSetSamplers(self uintptr, startSlot uintptr, numSamplers uintptr, ppSamplers *uintptr)
	//c0:slot 45
	CtxRSSetScissorRects(self uintptr, numRects uintptr, pRects unsafe.Pointer)
	//c0:slot 43
	CtxRSSetState(self uintptr, pRasterizerState uintptr)
	//c0:slot 57
	CtxResolveSubresource(self uintptr, pDstResource uintptr, dstSubresource uintptr, pSrcResource uintptr, srcSubresource uintptr, format uintptr)
	//c0:slot 15
	CtxUnmap(self uintptr, pResource uintptr, subresource uintptr)
	//c0:slot 26
	CtxVSSetSamplers(self uintptr, startSlot uintptr, numSamplers uintptr, ppSamplers *uintptr)
	//c0:slot 25
	CtxVSSetShaderResources(self uintptr, startSlot uintptr, numViews uintptr, ppShaderResourceViews *uintptr)
	//c0:slot 20
	D3DCreateBlendState(self uintptr, pBlendStateDesc unsafe.Pointer, ppBlendState unsafe.Pointer) uintptr
	//c0:slot 21
	D3DCreateDepthStencilState(self uintptr, pDepthStencilDesc unsafe.Pointer, ppDepthStencilState unsafe.Pointer) uintptr
	//c0:slot 10
	D3DCreateDepthStencilView(self uintptr, pResource uintptr, pDesc unsafe.Pointer, ppDepthStencilView unsafe.Pointer) uintptr
	//c0:slot 11
	D3DCreateInputLayout(self uintptr, pInputElementDescs unsafe.Pointer, numElements uintptr, pShaderBytecodeWithInputSignature *byte, bytecodeLength uintptr, ppInputLayout unsafe.Pointer) uintptr
	//c0:slot 24
	D3DCreateQuery(self uintptr, pQueryDesc unsafe.Pointer, ppQuery unsafe.Pointer) uintptr
	//c0:slot 22
	D3DCreateRasterizerState(self uintptr, pRasterizerDesc unsafe.Pointer, ppRasterizerState unsafe.Pointer) uintptr
	//c0:slot 23
	D3DCreateSamplerState(self uintptr, pSamplerDesc unsafe.Pointer, ppSamplerState unsafe.Pointer) uintptr
	//c0:slot 6
	D3DCreateTexture3D(self uintptr, pDesc unsafe.Pointer, pInitialData uintptr, ppTexture3D unsafe.Pointer) uintptr
	//c0:slot 39
	D3DGetDeviceRemovedReason(self uintptr) uintptr
	//c0:slot 8
	DXGIAdapterGetDesc(self uintptr, pDesc unsafe.Pointer) uintptr
}
