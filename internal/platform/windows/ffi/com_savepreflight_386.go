//go:build windows

package ffi

import (
	"unsafe"
)

func FileDialogAddText(self uintptr, saveRefusalControl uintptr, a1 *uint16) uintptr {
	return comCall(self, 11, saveRefusalControl, uintptr(unsafe.Pointer(a1)))
}

func FileDialogGetFileName(self uintptr, fileName **uint16) uintptr {
	return comCall(self, 16, uintptr(unsafe.Pointer(fileName)))
}

func FileDialogSetLabel(self uintptr, saveRefusalControl uintptr, a1 *uint16) {
	comCall(self, 12, saveRefusalControl, uintptr(unsafe.Pointer(a1)))
}

func FileDialogSetState(self uintptr, saveRefusalControl uintptr, dialogControlShown uintptr) {
	comCall(self, 14, saveRefusalControl, dialogControlShown)
}

func OleWindowGetWindow(self uintptr, hwnd *uintptr) uintptr {
	return comCall(self, 3, uintptr(unsafe.Pointer(hwnd)))
}
