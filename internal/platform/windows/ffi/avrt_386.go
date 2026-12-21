//go:build windows

package ffi

import (
	"unsafe"
)

func AvRevertMmThreadCharacteristics(mmcssHandle uintptr) {
	ProcAvRevertMmThreadCharacteristics.Call(mmcssHandle)
}

func AvSetMmThreadCharacteristicsW(a0 *uint16, taskIndex *uint32) uintptr {
	r, _, _ := ProcAvSetMmThreadCharacteristicsW.Call(uintptr(unsafe.Pointer(a0)), uintptr(unsafe.Pointer(taskIndex)))
	return r
}
