//go:build windows

package ffi

import (
	"unsafe"
)

func DwmExtendFrameIntoClientArea(hwnd uintptr, m unsafe.Pointer) uintptr {
	r, _, _ := procDwmExtendFrameIntoClientArea.Call(hwnd, uintptr(m))
	return r
}

func DwmFlush() uintptr {
	r, _, _ := procDwmFlush.Call()
	return r
}

func DwmGetCompositionTimingInfo(a0 uintptr, info *byte) uintptr {
	r, _, _ := procDwmGetCompositionTimingInfo.Call(a0, uintptr(unsafe.Pointer(info)))
	return r
}

func DwmGetWindowAttribute(hwnd uintptr, dwmwaNCRenderingEnabled uintptr, enabled unsafe.Pointer, a3 uintptr) uintptr {
	r, _, _ := ProcDwmGetWindowAttribute.Call(hwnd, dwmwaNCRenderingEnabled, uintptr(enabled), a3)
	return r
}

func DwmSetWindowAttribute(hwnd uintptr, dwmwaSystemBackdropType uintptr, backdrop unsafe.Pointer, a3 uintptr) uintptr {
	r, _, _ := ProcDwmSetWindowAttribute.Call(hwnd, dwmwaSystemBackdropType, uintptr(backdrop), a3)
	return r
}
