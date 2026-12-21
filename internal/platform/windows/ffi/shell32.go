//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// The functions of shell32.dll reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:c
type shell32Calls interface {
	//c0:fn procDragQueryFileW.Addr()
	DragQueryFileW(h uintptr, i uintptr, buf *uint16, a3 uintptr) uintptr
	//c0:fn procSHAddToRecentDocs.Addr()
	SHAddToRecentDocs(shardPathW uintptr, a1 *uint16)
	//c0:fn procSHCreateItemFromParsingName.Addr()
	SHCreateItemFromParsingName(a0 *uint16, a1 uintptr, iidShellItem unsafe.Pointer, item unsafe.Pointer) uintptr
	//c0:fn procSHCreateShellItemArrayFromIDLists.Addr()
	SHCreateShellItemArrayFromIDLists(a0 uintptr, ids *uintptr, items unsafe.Pointer) uintptr
	//c0:fn procSHDoDragDrop.Addr()
	SHDoDragDrop(hwnd uintptr, data uintptr, a2 uintptr, allowed uintptr, effect *uint32) uintptr
	//c0:fn procSHGetPropertyStoreForWindow.Addr()
	SHGetPropertyStoreForWindow(hwnd uintptr, iidPropertyStore unsafe.Pointer, store unsafe.Pointer) uintptr
	//c0:fn procSHParseDisplayName.Addr()
	SHParseDisplayName(name *uint16, a1 uintptr, id *uintptr, a3 uintptr, a4 uintptr) uintptr
	//c0:fn procSetCurrentProcessExplicitAppUserModelID.Addr()
	SetCurrentProcessExplicitAppUserModelID(a0 *uint16) uintptr
	//c0:fn procShellNotifyIconGetRect.Addr()
	ShellNotifyIconGetRect(identifier unsafe.Pointer, bounds unsafe.Pointer) uintptr
	//c0:fn procShellNotifyIconW.Addr()
	ShellNotifyIconW(nimDelete uintptr, data unsafe.Pointer) uintptr
	//c0:fn procSHGetKnownFolderPath.Addr()
	SHGetKnownFolderPath(folder unsafe.Pointer, flags uintptr, token uintptr, path **uint16) uintptr
}

// The functions of shell32.dll reenter: they may run Go on the calling goroutine, or no one has shown they cannot. Their last error is returned after their result.
//
//c0:c errno
type shell32CallsErrno interface {
	//c0:fn procShellExecuteExW.Addr()
	ShellExecuteExW(info unsafe.Pointer) uintptr
}
