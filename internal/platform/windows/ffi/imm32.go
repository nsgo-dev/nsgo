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
	ImmAssociateContextEx(param0 uintptr, param1 uintptr, param2 uintptr)
	//c0:fn procImmGetCompositionStringW.Addr()
	ImmGetCompositionStringW(param0 uintptr, param1 uintptr, lpBuf *byte, dwBufLen uintptr) uintptr
	//c0:fn procImmGetCandidateWindow.Addr()
	ImmGetCandidateWindow(param0 uintptr, param1 uintptr, lpCandidate unsafe.Pointer) uintptr
	//c0:fn procImmGetCompositionWindow.Addr()
	ImmGetCompositionWindow(param0 uintptr, lpCompForm unsafe.Pointer) uintptr
	//c0:fn procImmGetContext.Addr()
	ImmGetContext(param0 uintptr) uintptr
	//c0:fn procImmGetOpenStatus.Addr()
	ImmGetOpenStatus(param0 uintptr) uintptr
	//c0:fn procImmIsIME.Addr()
	ImmIsIME(param0 uintptr) uintptr
	//c0:fn procImmNotifyIME.Addr()
	ImmNotifyIME(param0 uintptr, dwAction uintptr, dwIndex uintptr, dwValue uintptr)
	//c0:fn procImmReleaseContext.Addr()
	ImmReleaseContext(param0 uintptr, param1 uintptr)
	//c0:fn procImmSetCandidateWindow.Addr()
	ImmSetCandidateWindow(param0 uintptr, lpCandidate unsafe.Pointer)
	//c0:fn procImmSetCompositionStringW.Addr()
	ImmSetCompositionStringW(param0 uintptr, dwIndex uintptr, lpComp unsafe.Pointer, dwCompLen uintptr, lpRead unsafe.Pointer, dwReadLen uintptr) uintptr
	//c0:fn procImmSetCompositionWindow.Addr()
	ImmSetCompositionWindow(param0 uintptr, lpCompForm unsafe.Pointer)
	//c0:fn procImmSetOpenStatus.Addr()
	ImmSetOpenStatus(param0 uintptr, param1 uintptr) uintptr
}
