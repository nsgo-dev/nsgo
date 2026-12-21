//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// The functions of dwmapi.dll reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:c
type dwmapiCalls interface {
	//c0:fn procDwmExtendFrameIntoClientArea.Addr()
	DwmExtendFrameIntoClientArea(hWnd uintptr, pMarInset unsafe.Pointer) uintptr
	//c0:fn ProcDwmSetWindowAttribute.Addr()
	DwmSetWindowAttribute(hwnd uintptr, dwAttribute uintptr, pvAttribute unsafe.Pointer, cbAttribute uintptr) uintptr
}

// Leaves: the desktop window manager's reads and its wait for a composition send no message to a window.
//
//c0:c noreenter
type dwmapiTiming interface {
	//c0:fn procDwmFlush.Addr()
	DwmFlush() uintptr
	//c0:fn procDwmGetCompositionTimingInfo.Addr()
	DwmGetCompositionTimingInfo(hwnd uintptr, pTimingInfo *byte) uintptr
	//c0:fn ProcDwmGetWindowAttribute.Addr()
	DwmGetWindowAttribute(hwnd uintptr, dwAttribute uintptr, pvAttribute unsafe.Pointer, cbAttribute uintptr) uintptr
}
