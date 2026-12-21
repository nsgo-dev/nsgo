//go:build windows

package ffi

import (
	"unsafe"
)

func WebGetBrowserProcessID(self uintptr, browser *uint32) {
	comCall(self, 37, uintptr(unsafe.Pointer(browser)))
}
