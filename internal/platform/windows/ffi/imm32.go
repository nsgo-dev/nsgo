//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// The functions of imm32.dll reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:c
type imm32Calls interface {
	//c0:fn procImmAssociateContextEx.Addr()
	ImmAssociateContextEx(hwnd uintptr, a1 uintptr, flags uintptr)
	//c0:fn procImmGetCompositionStringW.Addr()
	ImmGetCompositionStringW(himc uintptr, which uintptr, buf *byte, a3 uintptr) uintptr
	//c0:fn procImmGetCandidateWindow.Addr()
	ImmGetCandidateWindow(himc uintptr, index uintptr, cand unsafe.Pointer) uintptr
	//c0:fn procImmGetCompositionWindow.Addr()
	ImmGetCompositionWindow(himc uintptr, comp unsafe.Pointer) uintptr
	//c0:fn procImmGetContext.Addr()
	ImmGetContext(hwnd uintptr) uintptr
	//c0:fn procImmGetOpenStatus.Addr()
	ImmGetOpenStatus(himc uintptr) uintptr
	//c0:fn procImmIsIME.Addr()
	ImmIsIME(hkl uintptr) uintptr
	//c0:fn procImmNotifyIME.Addr()
	ImmNotifyIME(himc uintptr, niCompositionStr uintptr, action uintptr, a3 uintptr)
	//c0:fn procImmReleaseContext.Addr()
	ImmReleaseContext(hwnd uintptr, himc uintptr)
	//c0:fn procImmSetCandidateWindow.Addr()
	ImmSetCandidateWindow(himc uintptr, cand unsafe.Pointer)
	//c0:fn procImmSetCompositionStringW.Addr()
	ImmSetCompositionStringW(himc uintptr, index uintptr, comp unsafe.Pointer, compLen uintptr, read unsafe.Pointer, readLen uintptr) uintptr
	//c0:fn procImmSetCompositionWindow.Addr()
	ImmSetCompositionWindow(himc uintptr, comp unsafe.Pointer)
	//c0:fn procImmSetOpenStatus.Addr()
	ImmSetOpenStatus(himc uintptr, open uintptr) uintptr
}
