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

func PreviewSetRect(self uintptr, area unsafe.Pointer) uintptr {
	return comCall(self, 4, uintptr(area))
}

func PreviewSetWindow(self uintptr, hwnd uintptr, area unsafe.Pointer) uintptr {
	return comCall(self, 3, hwnd, uintptr(area))
}

func PreviewTranslate(self uintptr, m unsafe.Pointer) uintptr {
	return comCall(self, 9, uintptr(m))
}

func PreviewUnload(self uintptr) uintptr {
	return comCall(self, 6)
}

func ObjectWithSiteSetSite(self uintptr, site uintptr) uintptr {
	return comCall(self, 3, site)
}

func InitializeWithStream(self uintptr, stream uintptr, mode uintptr) uintptr {
	return comCall(self, 3, stream, mode)
}

func InitializeWithItem(self uintptr, item uintptr, mode uintptr) uintptr {
	return comCall(self, 3, item, mode)
}

func InitializeWithFile(self uintptr, path *uint16, mode uintptr) uintptr {
	return comCall(self, 3, uintptr(unsafe.Pointer(path)), mode)
}
