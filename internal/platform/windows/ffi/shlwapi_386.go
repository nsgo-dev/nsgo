//go:build windows

package ffi

import (
	"unsafe"
)

func AssocQueryStringW(a0 uintptr, assocShellExtension uintptr, a2 *uint16, a3 *uint16, class *uint16, n *uint32) uintptr {
	r, _, _ := procAssocQueryStringW.Call(a0, assocShellExtension, uintptr(unsafe.Pointer(a2)), uintptr(unsafe.Pointer(a3)), uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(n)))
	return r
}

func SHCreateMemStream(data unsafe.Pointer, a1 uintptr) uintptr {
	r, _, _ := ProcSHCreateMemStream.Call(uintptr(data), a1)
	return r
}

func SHCreateStreamOnFileEx(a0 *uint16, readShared uintptr, normalFile uintptr, a3 uintptr, a4 uintptr, stream unsafe.Pointer) uintptr {
	r, _, _ := procSHCreateStreamOnFileEx.Call(uintptr(unsafe.Pointer(a0)), readShared, normalFile, a3, a4, uintptr(stream))
	return r
}
