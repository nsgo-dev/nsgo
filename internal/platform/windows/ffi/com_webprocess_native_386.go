//go:build windows

package ffi

import (
	"unsafe"
)

func WebGetBrowserProcessID(self uintptr, value *uint32) {
	comCall(self, 37, uintptr(unsafe.Pointer(value)))
}
