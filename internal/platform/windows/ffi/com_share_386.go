//go:build windows

package ffi

import (
	"unsafe"
)

func DTMAddDataRequested(self uintptr, h uintptr, token unsafe.Pointer) uintptr {
	return comCall(self, 6, h, uintptr(token))
}

func DTMInteropGetForWindow(self uintptr, owner uintptr, iidDataTransferManager unsafe.Pointer, manager unsafe.Pointer) uintptr {
	return comCall(self, 3, owner, uintptr(iidDataTransferManager), uintptr(manager))
}

func DTMInteropShowShareUIForWindow(self uintptr, owner uintptr) uintptr {
	return comCall(self, 4, owner)
}

func DTMRemoveDataRequested(self uintptr, value uint64) {
	comCall(self, 7, uintptr(uint32(value)), uintptr(value>>32))
}

func DataPackage2SetWebLink(self uintptr, uri uintptr) {
	comCall(self, 7, uri)
}

func DataPackageGetProperties(self uintptr, props unsafe.Pointer) uintptr {
	return comCall(self, 7, uintptr(props))
}

func DataPackagePropsPutTitle(self uintptr, ht uintptr) {
	comCall(self, 7, ht)
}

func DataPackageSetStorageItemsReadOnly(self uintptr, iterable uintptr) {
	comCall(self, 22, iterable)
}

func DataPackageSetText(self uintptr, ht uintptr) {
	comCall(self, 16, ht)
}

func DataRequestGetData(self uintptr, pkg unsafe.Pointer) uintptr {
	return comCall(self, 6, uintptr(pkg))
}

func DataRequestedGetRequest(self uintptr, request unsafe.Pointer) uintptr {
	return comCall(self, 6, uintptr(request))
}

func StorageFileGetFileFromPathAsync(self uintptr, hp uintptr, op unsafe.Pointer) uintptr {
	return comCall(self, 6, hp, uintptr(op))
}

func UriFactoryCreateUri(self uintptr, hu uintptr, uri unsafe.Pointer) uintptr {
	return comCall(self, 6, hu, uintptr(uri))
}
