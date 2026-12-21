//go:build windows

package ffi

import (
	"unsafe"
)

func ImmAssociateContextEx(param0 uintptr, param1 uintptr, param2 uintptr) {
	procImmAssociateContextEx.Call(param0, param1, param2)
}

func ImmGetCompositionStringW(param0 uintptr, param1 uintptr, lpBuf *byte, dwBufLen uintptr) uintptr {
	r, _, _ := procImmGetCompositionStringW.Call(param0, param1, uintptr(unsafe.Pointer(lpBuf)), dwBufLen)
	return r
}

func ImmGetCompositionWindow(param0 uintptr, lpCompForm unsafe.Pointer) uintptr {
	r, _, _ := procImmGetCompositionWindow.Call(param0, uintptr(lpCompForm))
	return r
}

func ImmGetContext(param0 uintptr) uintptr {
	r, _, _ := procImmGetContext.Call(param0)
	return r
}

func ImmNotifyIME(param0 uintptr, dwAction uintptr, dwIndex uintptr, dwValue uintptr) {
	procImmNotifyIME.Call(param0, dwAction, dwIndex, dwValue)
}

func ImmReleaseContext(param0 uintptr, param1 uintptr) {
	procImmReleaseContext.Call(param0, param1)
}

func ImmSetCandidateWindow(param0 uintptr, lpCandidate unsafe.Pointer) {
	procImmSetCandidateWindow.Call(param0, uintptr(lpCandidate))
}

func ImmSetCompositionWindow(param0 uintptr, lpCompForm unsafe.Pointer) {
	procImmSetCompositionWindow.Call(param0, uintptr(lpCompForm))
}

func ImmGetOpenStatus(param0 uintptr) uintptr {
	r, _, _ := procImmGetOpenStatus.Call(param0)
	return r
}

func ImmIsIME(param0 uintptr) uintptr {
	r, _, _ := procImmIsIME.Call(param0)
	return r
}

func ImmSetCompositionStringW(param0 uintptr, dwIndex uintptr, lpComp unsafe.Pointer, dwCompLen uintptr, lpRead unsafe.Pointer, dwReadLen uintptr) uintptr {
	r, _, _ := procImmSetCompositionStringW.Call(param0, dwIndex, uintptr(lpComp), dwCompLen, uintptr(lpRead), dwReadLen)
	return r
}

func ImmSetOpenStatus(param0 uintptr, param1 uintptr) uintptr {
	r, _, _ := procImmSetOpenStatus.Call(param0, param1)
	return r
}

func ImmGetCandidateWindow(param0 uintptr, param1 uintptr, lpCandidate unsafe.Pointer) uintptr {
	r, _, _ := procImmGetCandidateWindow.Call(param0, param1, uintptr(lpCandidate))
	return r
}
