//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// The COM methods of frontmost_identity.go reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:com
type frontmostIdentityMethods interface {
	//c0:slot 5
	PropertyStoreGetValue(self uintptr, pkeyAppUserModelID unsafe.Pointer, value unsafe.Pointer) uintptr
	//c0:slot 5
	ShellItemGetDisplayName(self uintptr, a0 uintptr, display **uint16) uintptr
}
