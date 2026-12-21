//go:build windows

package ffi

import (
	"unsafe"
)

func DCompositionCreateDevice2(a0 uintptr, iidDCompDesktopDevice unsafe.Pointer, device unsafe.Pointer) uintptr {
	r, _, _ := ProcDCompositionCreateDevice2.Call(a0, uintptr(iidDCompDesktopDevice), uintptr(device))
	return r
}
