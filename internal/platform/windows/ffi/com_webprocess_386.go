//go:build windows

package ffi

import (
	"unsafe"
)

func Env8GetProcessInfos(self uintptr, infos unsafe.Pointer) uintptr {
	return comCall(self, 18, uintptr(infos))
}

func ProcessInfoGetKind(self uintptr, kind *int32) {
	comCall(self, 4, uintptr(unsafe.Pointer(kind)))
}

func ProcessInfoGetProcessID(self uintptr, pid *int32) {
	comCall(self, 3, uintptr(unsafe.Pointer(pid)))
}

func ProcessInfosGetCount(self uintptr, count *uint32) {
	comCall(self, 3, uintptr(unsafe.Pointer(count)))
}

func ProcessInfosGetValueAt(self uintptr, i uintptr, info unsafe.Pointer) uintptr {
	return comCall(self, 4, i, uintptr(info))
}
