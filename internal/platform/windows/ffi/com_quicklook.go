//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// The COM methods of quicklook.go reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:com
type quicklookMethods interface {
	//c0:slot 5
	PreviewRender(self uintptr) uintptr
	//c0:slot 7
	PreviewSetFocus(self uintptr)
	//c0:slot 4
	PreviewSetRect(self uintptr, prc unsafe.Pointer) uintptr
	//c0:slot 3
	PreviewSetWindow(self uintptr, hwnd uintptr, prc unsafe.Pointer) uintptr
	//c0:slot 9
	PreviewTranslate(self uintptr, pmsg unsafe.Pointer) uintptr
	//c0:slot 6
	PreviewUnload(self uintptr) uintptr
}

// A preview handler's site and initialization reenter: the handler, another app's code, may call back the frame NSGo implements.
//
//c0:com
type previewSites interface {
	//c0:slot 3
	ObjectWithSiteSetSite(self uintptr, pUnkSite uintptr) uintptr
	//c0:slot 3
	InitializeWithStream(self uintptr, pstream uintptr, grfMode uintptr) uintptr
	//c0:slot 3
	InitializeWithItem(self uintptr, psi uintptr, grfMode uintptr) uintptr
	//c0:slot 3
	InitializeWithFile(self uintptr, pszFilePath *uint16, grfMode uintptr) uintptr
}
