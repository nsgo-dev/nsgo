//go:build windows

package ffi

import (
	"unsafe"
)

func CtxCSSetConstantBuffers(self uintptr, numWorkgroupsRegister uintptr, maxCSCB uintptr, ptr *uintptr) {
	comCall(self, 71, numWorkgroupsRegister, maxCSCB, uintptr(unsafe.Pointer(ptr)))
}

func CtxCSSetSamplers(self uintptr, register uintptr, maxCSSampler uintptr, ptr *uintptr) {
	comCall(self, 70, register, maxCSSampler, uintptr(unsafe.Pointer(ptr)))
}

func CtxCSSetShader(self uintptr, cs uintptr, a1 uintptr, a2 uintptr) {
	comCall(self, 69, cs, a1, a2)
}

func CtxCSSetShaderResources(self uintptr, register uintptr, maxCSSRV uintptr, ptr *uintptr) {
	comCall(self, 67, register, maxCSSRV, uintptr(unsafe.Pointer(ptr)))
}

func CtxCSSetUnorderedAccessViews(self uintptr, register uintptr, maxCSUAV uintptr, ptr *uintptr, a3 uintptr) {
	comCall(self, 68, register, maxCSUAV, uintptr(unsafe.Pointer(ptr)), a3)
}

func CtxClearUnorderedAccessViewUint(self uintptr, uav uintptr, zeros *uint32) {
	comCall(self, 51, uav, uintptr(unsafe.Pointer(zeros)))
}

func CtxDispatch(self uintptr, u0 uintptr, u1 uintptr, u2 uintptr) {
	comCall(self, 41, u0, u1, u2)
}

func CtxDispatchIndirect(self uintptr, buf uintptr, offset uintptr) {
	comCall(self, 42, buf, offset)
}

func D3DCreateComputeShader(self uintptr, csBC *byte, a1 uintptr, a2 uintptr, cs unsafe.Pointer) uintptr {
	return comCall(self, 18, uintptr(unsafe.Pointer(csBC)), a1, a2, uintptr(cs))
}

func D3DCreateUnorderedAccessView(self uintptr, buf uintptr, desc unsafe.Pointer, uav unsafe.Pointer) uintptr {
	return comCall(self, 8, buf, uintptr(desc), uintptr(uav))
}

func D3DGetFeatureLevel(self uintptr) uintptr {
	return comCall(self, 37)
}

func CtxVSSetConstantBuffers(self uintptr, slot uintptr, n uintptr, buffers *uintptr) {
	comCall(self, 7, slot, n, uintptr(unsafe.Pointer(buffers)))
}

func Ctx1VSSetConstantBuffers1(self uintptr, slot uintptr, n uintptr, buffers *uintptr, first *uint32, count *uint32) {
	comCall(self, 119, slot, n, uintptr(unsafe.Pointer(buffers)), uintptr(unsafe.Pointer(first)), uintptr(unsafe.Pointer(count)))
}

func Ctx1PSSetConstantBuffers1(self uintptr, slot uintptr, n uintptr, buffers *uintptr, first *uint32, count *uint32) {
	comCall(self, 123, slot, n, uintptr(unsafe.Pointer(buffers)), uintptr(unsafe.Pointer(first)), uintptr(unsafe.Pointer(count)))
}

func Ctx1CSSetConstantBuffers1(self uintptr, slot uintptr, n uintptr, buffers *uintptr, first *uint32, count *uint32) {
	comCall(self, 124, slot, n, uintptr(unsafe.Pointer(buffers)), uintptr(unsafe.Pointer(first)), uintptr(unsafe.Pointer(count)))
}
