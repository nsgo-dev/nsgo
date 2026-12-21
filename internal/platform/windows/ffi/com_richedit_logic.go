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
	TS2TxDrawD2D(self uintptr, dc uintptr, bounds unsafe.Pointer, a2 uintptr, txtViewActive uintptr) uintptr
	//c0:slot 9
	TSOnTxInPlaceActivate(self uintptr, rc unsafe.Pointer)
	//c0:slot 10
	TSOnTxInPlaceDeactivate(self uintptr)
	//c0:slot 19
	TSOnTxPropertyBitsChange(self uintptr, mask uintptr, bits uintptr)
	//c0:slot 7
	TSOnTxSetCursor(self uintptr, dvAspectContent uintptr, a1 uintptr, a2 uintptr, a3 uintptr, a4 uintptr, a5 uintptr, rc unsafe.Pointer, px uintptr, py uintptr) uintptr
	//c0:slot 11
	TSOnTxUIActivate(self uintptr)
	//c0:slot 12
	TSOnTxUIDeactivate(self uintptr)
	//c0:slot 13
	TSTxGetText(self uintptr, bstr **uint16) uintptr
	//c0:slot 6
	TSTxGetVScroll(self uintptr, minV *int32, maxV *int32, posV *int32, pageV *int32, enabled *int32) uintptr
	//c0:slot 3
	TSTxSendMessage(self uintptr, msg uintptr, wParam uintptr, lParam uintptr, res *uintptr) uintptr
}
