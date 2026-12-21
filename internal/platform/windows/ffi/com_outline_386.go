//go:build windows

package ffi

import (
	"unsafe"
)

func FontFaceGetMetrics(self uintptr, fm unsafe.Pointer) {
	comCall(self, 8, uintptr(fm))
}
