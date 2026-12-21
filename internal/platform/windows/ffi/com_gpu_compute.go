//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// Leaves: Direct3D 11's device, immediate context and DXGI's adapters run no application code.
//
//c0:com noreenter
type gpuComputeDirect3d interface {
	//c0:slot 71
	CtxCSSetConstantBuffers(self uintptr, startSlot uintptr, numBuffers uintptr, ppConstantBuffers *uintptr)
	//c0:slot 70
	CtxCSSetSamplers(self uintptr, startSlot uintptr, numSamplers uintptr, ppSamplers *uintptr)
	//c0:slot 69
	CtxCSSetShader(self uintptr, pComputeShader uintptr, ppClassInstances uintptr, numClassInstances uintptr)
	//c0:slot 67
	CtxCSSetShaderResources(self uintptr, startSlot uintptr, numViews uintptr, ppShaderResourceViews *uintptr)
	//c0:slot 68
	CtxCSSetUnorderedAccessViews(self uintptr, startSlot uintptr, numUAVs uintptr, ppUnorderedAccessViews *uintptr, pUAVInitialCounts uintptr)
	//c0:slot 51
	CtxClearUnorderedAccessViewUint(self uintptr, pUnorderedAccessView uintptr, values *uint32)
	//c0:slot 41
	CtxDispatch(self uintptr, threadGroupCountX uintptr, threadGroupCountY uintptr, threadGroupCountZ uintptr)
	//c0:slot 42
	CtxDispatchIndirect(self uintptr, pBufferForArgs uintptr, alignedByteOffsetForArgs uintptr)
	//c0:slot 18
	D3DCreateComputeShader(self uintptr, pShaderBytecode *byte, bytecodeLength uintptr, pClassLinkage uintptr, ppComputeShader unsafe.Pointer) uintptr
	//c0:slot 8
	D3DCreateUnorderedAccessView(self uintptr, pResource uintptr, pDesc unsafe.Pointer, ppUAView unsafe.Pointer) uintptr
	//c0:slot 37
	D3DGetFeatureLevel(self uintptr) uintptr
}

// Leaves: Direct3D 11's immediate context runs no application code.
//
//c0:com noreenter
type constantBufferLeaves interface {
	//c0:slot 7
	CtxVSSetConstantBuffers(self uintptr, startSlot uintptr, numBuffers uintptr, ppConstantBuffers *uintptr)
	//c0:slot 119
	Ctx1VSSetConstantBuffers1(self uintptr, startSlot uintptr, numBuffers uintptr, ppConstantBuffers *uintptr, pFirstConstant *uint32, pNumConstants *uint32)
	//c0:slot 123
	Ctx1PSSetConstantBuffers1(self uintptr, startSlot uintptr, numBuffers uintptr, ppConstantBuffers *uintptr, pFirstConstant *uint32, pNumConstants *uint32)
	//c0:slot 124
	Ctx1CSSetConstantBuffers1(self uintptr, startSlot uintptr, numBuffers uintptr, ppConstantBuffers *uintptr, pFirstConstant *uint32, pNumConstants *uint32)
}
