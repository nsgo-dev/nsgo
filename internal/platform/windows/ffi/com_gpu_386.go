//go:build windows

package ffi

import (
	"math"
	"unsafe"
)

func CtxBegin(self uintptr, pAsync uintptr) {
	comCall(self, 27, pAsync)
}

func CtxClearDepthStencilView(self uintptr, pDepthStencilView uintptr, clearFlags uintptr, depth float32, stencil uintptr) {
	comCall(self, 53, pDepthStencilView, clearFlags, uintptr(math.Float32bits(depth)), stencil)
}

func CtxCopyResource(self uintptr, pDstResource uintptr, pSrcResource uintptr) {
	comCall(self, 47, pDstResource, pSrcResource)
}

func CtxCopySubresourceRegion(self uintptr, pDstResource uintptr, dstSubresource uintptr, dstX uintptr, dstY uintptr, dstZ uintptr, pSrcResource uintptr, srcSubresource uintptr, pSrcBox unsafe.Pointer) {
	comCall(self, 46, pDstResource, dstSubresource, dstX, dstY, dstZ, pSrcResource, srcSubresource, uintptr(pSrcBox))
}

func CtxDrawIndexed(self uintptr, indexCount uintptr, startIndexLocation uintptr, baseVertexLocation uintptr) {
	comCall(self, 12, indexCount, startIndexLocation, baseVertexLocation)
}

func CtxDrawIndexedInstanced(self uintptr, indexCountPerInstance uintptr, instanceCount uintptr, startIndexLocation uintptr, baseVertexLocation uintptr, startInstanceLocation uintptr) {
	comCall(self, 20, indexCountPerInstance, instanceCount, startIndexLocation, baseVertexLocation, startInstanceLocation)
}

func CtxDrawIndexedInstancedIndirect(self uintptr, pBufferForArgs uintptr, alignedByteOffsetForArgs uintptr) {
	comCall(self, 39, pBufferForArgs, alignedByteOffsetForArgs)
}

func CtxDrawInstanced(self uintptr, vertexCountPerInstance uintptr, instanceCount uintptr, startVertexLocation uintptr, startInstanceLocation uintptr) {
	comCall(self, 21, vertexCountPerInstance, instanceCount, startVertexLocation, startInstanceLocation)
}

func CtxDrawInstancedIndirect(self uintptr, pBufferForArgs uintptr, alignedByteOffsetForArgs uintptr) {
	comCall(self, 40, pBufferForArgs, alignedByteOffsetForArgs)
}

func CtxEnd(self uintptr, pAsync uintptr) {
	comCall(self, 28, pAsync)
}

func CtxFlush(self uintptr) {
	comCall(self, 111)
}

func CtxGetData(self uintptr, pAsync uintptr, pData uintptr, dataSize uintptr, getDataFlags uintptr) uintptr {
	return comCall(self, 29, pAsync, pData, dataSize, getDataFlags)
}

func CtxIASetIndexBuffer(self uintptr, pIndexBuffer uintptr, format uintptr, offset uintptr) {
	comCall(self, 19, pIndexBuffer, format, offset)
}

func CtxIASetVertexBuffers(self uintptr, startSlot uintptr, numBuffers uintptr, ppVertexBuffers *uintptr, pStrides *uint32, pOffsets *uint32) {
	comCall(self, 18, startSlot, numBuffers, uintptr(unsafe.Pointer(ppVertexBuffers)), uintptr(unsafe.Pointer(pStrides)), uintptr(unsafe.Pointer(pOffsets)))
}

func CtxMap(self uintptr, pResource uintptr, subresource uintptr, mapType uintptr, mapFlags uintptr, pMappedResource unsafe.Pointer) uintptr {
	return comCall(self, 14, pResource, subresource, mapType, mapFlags, uintptr(pMappedResource))
}

func CtxOMSetBlendState(self uintptr, pBlendState uintptr, blendFactor *float32, sampleMask uintptr) {
	comCall(self, 35, pBlendState, uintptr(unsafe.Pointer(blendFactor)), sampleMask)
}

func CtxOMSetDepthStencilState(self uintptr, pDepthStencilState uintptr, stencilRef uintptr) {
	comCall(self, 36, pDepthStencilState, stencilRef)
}

func CtxPSSetSamplers(self uintptr, startSlot uintptr, numSamplers uintptr, ppSamplers *uintptr) {
	comCall(self, 10, startSlot, numSamplers, uintptr(unsafe.Pointer(ppSamplers)))
}

func CtxRSSetScissorRects(self uintptr, numRects uintptr, pRects unsafe.Pointer) {
	comCall(self, 45, numRects, uintptr(pRects))
}

func CtxRSSetState(self uintptr, pRasterizerState uintptr) {
	comCall(self, 43, pRasterizerState)
}

func CtxResolveSubresource(self uintptr, pDstResource uintptr, dstSubresource uintptr, pSrcResource uintptr, srcSubresource uintptr, format uintptr) {
	comCall(self, 57, pDstResource, dstSubresource, pSrcResource, srcSubresource, format)
}

func CtxUnmap(self uintptr, pResource uintptr, subresource uintptr) {
	comCall(self, 15, pResource, subresource)
}

func CtxVSSetSamplers(self uintptr, startSlot uintptr, numSamplers uintptr, ppSamplers *uintptr) {
	comCall(self, 26, startSlot, numSamplers, uintptr(unsafe.Pointer(ppSamplers)))
}

func CtxVSSetShaderResources(self uintptr, startSlot uintptr, numViews uintptr, ppShaderResourceViews *uintptr) {
	comCall(self, 25, startSlot, numViews, uintptr(unsafe.Pointer(ppShaderResourceViews)))
}

func D3DCreateBlendState(self uintptr, pBlendStateDesc unsafe.Pointer, ppBlendState unsafe.Pointer) uintptr {
	return comCall(self, 20, uintptr(pBlendStateDesc), uintptr(ppBlendState))
}

func D3DCreateDepthStencilState(self uintptr, pDepthStencilDesc unsafe.Pointer, ppDepthStencilState unsafe.Pointer) uintptr {
	return comCall(self, 21, uintptr(pDepthStencilDesc), uintptr(ppDepthStencilState))
}

func D3DCreateDepthStencilView(self uintptr, pResource uintptr, pDesc unsafe.Pointer, ppDepthStencilView unsafe.Pointer) uintptr {
	return comCall(self, 10, pResource, uintptr(pDesc), uintptr(ppDepthStencilView))
}

func D3DCreateInputLayout(self uintptr, pInputElementDescs unsafe.Pointer, numElements uintptr, pShaderBytecodeWithInputSignature *byte, bytecodeLength uintptr, ppInputLayout unsafe.Pointer) uintptr {
	return comCall(self, 11, uintptr(pInputElementDescs), numElements, uintptr(unsafe.Pointer(pShaderBytecodeWithInputSignature)), bytecodeLength, uintptr(ppInputLayout))
}

func D3DCreateQuery(self uintptr, pQueryDesc unsafe.Pointer, ppQuery unsafe.Pointer) uintptr {
	return comCall(self, 24, uintptr(pQueryDesc), uintptr(ppQuery))
}

func D3DCreateRasterizerState(self uintptr, pRasterizerDesc unsafe.Pointer, ppRasterizerState unsafe.Pointer) uintptr {
	return comCall(self, 22, uintptr(pRasterizerDesc), uintptr(ppRasterizerState))
}

func D3DCreateSamplerState(self uintptr, pSamplerDesc unsafe.Pointer, ppSamplerState unsafe.Pointer) uintptr {
	return comCall(self, 23, uintptr(pSamplerDesc), uintptr(ppSamplerState))
}

func D3DCreateTexture3D(self uintptr, pDesc unsafe.Pointer, pInitialData uintptr, ppTexture3D unsafe.Pointer) uintptr {
	return comCall(self, 6, uintptr(pDesc), pInitialData, uintptr(ppTexture3D))
}

func D3DGetDeviceRemovedReason(self uintptr) uintptr {
	return comCall(self, 39)
}

func DXGIAdapterGetDesc(self uintptr, pDesc unsafe.Pointer) uintptr {
	return comCall(self, 8, uintptr(pDesc))
}
