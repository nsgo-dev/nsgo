//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// The functions of shlwapi.dll reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:c
type shlwapiCalls interface {
	//c0:fn procAssocQueryStringW.Addr()
	AssocQueryStringW(a0 uintptr, assocShellExtension uintptr, a2 *uint16, a3 *uint16, class *uint16, n *uint32) uintptr
	//c0:fn ProcSHCreateMemStream.Addr()
	SHCreateMemStream(data unsafe.Pointer, a1 uintptr) uintptr
	//c0:fn procSHCreateStreamOnFileEx.Addr()
	SHCreateStreamOnFileEx(a0 *uint16, readShared uintptr, normalFile uintptr, a3 uintptr, a4 uintptr, stream unsafe.Pointer) uintptr
}
