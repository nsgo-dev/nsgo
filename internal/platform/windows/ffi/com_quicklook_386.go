//go:build windows

package ffi

import (
	"unsafe"
)

func PreviewRender(self uintptr) uintptr {
	return comCall(self, 5)
}

func PreviewSetFocus(self uintptr) {
	comCall(self, 7)
}

func PreviewSetRect(self uintptr, prc unsafe.Pointer) uintptr {
	return comCall(self, 4, uintptr(prc))
}

func PreviewSetWindow(self uintptr, hwnd uintptr, prc unsafe.Pointer) uintptr {
	return comCall(self, 3, hwnd, uintptr(prc))
}

func PreviewTranslate(self uintptr, pmsg unsafe.Pointer) uintptr {
	return comCall(self, 9, uintptr(pmsg))
}

func PreviewUnload(self uintptr) uintptr {
	return comCall(self, 6)
}

func ObjectWithSiteSetSite(self uintptr, pUnkSite uintptr) uintptr {
	return comCall(self, 3, pUnkSite)
}

func InitializeWithStream(self uintptr, pstream uintptr, grfMode uintptr) uintptr {
	return comCall(self, 3, pstream, grfMode)
}

func InitializeWithItem(self uintptr, psi uintptr, grfMode uintptr) uintptr {
	return comCall(self, 3, psi, grfMode)
}

func InitializeWithFile(self uintptr, pszFilePath *uint16, grfMode uintptr) uintptr {
	return comCall(self, 3, uintptr(unsafe.Pointer(pszFilePath)), grfMode)
}
