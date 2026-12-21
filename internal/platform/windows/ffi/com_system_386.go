//go:build windows

package ffi

import (
	"unsafe"
)

func FileDialogAdvise(self uintptr, events unsafe.Pointer, cookie *uint32) uintptr {
	return comCall(self, 7, uintptr(events), uintptr(unsafe.Pointer(cookie)))
}

func FileDialogGetFolder(self uintptr, folder unsafe.Pointer) uintptr {
	return comCall(self, 13, uintptr(folder))
}

func FileDialogGetOptions(self uintptr, options *uint32) {
	comCall(self, 10, uintptr(unsafe.Pointer(options)))
}

func FileDialogGetResult(self uintptr, item unsafe.Pointer) uintptr {
	return comCall(self, 20, uintptr(item))
}

func FileDialogGetResults(self uintptr, items unsafe.Pointer) uintptr {
	return comCall(self, 27, uintptr(items))
}

func FileDialogSetDefaultExtension(self uintptr, a0 *uint16) {
	comCall(self, 22, uintptr(unsafe.Pointer(a0)))
}

func FileDialogSetFileName(self uintptr, empty *uint16) uintptr {
	return comCall(self, 15, uintptr(unsafe.Pointer(empty)))
}

func FileDialogSetFileTypes(self uintptr, a0 uintptr, filter unsafe.Pointer) uintptr {
	return comCall(self, 4, a0, uintptr(filter))
}

func FileDialogSetFolder(self uintptr, item uintptr) {
	comCall(self, 12, item)
}

func FileDialogSetOkButtonLabel(self uintptr, a0 *uint16) {
	comCall(self, 18, uintptr(unsafe.Pointer(a0)))
}

func FileDialogSetOptions(self uintptr, options uintptr) uintptr {
	return comCall(self, 9, options)
}

func FileDialogSetTitle(self uintptr, a0 *uint16) {
	comCall(self, 17, uintptr(unsafe.Pointer(a0)))
}

func FileDialogShow(self uintptr, a0 uintptr) uintptr {
	return comCall(self, 3, a0)
}

func FileDialogUnadvise(self uintptr, cookie uintptr) {
	comCall(self, 8, cookie)
}

func FileOperationDeleteItem(self uintptr, item uintptr, sink unsafe.Pointer) uintptr {
	return comCall(self, 18, item, uintptr(sink))
}

func FileOperationGetAnyOperationsAborted(self uintptr, aborted *int32) {
	comCall(self, 22, uintptr(unsafe.Pointer(aborted)))
}

func FileOperationPerformOperations(self uintptr) uintptr {
	return comCall(self, 21)
}

func FileOperationSetOperationFlags(self uintptr, a0 uintptr) uintptr {
	return comCall(self, 5, a0)
}

func ItemArrayGetCount(self uintptr, n *uint32) {
	comCall(self, 7, uintptr(unsafe.Pointer(n)))
}

func ItemArrayGetItemAt(self uintptr, i uintptr, item unsafe.Pointer) uintptr {
	return comCall(self, 8, i, uintptr(item))
}

func ShellItemGetName(self uintptr, sigdnFileSysPath uintptr, name **uint16) uintptr {
	return comCall(self, 5, sigdnFileSysPath, uintptr(unsafe.Pointer(name)))
}
