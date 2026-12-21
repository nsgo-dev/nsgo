//go:build windows

package ffi

import (
	"syscall"
	"unsafe"
)

func DragQueryFileW(h uintptr, i uintptr, buf *uint16, a3 uintptr) uintptr {
	r, _, _ := procDragQueryFileW.Call(h, i, uintptr(unsafe.Pointer(buf)), a3)
	return r
}

func SHAddToRecentDocs(shardPathW uintptr, a1 *uint16) {
	procSHAddToRecentDocs.Call(shardPathW, uintptr(unsafe.Pointer(a1)))
}

func SHCreateItemFromParsingName(a0 *uint16, a1 uintptr, iidShellItem unsafe.Pointer, item unsafe.Pointer) uintptr {
	r, _, _ := procSHCreateItemFromParsingName.Call(uintptr(unsafe.Pointer(a0)), a1, uintptr(iidShellItem), uintptr(item))
	return r
}

func SHCreateShellItemArrayFromIDLists(a0 uintptr, ids *uintptr, items unsafe.Pointer) uintptr {
	r, _, _ := procSHCreateShellItemArrayFromIDLists.Call(a0, uintptr(unsafe.Pointer(ids)), uintptr(items))
	return r
}

func SHDoDragDrop(hwnd uintptr, data uintptr, a2 uintptr, allowed uintptr, effect *uint32) uintptr {
	r, _, _ := procSHDoDragDrop.Call(hwnd, data, a2, allowed, uintptr(unsafe.Pointer(effect)))
	return r
}

func SHGetPropertyStoreForWindow(hwnd uintptr, iidPropertyStore unsafe.Pointer, store unsafe.Pointer) uintptr {
	r, _, _ := procSHGetPropertyStoreForWindow.Call(hwnd, uintptr(iidPropertyStore), uintptr(store))
	return r
}

func SHParseDisplayName(name *uint16, a1 uintptr, id *uintptr, a3 uintptr, a4 uintptr) uintptr {
	r, _, _ := procSHParseDisplayName.Call(uintptr(unsafe.Pointer(name)), a1, uintptr(unsafe.Pointer(id)), a3, a4)
	return r
}

func SetCurrentProcessExplicitAppUserModelID(a0 *uint16) uintptr {
	r, _, _ := procSetCurrentProcessExplicitAppUserModelID.Call(uintptr(unsafe.Pointer(a0)))
	return r
}

func ShellExecuteExW(info unsafe.Pointer) (uintptr, uintptr) {
	r, _, err := procShellExecuteExW.Call(uintptr(info))
	return r, uintptr(err.(syscall.Errno))
}

func ShellNotifyIconGetRect(identifier unsafe.Pointer, bounds unsafe.Pointer) uintptr {
	r, _, _ := procShellNotifyIconGetRect.Call(uintptr(identifier), uintptr(bounds))
	return r
}

func ShellNotifyIconW(nimDelete uintptr, data unsafe.Pointer) uintptr {
	r, _, _ := procShellNotifyIconW.Call(nimDelete, uintptr(data))
	return r
}

func SHGetKnownFolderPath(folder unsafe.Pointer, flags uintptr, token uintptr, path **uint16) uintptr {
	r, _, _ := procSHGetKnownFolderPath.Call(uintptr(folder), flags, token, uintptr(unsafe.Pointer(path)))
	return r
}
