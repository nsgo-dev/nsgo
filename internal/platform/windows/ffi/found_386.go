//go:build windows

package ffi

import (
	"syscall"
	"unsafe"
)

func CallExceptionFilter(fn uintptr, pointers unsafe.Pointer) uintptr {
	r, _, _ := syscall.SyscallN(fn, uintptr(pointers))
	return r
}

func SetPreferredAppMode(fn uintptr, mode uintptr) uintptr {
	r, _, _ := syscall.SyscallN(fn, mode)
	return r
}

func FlushMenuThemes(fn uintptr) {
	syscall.SyscallN(fn)
}
