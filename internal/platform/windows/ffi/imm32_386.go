//go:build windows

package ffi

import (
	"unsafe"
)

func ImmAssociateContextEx(hwnd uintptr, a1 uintptr, flags uintptr) {
	procImmAssociateContextEx.Call(hwnd, a1, flags)
}

func ImmGetCompositionStringW(himc uintptr, which uintptr, buf *byte, a3 uintptr) uintptr {
	r, _, _ := procImmGetCompositionStringW.Call(himc, which, uintptr(unsafe.Pointer(buf)), a3)
	return r
}

func ImmGetCompositionWindow(himc uintptr, comp unsafe.Pointer) uintptr {
	r, _, _ := procImmGetCompositionWindow.Call(himc, uintptr(comp))
	return r
}

func ImmGetContext(hwnd uintptr) uintptr {
	r, _, _ := procImmGetContext.Call(hwnd)
	return r
}

func ImmNotifyIME(himc uintptr, niCompositionStr uintptr, action uintptr, a3 uintptr) {
	procImmNotifyIME.Call(himc, niCompositionStr, action, a3)
}

func ImmReleaseContext(hwnd uintptr, himc uintptr) {
	procImmReleaseContext.Call(hwnd, himc)
}

func ImmSetCandidateWindow(himc uintptr, cand unsafe.Pointer) {
	procImmSetCandidateWindow.Call(himc, uintptr(cand))
}

func ImmSetCompositionWindow(himc uintptr, comp unsafe.Pointer) {
	procImmSetCompositionWindow.Call(himc, uintptr(comp))
}

func ImmGetOpenStatus(himc uintptr) uintptr {
	r, _, _ := procImmGetOpenStatus.Call(himc)
	return r
}

func ImmIsIME(hkl uintptr) uintptr {
	r, _, _ := procImmIsIME.Call(hkl)
	return r
}

func ImmSetCompositionStringW(himc uintptr, index uintptr, comp unsafe.Pointer, compLen uintptr, read unsafe.Pointer, readLen uintptr) uintptr {
	r, _, _ := procImmSetCompositionStringW.Call(himc, index, uintptr(comp), compLen, uintptr(read), readLen)
	return r
}

func ImmSetOpenStatus(himc uintptr, open uintptr) uintptr {
	r, _, _ := procImmSetOpenStatus.Call(himc, open)
	return r
}

func ImmGetCandidateWindow(himc uintptr, index uintptr, cand unsafe.Pointer) uintptr {
	r, _, _ := procImmGetCandidateWindow.Call(himc, index, uintptr(cand))
	return r
}
