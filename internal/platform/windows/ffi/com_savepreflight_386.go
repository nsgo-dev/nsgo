//go:build windows

package ffi

import (
	"unsafe"
)

func FileDialogAddText(self uintptr, dwIDCtl uintptr, pszText *uint16) uintptr {
	return comCall(self, 11, dwIDCtl, uintptr(unsafe.Pointer(pszText)))
}

func FileDialogGetFileName(self uintptr, pszName **uint16) uintptr {
	return comCall(self, 16, uintptr(unsafe.Pointer(pszName)))
}

func FileDialogSetLabel(self uintptr, dwIDCtl uintptr, pszLabel *uint16) {
	comCall(self, 12, dwIDCtl, uintptr(unsafe.Pointer(pszLabel)))
}

func FileDialogSetState(self uintptr, dwIDCtl uintptr, dwState uintptr) {
	comCall(self, 14, dwIDCtl, dwState)
}

func OleWindowGetWindow(self uintptr, phwnd *uintptr) uintptr {
	return comCall(self, 3, uintptr(unsafe.Pointer(phwnd)))
}
