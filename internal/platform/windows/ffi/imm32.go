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
	ImmAssociateContextEx(hWnd uintptr, hIMC uintptr, dwFlags uintptr)
	//c0:fn procImmGetCompositionStringW.Addr()
	ImmGetCompositionStringW(hIMC uintptr, dwIndex uintptr, lpBuf *byte, dwBufLen uintptr) uintptr
	//c0:fn procImmGetCandidateWindow.Addr()
	ImmGetCandidateWindow(hIMC uintptr, dwIndex uintptr, lpCandidate unsafe.Pointer) uintptr
	//c0:fn procImmGetCompositionWindow.Addr()
	ImmGetCompositionWindow(hIMC uintptr, lpCompForm unsafe.Pointer) uintptr
	//c0:fn procImmGetContext.Addr()
	ImmGetContext(hWnd uintptr) uintptr
	//c0:fn procImmGetOpenStatus.Addr()
	ImmGetOpenStatus(hIMC uintptr) uintptr
	//c0:fn procImmIsIME.Addr()
	ImmIsIME(hKL uintptr) uintptr
	//c0:fn procImmNotifyIME.Addr()
	ImmNotifyIME(hIMC uintptr, dwAction uintptr, dwIndex uintptr, dwValue uintptr)
	//c0:fn procImmReleaseContext.Addr()
	ImmReleaseContext(hWnd uintptr, hIMC uintptr)
	//c0:fn procImmSetCandidateWindow.Addr()
	ImmSetCandidateWindow(hIMC uintptr, lpCandidate unsafe.Pointer)
	//c0:fn procImmSetCompositionStringW.Addr()
	ImmSetCompositionStringW(hIMC uintptr, dwIndex uintptr, lpComp unsafe.Pointer, dwCompLen uintptr, lpRead unsafe.Pointer, dwReadLen uintptr) uintptr
	//c0:fn procImmSetCompositionWindow.Addr()
	ImmSetCompositionWindow(hIMC uintptr, lpCompForm unsafe.Pointer)
	//c0:fn procImmSetOpenStatus.Addr()
	ImmSetOpenStatus(hIMC uintptr, fOpen uintptr) uintptr
}
