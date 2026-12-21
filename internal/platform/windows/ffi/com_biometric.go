//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// The COM methods of biometric.go reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:com
type biometricMethods interface {
	//c0:slot 9
	UCVAsyncCancel(self uintptr)
	//c0:slot 10
	UCVAsyncClose(self uintptr)
	//c0:slot 6
	UCVCheckAvailabilityAsync(self uintptr, result unsafe.Pointer) uintptr
	//c0:slot 6
	UCVInteropRequestVerificationForWindowAsync(self uintptr, appWindow uintptr, message uintptr, riid unsafe.Pointer, asyncOperation unsafe.Pointer) uintptr
}
