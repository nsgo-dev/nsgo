//go:build windows && (amd64 || arm64)

package ffi

// The COM methods of savepreflight.go reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:com
type savepreflightMethods interface {
	//c0:slot 11
	FileDialogAddText(self uintptr, saveRefusalControl uintptr, a1 *uint16) uintptr
	//c0:slot 16
	FileDialogGetFileName(self uintptr, fileName **uint16) uintptr
	//c0:slot 12
	FileDialogSetLabel(self uintptr, saveRefusalControl uintptr, a1 *uint16)
	//c0:slot 14
	FileDialogSetState(self uintptr, saveRefusalControl uintptr, dialogControlShown uintptr)
	//c0:slot 3
	OleWindowGetWindow(self uintptr, hwnd *uintptr) uintptr
}
