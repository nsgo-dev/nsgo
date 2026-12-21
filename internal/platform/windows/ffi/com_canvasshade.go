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
	CtxIASetVertexBuffersCanvas(self uintptr, startSlot uintptr, numBuffers uintptr, ppVertexBuffers *uintptr, pStrides *uint32, pOffsets *uint32)
	//c0:slot 35
	CtxOMSetBlendStateCanvas(self uintptr, pBlendState uintptr, blendFactor *float32, sampleMask uintptr)
	//c0:slot 43
	CtxRSSetStateCanvas(self uintptr, pRasterizerState uintptr)
	//c0:slot 20
	D3DCreateBlendStateCanvas(self uintptr, pBlendStateDesc unsafe.Pointer, ppBlendState unsafe.Pointer) uintptr
	//c0:slot 11
	D3DCreateInputLayoutCanvas(self uintptr, pInputElementDescs unsafe.Pointer, numElements uintptr, pShaderBytecodeWithInputSignature *byte, bytecodeLength uintptr, ppInputLayout unsafe.Pointer) uintptr
	//c0:slot 22
	D3DCreateRasterizerCanvas(self uintptr, pRasterizerDesc unsafe.Pointer, ppRasterizerState unsafe.Pointer) uintptr
}
