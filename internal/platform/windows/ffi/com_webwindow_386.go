//go:build windows

package ffi

import (
	"unsafe"
)

func WebAddNewWindowRequested(self uintptr, h uintptr, token unsafe.Pointer) uintptr {
	return comCall(self, 44, h, uintptr(token))
}

func WindowArgsPutHandled(self uintptr, a0 uintptr) {
	comCall(self, 6, a0)
}
