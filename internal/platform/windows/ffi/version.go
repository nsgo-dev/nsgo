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
	GetFileVersionInfoSizeW(lptstrFilename *uint16, lpdwHandle uintptr) uintptr
	//c0:fn procGetFileVersionInfoW.Addr()
	GetFileVersionInfoW(lptstrFilename *uint16, dwHandle uintptr, dwLen uintptr, lpData *byte) uintptr
	//c0:fn procVerQueryValueW.Addr()
	VerQueryValueW(pBlock *byte, lpSubBlock *uint16, lplpBuffer *unsafe.Pointer, puLen *uint32) uintptr
}
