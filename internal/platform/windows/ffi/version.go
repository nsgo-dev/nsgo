//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// The functions of version.dll reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:c
type versionCalls interface {
	//c0:fn procGetFileVersionInfoSizeW.Addr()
	GetFileVersionInfoSizeW(file *uint16, a1 uintptr) uintptr
	//c0:fn procGetFileVersionInfoW.Addr()
	GetFileVersionInfoW(file *uint16, a1 uintptr, size uintptr, data *byte) uintptr
	//c0:fn procVerQueryValueW.Addr()
	VerQueryValueW(data *byte, a1 *uint16, block *unsafe.Pointer, n *uint32) uintptr
}
