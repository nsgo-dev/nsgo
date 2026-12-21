//go:build windows

package ffi

import (
	"unsafe"
)

func AssocQueryStringW(flags uintptr, str uintptr, pszAssoc *uint16, pszExtra *uint16, pszOut *uint16, pcchOut *uint32) uintptr {
	r, _, _ := procAssocQueryStringW.Call(flags, str, uintptr(unsafe.Pointer(pszAssoc)), uintptr(unsafe.Pointer(pszExtra)), uintptr(unsafe.Pointer(pszOut)), uintptr(unsafe.Pointer(pcchOut)))
	return r
}

func SHCreateMemStream(pInit unsafe.Pointer, cbInit uintptr) uintptr {
	r, _, _ := ProcSHCreateMemStream.Call(uintptr(pInit), cbInit)
	return r
}

func SHCreateStreamOnFileEx(pszFile *uint16, grfMode uintptr, dwAttributes uintptr, fCreate uintptr, pstmTemplate uintptr, ppstm unsafe.Pointer) uintptr {
	r, _, _ := procSHCreateStreamOnFileEx.Call(uintptr(unsafe.Pointer(pszFile)), grfMode, dwAttributes, fCreate, pstmTemplate, uintptr(ppstm))
	return r
}
