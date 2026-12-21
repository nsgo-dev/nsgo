//go:build windows

package ffi

import (
	"unsafe"
)

func FontFaceGetMetrics(self uintptr, fontFaceMetrics unsafe.Pointer) {
	comCall(self, 8, uintptr(fontFaceMetrics))
}
