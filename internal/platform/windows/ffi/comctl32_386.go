//go:build windows

package ffi

import (
	"syscall"
)

func DefSubclassProc(hWnd uintptr, uMsg uintptr, wParam uintptr, lParam uintptr) uintptr {
	r, _, _ := ProcDefSubclassProc.Call(hWnd, uMsg, wParam, lParam)
	return r
}

func RemoveWindowSubclass(hWnd uintptr, pfnSubclass uintptr, uIdSubclass uintptr) {
	ProcRemoveWindowSubclass.Call(hWnd, pfnSubclass, uIdSubclass)
}

func SetWindowSubclass(hWnd uintptr, pfnSubclass uintptr, uIdSubclass uintptr, dwRefData uintptr) (uintptr, uintptr) {
	r, _, err := ProcSetWindowSubclass.Call(hWnd, pfnSubclass, uIdSubclass, dwRefData)
	return r, uintptr(err.(syscall.Errno))
}
