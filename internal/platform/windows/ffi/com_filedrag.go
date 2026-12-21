//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// The COM methods of filedrag.go reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:com
type filedragMethods interface {
	//c0:slot 3
	ShellItemArrayBindToHandler(self uintptr, pbc uintptr, bhid unsafe.Pointer, riid unsafe.Pointer, ppvOut unsafe.Pointer) uintptr
}
