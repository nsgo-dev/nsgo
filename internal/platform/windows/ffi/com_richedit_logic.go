//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// The COM methods of richedit_logic.go reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:com
type richeditLogicMethods interface {
	//c0:slot 22
	TS2TxDrawD2D(self uintptr, pRenderTarget uintptr, lprcBounds unsafe.Pointer, lprcUpdate uintptr, lViewId uintptr) uintptr
	//c0:slot 9
	TSOnTxInPlaceActivate(self uintptr, prcClient unsafe.Pointer)
	//c0:slot 10
	TSOnTxInPlaceDeactivate(self uintptr)
	//c0:slot 19
	TSOnTxPropertyBitsChange(self uintptr, dwMask uintptr, dwBits uintptr)
	//c0:slot 7
	TSOnTxSetCursor(self uintptr, dwDrawAspect uintptr, lindex uintptr, pvAspect uintptr, ptd uintptr, hdcDraw uintptr, hicTargetDev uintptr, lprcClient unsafe.Pointer, x uintptr, y uintptr) uintptr
	//c0:slot 11
	TSOnTxUIActivate(self uintptr)
	//c0:slot 12
	TSOnTxUIDeactivate(self uintptr)
	//c0:slot 13
	TSTxGetText(self uintptr, pbstrText **uint16) uintptr
	//c0:slot 6
	TSTxGetVScroll(self uintptr, plMin *int32, plMax *int32, plPos *int32, plPage *int32, pfEnabled *int32) uintptr
	//c0:slot 3
	TSTxSendMessage(self uintptr, msg uintptr, wparam uintptr, lparam uintptr, plresult *uintptr) uintptr
}
