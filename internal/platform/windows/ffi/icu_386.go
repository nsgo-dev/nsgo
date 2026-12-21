//go:build windows

package ffi

import (
	"unsafe"
)

func UcalGetTimeZoneIDForWindowsID(in *uint16, a1 uintptr, regionPtr uintptr, out *uint16, a4 uintptr, status *int32) uintptr {
	r, _, _ := ProcUcalGetTimeZoneIDForWindowsID.Call(uintptr(unsafe.Pointer(in)), a1, regionPtr, uintptr(unsafe.Pointer(out)), a4, uintptr(unsafe.Pointer(status)))
	return r
}
