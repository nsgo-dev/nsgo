//go:build windows

package ffi

import (
	"unsafe"
)

func UCVAsyncCancel(self uintptr) {
	comCall(self, 9)
}

func UCVAsyncClose(self uintptr) {
	comCall(self, 10)
}

func UCVCheckAvailabilityAsync(self uintptr, result unsafe.Pointer) uintptr {
	return comCall(self, 6, uintptr(result))
}

func UCVInteropRequestVerificationForWindowAsync(self uintptr, appWindow uintptr, message uintptr, riid unsafe.Pointer, asyncOperation unsafe.Pointer) uintptr {
	return comCall(self, 6, appWindow, message, uintptr(riid), uintptr(asyncOperation))
}
