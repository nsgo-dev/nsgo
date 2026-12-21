//go:build windows

package ffi

import (
	"syscall"
	"unsafe"
)

func DragQueryFileW(hDrop uintptr, iFile uintptr, lpszFile *uint16, cch uintptr) uintptr {
	r, _, _ := procDragQueryFileW.Call(hDrop, iFile, uintptr(unsafe.Pointer(lpszFile)), cch)
	return r
}

func SHAddToRecentDocs(uFlags uintptr, pv *uint16) {
	procSHAddToRecentDocs.Call(uFlags, uintptr(unsafe.Pointer(pv)))
}

func SHCreateItemFromParsingName(pszPath *uint16, pbc uintptr, riid unsafe.Pointer, ppv unsafe.Pointer) uintptr {
	r, _, _ := procSHCreateItemFromParsingName.Call(uintptr(unsafe.Pointer(pszPath)), pbc, uintptr(riid), uintptr(ppv))
	return r
}

func SHCreateShellItemArrayFromIDLists(cidl uintptr, rgpidl *uintptr, ppsiItemArray unsafe.Pointer) uintptr {
	r, _, _ := procSHCreateShellItemArrayFromIDLists.Call(cidl, uintptr(unsafe.Pointer(rgpidl)), uintptr(ppsiItemArray))
	return r
}

func SHDoDragDrop(hwnd uintptr, pdata uintptr, pdsrc uintptr, dwEffect uintptr, pdwEffect *uint32) uintptr {
	r, _, _ := procSHDoDragDrop.Call(hwnd, pdata, pdsrc, dwEffect, uintptr(unsafe.Pointer(pdwEffect)))
	return r
}

func SHGetPropertyStoreForWindow(hwnd uintptr, riid unsafe.Pointer, ppv unsafe.Pointer) uintptr {
	r, _, _ := procSHGetPropertyStoreForWindow.Call(hwnd, uintptr(riid), uintptr(ppv))
	return r
}

func SHParseDisplayName(pszName *uint16, pbc uintptr, ppidl *uintptr, sfgaoIn uintptr, psfgaoOut uintptr) uintptr {
	r, _, _ := procSHParseDisplayName.Call(uintptr(unsafe.Pointer(pszName)), pbc, uintptr(unsafe.Pointer(ppidl)), sfgaoIn, psfgaoOut)
	return r
}

func SetCurrentProcessExplicitAppUserModelID(appID *uint16) uintptr {
	r, _, _ := procSetCurrentProcessExplicitAppUserModelID.Call(uintptr(unsafe.Pointer(appID)))
	return r
}

func ShellExecuteExW(pExecInfo unsafe.Pointer) (uintptr, uintptr) {
	r, _, err := procShellExecuteExW.Call(uintptr(pExecInfo))
	return r, uintptr(err.(syscall.Errno))
}

func ShellNotifyIconGetRect(identifier unsafe.Pointer, iconLocation unsafe.Pointer) uintptr {
	r, _, _ := procShellNotifyIconGetRect.Call(uintptr(identifier), uintptr(iconLocation))
	return r
}

func ShellNotifyIconW(dwMessage uintptr, lpData unsafe.Pointer) uintptr {
	r, _, _ := procShellNotifyIconW.Call(dwMessage, uintptr(lpData))
	return r
}

func SHGetKnownFolderPath(rfid unsafe.Pointer, dwFlags uintptr, hToken uintptr, ppszPath **uint16) uintptr {
	r, _, _ := procSHGetKnownFolderPath.Call(uintptr(rfid), dwFlags, hToken, uintptr(unsafe.Pointer(ppszPath)))
	return r
}
