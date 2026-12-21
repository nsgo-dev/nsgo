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
	DTMAddDataRequested(self uintptr, handler uintptr, token unsafe.Pointer) uintptr
	//c0:slot 3
	DTMInteropGetForWindow(self uintptr, appWindow uintptr, riid unsafe.Pointer, dataTransferManager unsafe.Pointer) uintptr
	//c0:slot 4
	DTMInteropShowShareUIForWindow(self uintptr, appWindow uintptr) uintptr
	//c0:slot 7
	DTMRemoveDataRequested(self uintptr, token uint64)
	//c0:slot 7
	DataPackage2SetWebLink(self uintptr, value uintptr)
	//c0:slot 7
	DataPackageGetProperties(self uintptr, value unsafe.Pointer) uintptr
	//c0:slot 7
	DataPackagePropsPutTitle(self uintptr, value uintptr)
	//c0:slot 22
	DataPackageSetStorageItemsReadOnly(self uintptr, value uintptr)
	//c0:slot 16
	DataPackageSetText(self uintptr, value uintptr)
	//c0:slot 6
	DataRequestGetData(self uintptr, pbData unsafe.Pointer) uintptr
	//c0:slot 6
	DataRequestedGetRequest(self uintptr, value unsafe.Pointer) uintptr
	//c0:slot 6
	StorageFileGetFileFromPathAsync(self uintptr, path uintptr, operation unsafe.Pointer) uintptr
	//c0:slot 6
	UriFactoryCreateUri(self uintptr, uri uintptr, instance unsafe.Pointer) uintptr
}
