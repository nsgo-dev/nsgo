//go:build windows

package ffi

import (
	"unsafe"
)

func BitmapMap(self uintptr, d2dMapRead uintptr, mapped unsafe.Pointer) uintptr {
	return comCall(self, 14, d2dMapRead, uintptr(mapped))
}

func BitmapUnmap(self uintptr) {
	comCall(self, 15)
}
