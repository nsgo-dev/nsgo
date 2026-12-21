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
	FileDialogAdvise(self uintptr, pfde unsafe.Pointer, pdwCookie *uint32) uintptr
	//c0:slot 13
	FileDialogGetFolder(self uintptr, ppsi unsafe.Pointer) uintptr
	//c0:slot 10
	FileDialogGetOptions(self uintptr, pfos *uint32)
	//c0:slot 20
	FileDialogGetResult(self uintptr, ppsi unsafe.Pointer) uintptr
	//c0:slot 27
	FileDialogGetResults(self uintptr, ppenum unsafe.Pointer) uintptr
	//c0:slot 22
	FileDialogSetDefaultExtension(self uintptr, pszDefaultExtension *uint16)
	//c0:slot 15
	FileDialogSetFileName(self uintptr, pszName *uint16) uintptr
	//c0:slot 4
	FileDialogSetFileTypes(self uintptr, cFileTypes uintptr, rgFilterSpec unsafe.Pointer) uintptr
	//c0:slot 12
	FileDialogSetFolder(self uintptr, psi uintptr)
	//c0:slot 18
	FileDialogSetOkButtonLabel(self uintptr, pszText *uint16)
	//c0:slot 9
	FileDialogSetOptions(self uintptr, fos uintptr) uintptr
	//c0:slot 17
	FileDialogSetTitle(self uintptr, pszTitle *uint16)
	//c0:slot 3
	FileDialogShow(self uintptr, hwndOwner uintptr) uintptr
	//c0:slot 8
	FileDialogUnadvise(self uintptr, dwCookie uintptr)
	//c0:slot 18
	FileOperationDeleteItem(self uintptr, psiItem uintptr, pfopsItem unsafe.Pointer) uintptr
	//c0:slot 22
	FileOperationGetAnyOperationsAborted(self uintptr, pfAnyOperationsAborted *int32)
	//c0:slot 21
	FileOperationPerformOperations(self uintptr) uintptr
	//c0:slot 5
	FileOperationSetOperationFlags(self uintptr, dwOperationFlags uintptr) uintptr
	//c0:slot 7
	ItemArrayGetCount(self uintptr, pdwNumItems *uint32)
	//c0:slot 8
	ItemArrayGetItemAt(self uintptr, dwIndex uintptr, ppsi unsafe.Pointer) uintptr
	//c0:slot 5
	ShellItemGetName(self uintptr, sigdnName uintptr, ppszName **uint16) uintptr
}
