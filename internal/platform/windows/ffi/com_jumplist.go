//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// The COM methods of jumplist.go reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:com
type jumplistMethods interface {
	//c0:slot 5
	ApplicationDestinationsRemoveAll(self uintptr)
	//c0:slot 3
	ApplicationDestinationsSetAppID(self uintptr, a0 *uint16) uintptr
	//c0:slot 11
	DestinationListAbortList(self uintptr)
	//c0:slot 7
	DestinationListAddUserTasks(self uintptr, collection uintptr) uintptr
	//c0:slot 6
	DestinationListAppendKnownCategory(self uintptr, knownCategoryRecent uintptr)
	//c0:slot 4
	DestinationListBeginList(self uintptr, slots *uint32, iidObjectArray unsafe.Pointer, removed unsafe.Pointer) uintptr
	//c0:slot 8
	DestinationListCommitList(self uintptr) uintptr
	//c0:slot 10
	DestinationListDeleteList(self uintptr, appID *uint16)
	//c0:slot 3
	DestinationListSetAppID(self uintptr, appID *uint16) uintptr
	//c0:slot 5
	ObjectCollectionAddObject(self uintptr, link uintptr)
	//c0:slot 11
	ShellLinkSetArguments(self uintptr, args *uint16) uintptr
	//c0:slot 17
	ShellLinkSetIconLocation(self uintptr, path *uint16, a1 uintptr) uintptr
	//c0:slot 20
	ShellLinkSetPath(self uintptr, path *uint16) uintptr
}
