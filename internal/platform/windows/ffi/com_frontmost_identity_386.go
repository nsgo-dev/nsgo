//go:build windows

package ffi

import (
	"unsafe"
)

func PropertyStoreGetValue(self uintptr, key unsafe.Pointer, pv unsafe.Pointer) uintptr {
	return comCall(self, 5, uintptr(key), uintptr(pv))
}

func ShellItemGetDisplayName(self uintptr, sigdnName uintptr, ppszName **uint16) uintptr {
	return comCall(self, 5, sigdnName, uintptr(unsafe.Pointer(ppszName)))
}
