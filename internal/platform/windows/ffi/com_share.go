//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// The COM methods of share.go reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:com
type shareMethods interface {
	//c0:slot 6
	DTMAddDataRequested(self uintptr, h uintptr, token unsafe.Pointer) uintptr
	//c0:slot 3
	DTMInteropGetForWindow(self uintptr, owner uintptr, iidDataTransferManager unsafe.Pointer, manager unsafe.Pointer) uintptr
	//c0:slot 4
	DTMInteropShowShareUIForWindow(self uintptr, owner uintptr) uintptr
	//c0:slot 7
	DTMRemoveDataRequested(self uintptr, value uint64)
	//c0:slot 7
	DataPackage2SetWebLink(self uintptr, uri uintptr)
	//c0:slot 7
	DataPackageGetProperties(self uintptr, props unsafe.Pointer) uintptr
	//c0:slot 7
	DataPackagePropsPutTitle(self uintptr, ht uintptr)
	//c0:slot 22
	DataPackageSetStorageItemsReadOnly(self uintptr, iterable uintptr)
	//c0:slot 16
	DataPackageSetText(self uintptr, ht uintptr)
	//c0:slot 6
	DataRequestGetData(self uintptr, pkg unsafe.Pointer) uintptr
	//c0:slot 6
	DataRequestedGetRequest(self uintptr, request unsafe.Pointer) uintptr
	//c0:slot 6
	StorageFileGetFileFromPathAsync(self uintptr, hp uintptr, op unsafe.Pointer) uintptr
	//c0:slot 6
	UriFactoryCreateUri(self uintptr, hu uintptr, uri unsafe.Pointer) uintptr
}
