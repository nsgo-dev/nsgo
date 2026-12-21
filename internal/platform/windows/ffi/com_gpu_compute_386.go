//go:build windows

package ffi

import (
	"unsafe"
)

func CtxCSSetConstantBuffers(self uintptr, startSlot uintptr, numBuffers uintptr, ppConstantBuffers *uintptr) {
	comCall(self, 71, startSlot, numBuffers, uintptr(unsafe.Pointer(ppConstantBuffers)))
}

func CtxCSSetSamplers(self uintptr, startSlot uintptr, numSamplers uintptr, ppSamplers *uintptr) {
	comCall(self, 70, startSlot, numSamplers, uintptr(unsafe.Pointer(ppSamplers)))
}

func CtxCSSetShader(self uintptr, pComputeShader uintptr, ppClassInstances uintptr, numClassInstances uintptr) {
	comCall(self, 69, pComputeShader, ppClassInstances, numClassInstances)
}

func CtxCSSetShaderResources(self uintptr, startSlot uintptr, numViews uintptr, ppShaderResourceViews *uintptr) {
	comCall(self, 67, startSlot, numViews, uintptr(unsafe.Pointer(ppShaderResourceViews)))
}

func CtxCSSetUnorderedAccessViews(self uintptr, startSlot uintptr, numUAVs uintptr, ppUnorderedAccessViews *uintptr, pUAVInitialCounts uintptr) {
	comCall(self, 68, startSlot, numUAVs, uintptr(unsafe.Pointer(ppUnorderedAccessViews)), pUAVInitialCounts)
}

func CtxClearUnorderedAccessViewUint(self uintptr, pUnorderedAccessView uintptr, values *uint32) {
	comCall(self, 51, pUnorderedAccessView, uintptr(unsafe.Pointer(values)))
}

func CtxDispatch(self uintptr, threadGroupCountX uintptr, threadGroupCountY uintptr, threadGroupCountZ uintptr) {
	comCall(self, 41, threadGroupCountX, threadGroupCountY, threadGroupCountZ)
}

func CtxDispatchIndirect(self uintptr, pBufferForArgs uintptr, alignedByteOffsetForArgs uintptr) {
	comCall(self, 42, pBufferForArgs, alignedByteOffsetForArgs)
}

func D3DCreateComputeShader(self uintptr, pShaderBytecode *byte, bytecodeLength uintptr, pClassLinkage uintptr, ppComputeShader unsafe.Pointer) uintptr {
	return comCall(self, 18, uintptr(unsafe.Pointer(pShaderBytecode)), bytecodeLength, pClassLinkage, uintptr(ppComputeShader))
}

func D3DCreateUnorderedAccessView(self uintptr, pResource uintptr, pDesc unsafe.Pointer, ppUAView unsafe.Pointer) uintptr {
	return comCall(self, 8, pResource, uintptr(pDesc), uintptr(ppUAView))
}

func D3DGetFeatureLevel(self uintptr) uintptr {
	return comCall(self, 37)
}

func CtxVSSetConstantBuffers(self uintptr, startSlot uintptr, numBuffers uintptr, ppConstantBuffers *uintptr) {
	comCall(self, 7, startSlot, numBuffers, uintptr(unsafe.Pointer(ppConstantBuffers)))
}

func Ctx1VSSetConstantBuffers1(self uintptr, startSlot uintptr, numBuffers uintptr, ppConstantBuffers *uintptr, pFirstConstant *uint32, pNumConstants *uint32) {
	comCall(self, 119, startSlot, numBuffers, uintptr(unsafe.Pointer(ppConstantBuffers)), uintptr(unsafe.Pointer(pFirstConstant)), uintptr(unsafe.Pointer(pNumConstants)))
}

func Ctx1PSSetConstantBuffers1(self uintptr, startSlot uintptr, numBuffers uintptr, ppConstantBuffers *uintptr, pFirstConstant *uint32, pNumConstants *uint32) {
	comCall(self, 123, startSlot, numBuffers, uintptr(unsafe.Pointer(ppConstantBuffers)), uintptr(unsafe.Pointer(pFirstConstant)), uintptr(unsafe.Pointer(pNumConstants)))
}

func Ctx1CSSetConstantBuffers1(self uintptr, startSlot uintptr, numBuffers uintptr, ppConstantBuffers *uintptr, pFirstConstant *uint32, pNumConstants *uint32) {
	comCall(self, 124, startSlot, numBuffers, uintptr(unsafe.Pointer(ppConstantBuffers)), uintptr(unsafe.Pointer(pFirstConstant)), uintptr(unsafe.Pointer(pNumConstants)))
}
