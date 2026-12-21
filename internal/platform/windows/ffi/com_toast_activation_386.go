//go:build windows

package ffi

import (
	"unsafe"
)

func PersistFileLoad(self uintptr, file *uint16, stgmReadWrite uintptr) uintptr {
	return comCall(self, 5, uintptr(unsafe.Pointer(file)), stgmReadWrite)
}

func PersistFileSave(self uintptr, file *uint16, a1 uintptr) uintptr {
	return comCall(self, 6, uintptr(unsafe.Pointer(file)), a1)
}

func PropertyStoreCommit(self uintptr) uintptr {
	return comCall(self, 7)
}

func PropertyStoreSetValue(self uintptr, pkeyAppUserModelID unsafe.Pointer, appIDVariant unsafe.Pointer) uintptr {
	return comCall(self, 6, uintptr(pkeyAppUserModelID), uintptr(appIDVariant))
}
