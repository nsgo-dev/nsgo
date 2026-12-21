//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// The COM methods of toast_activation.go reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:com
type toastActivationMethods interface {
	//c0:slot 5
	PersistFileLoad(self uintptr, pszFileName *uint16, dwMode uintptr) uintptr
	//c0:slot 6
	PersistFileSave(self uintptr, pszFileName *uint16, fRemember uintptr) uintptr
	//c0:slot 7
	PropertyStoreCommit(self uintptr) uintptr
	//c0:slot 6
	PropertyStoreSetValue(self uintptr, key unsafe.Pointer, propvar unsafe.Pointer) uintptr
}
