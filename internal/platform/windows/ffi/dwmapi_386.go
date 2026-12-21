//go:build windows

package ffi

import (
	"unsafe"
)

func DwmExtendFrameIntoClientArea(hWnd uintptr, pMarInset unsafe.Pointer) uintptr {
	r, _, _ := procDwmExtendFrameIntoClientArea.Call(hWnd, uintptr(pMarInset))
	return r
}

func DwmFlush() uintptr {
	r, _, _ := procDwmFlush.Call()
	return r
}

func DwmGetCompositionTimingInfo(hwnd uintptr, pTimingInfo *byte) uintptr {
	r, _, _ := procDwmGetCompositionTimingInfo.Call(hwnd, uintptr(unsafe.Pointer(pTimingInfo)))
	return r
}

func DwmGetWindowAttribute(hwnd uintptr, dwAttribute uintptr, pvAttribute unsafe.Pointer, cbAttribute uintptr) uintptr {
	r, _, _ := ProcDwmGetWindowAttribute.Call(hwnd, dwAttribute, uintptr(pvAttribute), cbAttribute)
	return r
}

func DwmSetWindowAttribute(hwnd uintptr, dwAttribute uintptr, pvAttribute unsafe.Pointer, cbAttribute uintptr) uintptr {
	r, _, _ := ProcDwmSetWindowAttribute.Call(hwnd, dwAttribute, uintptr(pvAttribute), cbAttribute)
	return r
}
