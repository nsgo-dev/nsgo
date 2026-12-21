//go:build windows && (amd64 || arm64)

package ffi

// The COM methods of savepreflight.go reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:com
type savepreflightMethods interface {
	//c0:slot 11
	FileDialogAddText(self uintptr, dwIDCtl uintptr, pszText *uint16) uintptr
	//c0:slot 16
	FileDialogGetFileName(self uintptr, pszName **uint16) uintptr
	//c0:slot 12
	FileDialogSetLabel(self uintptr, dwIDCtl uintptr, pszLabel *uint16)
	//c0:slot 14
	FileDialogSetState(self uintptr, dwIDCtl uintptr, dwState uintptr)
	//c0:slot 3
	OleWindowGetWindow(self uintptr, phwnd *uintptr) uintptr
}
