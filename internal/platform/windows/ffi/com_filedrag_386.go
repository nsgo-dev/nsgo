//go:build windows

package ffi

import (
	"unsafe"
)

func ShellItemArrayBindToHandler(self uintptr, pbc uintptr, bhid unsafe.Pointer, riid unsafe.Pointer, ppvOut unsafe.Pointer) uintptr {
	return comCall(self, 3, pbc, uintptr(bhid), uintptr(riid), uintptr(ppvOut))
}
