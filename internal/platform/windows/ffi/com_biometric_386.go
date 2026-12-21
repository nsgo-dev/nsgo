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

func UCVCheckAvailabilityAsync(self uintptr, op unsafe.Pointer) uintptr {
	return comCall(self, 6, uintptr(op))
}

func UCVInteropRequestVerificationForWindowAsync(self uintptr, owner uintptr, msg uintptr, iidUCVVerificationOp unsafe.Pointer, op unsafe.Pointer) uintptr {
	return comCall(self, 6, owner, msg, uintptr(iidUCVVerificationOp), uintptr(op))
}
