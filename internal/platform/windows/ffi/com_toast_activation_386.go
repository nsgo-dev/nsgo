//go:build windows

package ffi

import (
	"unsafe"
)

func PersistFileLoad(self uintptr, pszFileName *uint16, dwMode uintptr) uintptr {
	return comCall(self, 5, uintptr(unsafe.Pointer(pszFileName)), dwMode)
}

func PersistFileSave(self uintptr, pszFileName *uint16, fRemember uintptr) uintptr {
	return comCall(self, 6, uintptr(unsafe.Pointer(pszFileName)), fRemember)
}

func PropertyStoreCommit(self uintptr) uintptr {
	return comCall(self, 7)
}

func PropertyStoreSetValue(self uintptr, key unsafe.Pointer, propvar unsafe.Pointer) uintptr {
	return comCall(self, 6, uintptr(key), uintptr(propvar))
}
