//go:build windows

package ffi

import (
	"unsafe"
)

func ApplicationDestinationsRemoveAll(self uintptr) {
	comCall(self, 5)
}

func ApplicationDestinationsSetAppID(self uintptr, a0 *uint16) uintptr {
	return comCall(self, 3, uintptr(unsafe.Pointer(a0)))
}

func DestinationListAbortList(self uintptr) {
	comCall(self, 11)
}

func DestinationListAddUserTasks(self uintptr, collection uintptr) uintptr {
	return comCall(self, 7, collection)
}

func DestinationListAppendKnownCategory(self uintptr, knownCategoryRecent uintptr) {
	comCall(self, 6, knownCategoryRecent)
}

func DestinationListBeginList(self uintptr, slots *uint32, iidObjectArray unsafe.Pointer, removed unsafe.Pointer) uintptr {
	return comCall(self, 4, uintptr(unsafe.Pointer(slots)), uintptr(iidObjectArray), uintptr(removed))
}

func DestinationListCommitList(self uintptr) uintptr {
	return comCall(self, 8)
}

func DestinationListDeleteList(self uintptr, appID *uint16) {
	comCall(self, 10, uintptr(unsafe.Pointer(appID)))
}

func DestinationListSetAppID(self uintptr, appID *uint16) uintptr {
	return comCall(self, 3, uintptr(unsafe.Pointer(appID)))
}

func ObjectCollectionAddObject(self uintptr, link uintptr) {
	comCall(self, 5, link)
}

func ShellLinkSetArguments(self uintptr, args *uint16) uintptr {
	return comCall(self, 11, uintptr(unsafe.Pointer(args)))
}

func ShellLinkSetIconLocation(self uintptr, path *uint16, a1 uintptr) uintptr {
	return comCall(self, 17, uintptr(unsafe.Pointer(path)), a1)
}

func ShellLinkSetPath(self uintptr, path *uint16) uintptr {
	return comCall(self, 20, uintptr(unsafe.Pointer(path)))
}
