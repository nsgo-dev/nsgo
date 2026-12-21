//go:build windows

package ffi

import (
	"unsafe"
)

func DTMAddDataRequested(self uintptr, handler uintptr, token unsafe.Pointer) uintptr {
	return comCall(self, 6, handler, uintptr(token))
}

func DTMInteropGetForWindow(self uintptr, appWindow uintptr, riid unsafe.Pointer, dataTransferManager unsafe.Pointer) uintptr {
	return comCall(self, 3, appWindow, uintptr(riid), uintptr(dataTransferManager))
}

func DTMInteropShowShareUIForWindow(self uintptr, appWindow uintptr) uintptr {
	return comCall(self, 4, appWindow)
}

func DTMRemoveDataRequested(self uintptr, token uint64) {
	comCall(self, 7, uintptr(uint32(token)), uintptr(token>>32))
}

func DataPackage2SetWebLink(self uintptr, value uintptr) {
	comCall(self, 7, value)
}

func DataPackageGetProperties(self uintptr, value unsafe.Pointer) uintptr {
	return comCall(self, 7, uintptr(value))
}

func DataPackagePropsPutTitle(self uintptr, value uintptr) {
	comCall(self, 7, value)
}

func DataPackageSetStorageItemsReadOnly(self uintptr, value uintptr) {
	comCall(self, 22, value)
}

func DataPackageSetText(self uintptr, value uintptr) {
	comCall(self, 16, value)
}

func DataRequestGetData(self uintptr, pbData unsafe.Pointer) uintptr {
	return comCall(self, 6, uintptr(pbData))
}

func DataRequestedGetRequest(self uintptr, value unsafe.Pointer) uintptr {
	return comCall(self, 6, uintptr(value))
}

func StorageFileGetFileFromPathAsync(self uintptr, path uintptr, operation unsafe.Pointer) uintptr {
	return comCall(self, 6, path, uintptr(operation))
}

func UriFactoryCreateUri(self uintptr, uri uintptr, instance unsafe.Pointer) uintptr {
	return comCall(self, 6, uri, uintptr(instance))
}
