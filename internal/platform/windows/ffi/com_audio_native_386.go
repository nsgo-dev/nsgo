//go:build windows

package ffi

import (
	"unsafe"
)

func GetRate(self uintptr, rate *float32) {
	comCall(self, 27, uintptr(unsafe.Pointer(rate)))
}

func GetVolume(self uintptr, volume *float32) {
	comCall(self, 13, uintptr(unsafe.Pointer(volume)))
}
