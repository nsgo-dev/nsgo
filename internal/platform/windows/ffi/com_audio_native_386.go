//go:build windows

package ffi

import (
	"unsafe"
)

func GetRate(self uintptr, pRatio *float32) {
	comCall(self, 27, uintptr(unsafe.Pointer(pRatio)))
}

func GetVolume(self uintptr, pVolume *float32) {
	comCall(self, 13, uintptr(unsafe.Pointer(pVolume)))
}
