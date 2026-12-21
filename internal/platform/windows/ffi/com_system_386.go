//go:build windows

package ffi

import (
	"unsafe"
)

func FileDialogAdvise(self uintptr, pfde unsafe.Pointer, pdwCookie *uint32) uintptr {
	return comCall(self, 7, uintptr(pfde), uintptr(unsafe.Pointer(pdwCookie)))
}

func FileDialogGetFolder(self uintptr, ppsi unsafe.Pointer) uintptr {
	return comCall(self, 13, uintptr(ppsi))
}

func FileDialogGetOptions(self uintptr, pfos *uint32) {
	comCall(self, 10, uintptr(unsafe.Pointer(pfos)))
}

func FileDialogGetResult(self uintptr, ppsi unsafe.Pointer) uintptr {
	return comCall(self, 20, uintptr(ppsi))
}

func FileDialogGetResults(self uintptr, ppenum unsafe.Pointer) uintptr {
	return comCall(self, 27, uintptr(ppenum))
}

func FileDialogSetDefaultExtension(self uintptr, pszDefaultExtension *uint16) {
	comCall(self, 22, uintptr(unsafe.Pointer(pszDefaultExtension)))
}

func FileDialogSetFileName(self uintptr, pszName *uint16) uintptr {
	return comCall(self, 15, uintptr(unsafe.Pointer(pszName)))
}

func FileDialogSetFileTypes(self uintptr, cFileTypes uintptr, rgFilterSpec unsafe.Pointer) uintptr {
	return comCall(self, 4, cFileTypes, uintptr(rgFilterSpec))
}

func FileDialogSetFolder(self uintptr, psi uintptr) {
	comCall(self, 12, psi)
}

func FileDialogSetOkButtonLabel(self uintptr, pszText *uint16) {
	comCall(self, 18, uintptr(unsafe.Pointer(pszText)))
}

func FileDialogSetOptions(self uintptr, fos uintptr) uintptr {
	return comCall(self, 9, fos)
}

func FileDialogSetTitle(self uintptr, pszTitle *uint16) {
	comCall(self, 17, uintptr(unsafe.Pointer(pszTitle)))
}

func FileDialogShow(self uintptr, hwndOwner uintptr) uintptr {
	return comCall(self, 3, hwndOwner)
}

func FileDialogUnadvise(self uintptr, dwCookie uintptr) {
	comCall(self, 8, dwCookie)
}

func FileOperationDeleteItem(self uintptr, psiItem uintptr, pfopsItem unsafe.Pointer) uintptr {
	return comCall(self, 18, psiItem, uintptr(pfopsItem))
}

func FileOperationGetAnyOperationsAborted(self uintptr, pfAnyOperationsAborted *int32) {
	comCall(self, 22, uintptr(unsafe.Pointer(pfAnyOperationsAborted)))
}

func FileOperationPerformOperations(self uintptr) uintptr {
	return comCall(self, 21)
}

func FileOperationSetOperationFlags(self uintptr, dwOperationFlags uintptr) uintptr {
	return comCall(self, 5, dwOperationFlags)
}

func ItemArrayGetCount(self uintptr, pdwNumItems *uint32) {
	comCall(self, 7, uintptr(unsafe.Pointer(pdwNumItems)))
}

func ItemArrayGetItemAt(self uintptr, dwIndex uintptr, ppsi unsafe.Pointer) uintptr {
	return comCall(self, 8, dwIndex, uintptr(ppsi))
}

func ShellItemGetName(self uintptr, sigdnName uintptr, ppszName **uint16) uintptr {
	return comCall(self, 5, sigdnName, uintptr(unsafe.Pointer(ppszName)))
}
