//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// The functions of dwrite.dll reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:c
type dwriteCalls interface {
	//c0:fn procDWriteCreateFactory.Addr()
	DWriteCreateFactory(factoryType uintptr, iid unsafe.Pointer, factory unsafe.Pointer) uintptr
}
