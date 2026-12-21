//go:build windows

package ffi

import (
	"syscall"
)

func DefSubclassProc(hwnd uintptr, message uintptr, wParam uintptr, lParam uintptr) uintptr {
	r, _, _ := ProcDefSubclassProc.Call(hwnd, message, wParam, lParam)
	return r
}

func RemoveWindowSubclass(hwnd uintptr, frameOverrideSubclass uintptr, embeddedRootSubclassID uintptr) {
	ProcRemoveWindowSubclass.Call(hwnd, frameOverrideSubclass, embeddedRootSubclassID)
}

func SetWindowSubclass(hwnd uintptr, frameOverrideSubclass uintptr, embeddedRootSubclassID uintptr, a3 uintptr) (uintptr, uintptr) {
	r, _, err := ProcSetWindowSubclass.Call(hwnd, frameOverrideSubclass, embeddedRootSubclassID, a3)
	return r, uintptr(err.(syscall.Errno))
}
