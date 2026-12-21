//go:build windows

package ffi

import (
	"unsafe"
)

func DataGetData(self uintptr, f unsafe.Pointer, m unsafe.Pointer) uintptr {
	return comCall(self, 3, uintptr(f), uintptr(m))
}

func DataQueryGetData(self uintptr, f unsafe.Pointer) uintptr {
	return comCall(self, 5, uintptr(f))
}
