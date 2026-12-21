//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// The COM methods of system.go reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:com
type systemMethods interface {
	//c0:slot 7
	FileDialogAdvise(self uintptr, events unsafe.Pointer, cookie *uint32) uintptr
	//c0:slot 13
	FileDialogGetFolder(self uintptr, folder unsafe.Pointer) uintptr
	//c0:slot 10
	FileDialogGetOptions(self uintptr, options *uint32)
	//c0:slot 20
	FileDialogGetResult(self uintptr, item unsafe.Pointer) uintptr
	//c0:slot 27
	FileDialogGetResults(self uintptr, items unsafe.Pointer) uintptr
	//c0:slot 22
	FileDialogSetDefaultExtension(self uintptr, a0 *uint16)
	//c0:slot 15
	FileDialogSetFileName(self uintptr, empty *uint16) uintptr
	//c0:slot 4
	FileDialogSetFileTypes(self uintptr, a0 uintptr, filter unsafe.Pointer) uintptr
	//c0:slot 12
	FileDialogSetFolder(self uintptr, item uintptr)
	//c0:slot 18
	FileDialogSetOkButtonLabel(self uintptr, a0 *uint16)
	//c0:slot 9
	FileDialogSetOptions(self uintptr, options uintptr) uintptr
	//c0:slot 17
	FileDialogSetTitle(self uintptr, a0 *uint16)
	//c0:slot 3
	FileDialogShow(self uintptr, a0 uintptr) uintptr
	//c0:slot 8
	FileDialogUnadvise(self uintptr, cookie uintptr)
	//c0:slot 18
	FileOperationDeleteItem(self uintptr, item uintptr, sink unsafe.Pointer) uintptr
	//c0:slot 22
	FileOperationGetAnyOperationsAborted(self uintptr, aborted *int32)
	//c0:slot 21
	FileOperationPerformOperations(self uintptr) uintptr
	//c0:slot 5
	FileOperationSetOperationFlags(self uintptr, a0 uintptr) uintptr
	//c0:slot 7
	ItemArrayGetCount(self uintptr, n *uint32)
	//c0:slot 8
	ItemArrayGetItemAt(self uintptr, i uintptr, item unsafe.Pointer) uintptr
	//c0:slot 5
	ShellItemGetName(self uintptr, sigdnFileSysPath uintptr, name **uint16) uintptr
}
