//go:build windows

package ffi

import (
	"syscall"
	"unsafe"
)

func LockFileEx(file uintptr, flags uintptr, reserved uintptr, low uintptr, high uintptr, overlapped unsafe.Pointer) (uintptr, uintptr) {
	r, _, err := procLockFileEx.Call(file, flags, reserved, low, high, uintptr(overlapped))
	return r, uintptr(err.(syscall.Errno))
}

func UnlockFileEx(file uintptr, reserved uintptr, low uintptr, high uintptr, overlapped unsafe.Pointer) (uintptr, uintptr) {
	r, _, err := procUnlockFileEx.Call(file, reserved, low, high, uintptr(overlapped))
	return r, uintptr(err.(syscall.Errno))
}
