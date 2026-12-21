//go:build windows

package ffi

import (
	"unsafe"
)

func TS2TxDrawD2D(self uintptr, dc uintptr, bounds unsafe.Pointer, a2 uintptr, txtViewActive uintptr) uintptr {
	return comCall(self, 22, dc, uintptr(bounds), a2, txtViewActive)
}

func TSOnTxInPlaceActivate(self uintptr, rc unsafe.Pointer) {
	comCall(self, 9, uintptr(rc))
}

func TSOnTxInPlaceDeactivate(self uintptr) {
	comCall(self, 10)
}

func TSOnTxPropertyBitsChange(self uintptr, mask uintptr, bits uintptr) {
	comCall(self, 19, mask, bits)
}

func TSOnTxSetCursor(self uintptr, dvAspectContent uintptr, a1 uintptr, a2 uintptr, a3 uintptr, a4 uintptr, a5 uintptr, rc unsafe.Pointer, px uintptr, py uintptr) uintptr {
	return comCall(self, 7, dvAspectContent, a1, a2, a3, a4, a5, uintptr(rc), px, py)
}

func TSOnTxUIActivate(self uintptr) {
	comCall(self, 11)
}

func TSOnTxUIDeactivate(self uintptr) {
	comCall(self, 12)
}

func TSTxGetText(self uintptr, bstr **uint16) uintptr {
	return comCall(self, 13, uintptr(unsafe.Pointer(bstr)))
}

func TSTxGetVScroll(self uintptr, minV *int32, maxV *int32, posV *int32, pageV *int32, enabled *int32) uintptr {
	return comCall(self, 6, uintptr(unsafe.Pointer(minV)), uintptr(unsafe.Pointer(maxV)), uintptr(unsafe.Pointer(posV)), uintptr(unsafe.Pointer(pageV)), uintptr(unsafe.Pointer(enabled)))
}

func TSTxSendMessage(self uintptr, msg uintptr, wParam uintptr, lParam uintptr, res *uintptr) uintptr {
	return comCall(self, 3, msg, wParam, lParam, uintptr(unsafe.Pointer(res)))
}
