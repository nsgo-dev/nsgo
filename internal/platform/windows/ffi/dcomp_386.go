//go:build windows

package ffi

import (
	"unsafe"
)

func DCompositionCreateDevice2(renderingDevice uintptr, iid unsafe.Pointer, dcompositionDevice unsafe.Pointer) uintptr {
	r, _, _ := ProcDCompositionCreateDevice2.Call(renderingDevice, uintptr(iid), uintptr(dcompositionDevice))
	return r
}
