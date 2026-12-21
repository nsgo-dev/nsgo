//go:build windows

package ffi

import (
	"unsafe"
)

func BitmapMap(self uintptr, options uintptr, mappedRect unsafe.Pointer) uintptr {
	return comCall(self, 14, options, uintptr(mappedRect))
}

func BitmapUnmap(self uintptr) {
	comCall(self, 15)
}
