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
	AssocQueryStringW(flags uintptr, str uintptr, pszAssoc *uint16, pszExtra *uint16, pszOut *uint16, pcchOut *uint32) uintptr
	//c0:fn ProcSHCreateMemStream.Addr()
	SHCreateMemStream(pInit unsafe.Pointer, cbInit uintptr) uintptr
	//c0:fn procSHCreateStreamOnFileEx.Addr()
	SHCreateStreamOnFileEx(pszFile *uint16, grfMode uintptr, dwAttributes uintptr, fCreate uintptr, pstmTemplate uintptr, ppstm unsafe.Pointer) uintptr
}
