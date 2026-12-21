//go:build windows

package ffi

import (
	"unsafe"
)

func CtxIASetVertexBuffersCanvas(self uintptr, startSlot uintptr, numBuffers uintptr, ppVertexBuffers *uintptr, pStrides *uint32, pOffsets *uint32) {
	comCall(self, 18, startSlot, numBuffers, uintptr(unsafe.Pointer(ppVertexBuffers)), uintptr(unsafe.Pointer(pStrides)), uintptr(unsafe.Pointer(pOffsets)))
}

func CtxOMSetBlendStateCanvas(self uintptr, pBlendState uintptr, blendFactor *float32, sampleMask uintptr) {
	comCall(self, 35, pBlendState, uintptr(unsafe.Pointer(blendFactor)), sampleMask)
}

func CtxRSSetStateCanvas(self uintptr, pRasterizerState uintptr) {
	comCall(self, 43, pRasterizerState)
}

func D3DCreateBlendStateCanvas(self uintptr, pBlendStateDesc unsafe.Pointer, ppBlendState unsafe.Pointer) uintptr {
	return comCall(self, 20, uintptr(pBlendStateDesc), uintptr(ppBlendState))
}

func D3DCreateInputLayoutCanvas(self uintptr, pInputElementDescs unsafe.Pointer, numElements uintptr, pShaderBytecodeWithInputSignature *byte, bytecodeLength uintptr, ppInputLayout unsafe.Pointer) uintptr {
	return comCall(self, 11, uintptr(pInputElementDescs), numElements, uintptr(unsafe.Pointer(pShaderBytecodeWithInputSignature)), bytecodeLength, uintptr(ppInputLayout))
}

func D3DCreateRasterizerCanvas(self uintptr, pRasterizerDesc unsafe.Pointer, ppRasterizerState unsafe.Pointer) uintptr {
	return comCall(self, 22, uintptr(pRasterizerDesc), uintptr(ppRasterizerState))
}
