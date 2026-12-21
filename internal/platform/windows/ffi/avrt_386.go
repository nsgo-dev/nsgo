//go:build windows

package ffi

import (
	"unsafe"
)

func AvRevertMmThreadCharacteristics(avrtHandle uintptr) {
	ProcAvRevertMmThreadCharacteristics.Call(avrtHandle)
}

func AvSetMmThreadCharacteristicsW(taskName *uint16, taskIndex *uint32) uintptr {
	r, _, _ := ProcAvSetMmThreadCharacteristicsW.Call(uintptr(unsafe.Pointer(taskName)), uintptr(unsafe.Pointer(taskIndex)))
	return r
}
