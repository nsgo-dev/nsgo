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
	CtxCSSetConstantBuffers(self uintptr, numWorkgroupsRegister uintptr, maxCSCB uintptr, ptr *uintptr)
	//c0:slot 70
	CtxCSSetSamplers(self uintptr, register uintptr, maxCSSampler uintptr, ptr *uintptr)
	//c0:slot 69
	CtxCSSetShader(self uintptr, cs uintptr, a1 uintptr, a2 uintptr)
	//c0:slot 67
	CtxCSSetShaderResources(self uintptr, register uintptr, maxCSSRV uintptr, ptr *uintptr)
	//c0:slot 68
	CtxCSSetUnorderedAccessViews(self uintptr, register uintptr, maxCSUAV uintptr, ptr *uintptr, a3 uintptr)
	//c0:slot 51
	CtxClearUnorderedAccessViewUint(self uintptr, uav uintptr, zeros *uint32)
	//c0:slot 41
	CtxDispatch(self uintptr, u0 uintptr, u1 uintptr, u2 uintptr)
	//c0:slot 42
	CtxDispatchIndirect(self uintptr, buf uintptr, offset uintptr)
	//c0:slot 18
	D3DCreateComputeShader(self uintptr, csBC *byte, a1 uintptr, a2 uintptr, cs unsafe.Pointer) uintptr
	//c0:slot 8
	D3DCreateUnorderedAccessView(self uintptr, buf uintptr, desc unsafe.Pointer, uav unsafe.Pointer) uintptr
	//c0:slot 37
	D3DGetFeatureLevel(self uintptr) uintptr
}

// Leaves: Direct3D 11's immediate context runs no application code.
//
//c0:com noreenter
type constantBufferLeaves interface {
	//c0:slot 7
	CtxVSSetConstantBuffers(self uintptr, slot uintptr, n uintptr, buffers *uintptr)
	//c0:slot 119
	Ctx1VSSetConstantBuffers1(self uintptr, slot uintptr, n uintptr, buffers *uintptr, first *uint32, count *uint32)
	//c0:slot 123
	Ctx1PSSetConstantBuffers1(self uintptr, slot uintptr, n uintptr, buffers *uintptr, first *uint32, count *uint32)
	//c0:slot 124
	Ctx1CSSetConstantBuffers1(self uintptr, slot uintptr, n uintptr, buffers *uintptr, first *uint32, count *uint32)
}
