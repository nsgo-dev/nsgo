//go:build windows

package ffi

import (
	"unsafe"
)

func WebAddNewWindowRequested(self uintptr, handler uintptr, token unsafe.Pointer) uintptr {
	return comCall(self, 44, handler, uintptr(token))
}

func WindowArgsPutHandled(self uintptr, handled uintptr) {
	comCall(self, 6, handled)
}
