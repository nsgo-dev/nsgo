//go:build windows

package ffi

import (
	"unsafe"
)

func Env8GetProcessInfos(self uintptr, value unsafe.Pointer) uintptr {
	return comCall(self, 18, uintptr(value))
}

func ProcessInfoGetKind(self uintptr, kind *int32) {
	comCall(self, 4, uintptr(unsafe.Pointer(kind)))
}

func ProcessInfoGetProcessID(self uintptr, value *int32) {
	comCall(self, 3, uintptr(unsafe.Pointer(value)))
}

func ProcessInfosGetCount(self uintptr, value *uint32) {
	comCall(self, 3, uintptr(unsafe.Pointer(value)))
}

func ProcessInfosGetValueAt(self uintptr, index uintptr, value unsafe.Pointer) uintptr {
	return comCall(self, 4, index, uintptr(value))
}
