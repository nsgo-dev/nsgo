//go:build windows

package ffi

import (
	"unsafe"
)

func TS2TxDrawD2D(self uintptr, pRenderTarget uintptr, lprcBounds unsafe.Pointer, lprcUpdate uintptr, lViewId uintptr) uintptr {
	return comCall(self, 22, pRenderTarget, uintptr(lprcBounds), lprcUpdate, lViewId)
}

func TSOnTxInPlaceActivate(self uintptr, prcClient unsafe.Pointer) {
	comCall(self, 9, uintptr(prcClient))
}

func TSOnTxInPlaceDeactivate(self uintptr) {
	comCall(self, 10)
}

func TSOnTxPropertyBitsChange(self uintptr, dwMask uintptr, dwBits uintptr) {
	comCall(self, 19, dwMask, dwBits)
}

func TSOnTxSetCursor(self uintptr, dwDrawAspect uintptr, lindex uintptr, pvAspect uintptr, ptd uintptr, hdcDraw uintptr, hicTargetDev uintptr, lprcClient unsafe.Pointer, x uintptr, y uintptr) uintptr {
	return comCall(self, 7, dwDrawAspect, lindex, pvAspect, ptd, hdcDraw, hicTargetDev, uintptr(lprcClient), x, y)
}

func TSOnTxUIActivate(self uintptr) {
	comCall(self, 11)
}

func TSOnTxUIDeactivate(self uintptr) {
	comCall(self, 12)
}

func TSTxGetText(self uintptr, pbstrText **uint16) uintptr {
	return comCall(self, 13, uintptr(unsafe.Pointer(pbstrText)))
}

func TSTxGetVScroll(self uintptr, plMin *int32, plMax *int32, plPos *int32, plPage *int32, pfEnabled *int32) uintptr {
	return comCall(self, 6, uintptr(unsafe.Pointer(plMin)), uintptr(unsafe.Pointer(plMax)), uintptr(unsafe.Pointer(plPos)), uintptr(unsafe.Pointer(plPage)), uintptr(unsafe.Pointer(pfEnabled)))
}

func TSTxSendMessage(self uintptr, msg uintptr, wparam uintptr, lparam uintptr, plresult *uintptr) uintptr {
	return comCall(self, 3, msg, wparam, lparam, uintptr(unsafe.Pointer(plresult)))
}
