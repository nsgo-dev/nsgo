//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// Leaves: locking a file's range runs no application code on the calling
// thread; a wait blocks it, which a frame on the stack survives. Their last
// error is returned after their result.
//
//c0:c noreenter errno
type kernel32Locks interface {
	//c0:fn procLockFileEx.Addr()
	LockFileEx(file uintptr, flags uintptr, reserved uintptr, low uintptr, high uintptr, overlapped unsafe.Pointer) uintptr
	//c0:fn procUnlockFileEx.Addr()
	UnlockFileEx(file uintptr, reserved uintptr, low uintptr, high uintptr, overlapped unsafe.Pointer) uintptr
}
