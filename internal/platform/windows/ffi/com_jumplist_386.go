//go:build windows

package ffi

import (
	"unsafe"
)

func ApplicationDestinationsRemoveAll(self uintptr) {
	comCall(self, 5)
}

func ApplicationDestinationsSetAppID(self uintptr, pszAppID *uint16) uintptr {
	return comCall(self, 3, uintptr(unsafe.Pointer(pszAppID)))
}

func DestinationListAbortList(self uintptr) {
	comCall(self, 11)
}

func DestinationListAddUserTasks(self uintptr, poa uintptr) uintptr {
	return comCall(self, 7, poa)
}

func DestinationListAppendKnownCategory(self uintptr, category uintptr) {
	comCall(self, 6, category)
}

func DestinationListBeginList(self uintptr, pcMinSlots *uint32, riid unsafe.Pointer, ppv unsafe.Pointer) uintptr {
	return comCall(self, 4, uintptr(unsafe.Pointer(pcMinSlots)), uintptr(riid), uintptr(ppv))
}

func DestinationListCommitList(self uintptr) uintptr {
	return comCall(self, 8)
}

func DestinationListDeleteList(self uintptr, pszAppID *uint16) {
	comCall(self, 10, uintptr(unsafe.Pointer(pszAppID)))
}

func DestinationListSetAppID(self uintptr, pszAppID *uint16) uintptr {
	return comCall(self, 3, uintptr(unsafe.Pointer(pszAppID)))
}

func ObjectCollectionAddObject(self uintptr, punk uintptr) {
	comCall(self, 5, punk)
}

func ShellLinkSetArguments(self uintptr, pszArgs *uint16) uintptr {
	return comCall(self, 11, uintptr(unsafe.Pointer(pszArgs)))
}

func ShellLinkSetIconLocation(self uintptr, pszIconPath *uint16, iIcon uintptr) uintptr {
	return comCall(self, 17, uintptr(unsafe.Pointer(pszIconPath)), iIcon)
}

func ShellLinkSetPath(self uintptr, pszFile *uint16) uintptr {
	return comCall(self, 20, uintptr(unsafe.Pointer(pszFile)))
}
