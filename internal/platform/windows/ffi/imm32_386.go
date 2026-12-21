//go:build windows

package ffi

import (
	"unsafe"
)

func ImmAssociateContextEx(hWnd uintptr, hIMC uintptr, dwFlags uintptr) {
	procImmAssociateContextEx.Call(hWnd, hIMC, dwFlags)
}

func ImmGetCompositionStringW(hIMC uintptr, dwIndex uintptr, lpBuf *byte, dwBufLen uintptr) uintptr {
	r, _, _ := procImmGetCompositionStringW.Call(hIMC, dwIndex, uintptr(unsafe.Pointer(lpBuf)), dwBufLen)
	return r
}

func ImmGetCompositionWindow(hIMC uintptr, lpCompForm unsafe.Pointer) uintptr {
	r, _, _ := procImmGetCompositionWindow.Call(hIMC, uintptr(lpCompForm))
	return r
}

func ImmGetContext(hWnd uintptr) uintptr {
	r, _, _ := procImmGetContext.Call(hWnd)
	return r
}

func ImmNotifyIME(hIMC uintptr, dwAction uintptr, dwIndex uintptr, dwValue uintptr) {
	procImmNotifyIME.Call(hIMC, dwAction, dwIndex, dwValue)
}

func ImmReleaseContext(hWnd uintptr, hIMC uintptr) {
	procImmReleaseContext.Call(hWnd, hIMC)
}

func ImmSetCandidateWindow(hIMC uintptr, lpCandidate unsafe.Pointer) {
	procImmSetCandidateWindow.Call(hIMC, uintptr(lpCandidate))
}

func ImmSetCompositionWindow(hIMC uintptr, lpCompForm unsafe.Pointer) {
	procImmSetCompositionWindow.Call(hIMC, uintptr(lpCompForm))
}

func ImmGetOpenStatus(hIMC uintptr) uintptr {
	r, _, _ := procImmGetOpenStatus.Call(hIMC)
	return r
}

func ImmIsIME(hKL uintptr) uintptr {
	r, _, _ := procImmIsIME.Call(hKL)
	return r
}

func ImmSetCompositionStringW(hIMC uintptr, dwIndex uintptr, lpComp unsafe.Pointer, dwCompLen uintptr, lpRead unsafe.Pointer, dwReadLen uintptr) uintptr {
	r, _, _ := procImmSetCompositionStringW.Call(hIMC, dwIndex, uintptr(lpComp), dwCompLen, uintptr(lpRead), dwReadLen)
	return r
}

func ImmSetOpenStatus(hIMC uintptr, fOpen uintptr) uintptr {
	r, _, _ := procImmSetOpenStatus.Call(hIMC, fOpen)
	return r
}

func ImmGetCandidateWindow(hIMC uintptr, dwIndex uintptr, lpCandidate unsafe.Pointer) uintptr {
	r, _, _ := procImmGetCandidateWindow.Call(hIMC, dwIndex, uintptr(lpCandidate))
	return r
}
