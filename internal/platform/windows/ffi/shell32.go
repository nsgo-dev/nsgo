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
	DragQueryFileW(hDrop uintptr, iFile uintptr, lpszFile *uint16, cch uintptr) uintptr
	//c0:fn procSHAddToRecentDocs.Addr()
	SHAddToRecentDocs(uFlags uintptr, pv *uint16)
	//c0:fn procSHCreateItemFromParsingName.Addr()
	SHCreateItemFromParsingName(pszPath *uint16, pbc uintptr, riid unsafe.Pointer, ppv unsafe.Pointer) uintptr
	//c0:fn procSHCreateShellItemArrayFromIDLists.Addr()
	SHCreateShellItemArrayFromIDLists(cidl uintptr, rgpidl *uintptr, ppsiItemArray unsafe.Pointer) uintptr
	//c0:fn procSHDoDragDrop.Addr()
	SHDoDragDrop(hwnd uintptr, pdata uintptr, pdsrc uintptr, dwEffect uintptr, pdwEffect *uint32) uintptr
	//c0:fn procSHGetPropertyStoreForWindow.Addr()
	SHGetPropertyStoreForWindow(hwnd uintptr, riid unsafe.Pointer, ppv unsafe.Pointer) uintptr
	//c0:fn procSHParseDisplayName.Addr()
	SHParseDisplayName(pszName *uint16, pbc uintptr, ppidl *uintptr, sfgaoIn uintptr, psfgaoOut uintptr) uintptr
	//c0:fn procSetCurrentProcessExplicitAppUserModelID.Addr()
	SetCurrentProcessExplicitAppUserModelID(appID *uint16) uintptr
	//c0:fn procShellNotifyIconGetRect.Addr()
	ShellNotifyIconGetRect(identifier unsafe.Pointer, iconLocation unsafe.Pointer) uintptr
	//c0:fn procShellNotifyIconW.Addr()
	ShellNotifyIconW(dwMessage uintptr, lpData unsafe.Pointer) uintptr
	//c0:fn procSHGetKnownFolderPath.Addr()
	SHGetKnownFolderPath(rfid unsafe.Pointer, dwFlags uintptr, hToken uintptr, ppszPath **uint16) uintptr
}

// The functions of shell32.dll reenter: they may run Go on the calling goroutine, or no one has shown they cannot. Their last error is returned after their result.
//
//c0:c errno
type shell32CallsErrno interface {
	//c0:fn procShellExecuteExW.Addr()
	ShellExecuteExW(pExecInfo unsafe.Pointer) uintptr
}
