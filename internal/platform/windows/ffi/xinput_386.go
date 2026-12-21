//go:build windows

package ffi

import (
	"unsafe"
)

func XInputGetState(dwUserIndex uintptr, pState unsafe.Pointer) uintptr {
	r, _, _ := procXInputGetState.Call(dwUserIndex, uintptr(pState))
	return r
}

func XInputGetCapabilities(dwUserIndex uintptr, dwFlags uintptr, pCapabilities unsafe.Pointer) uintptr {
	r, _, _ := procXInputGetCapabilities.Call(dwUserIndex, dwFlags, uintptr(pCapabilities))
	return r
}

func XInputSetState(dwUserIndex uintptr, pVibration unsafe.Pointer) uintptr {
	r, _, _ := procXInputSetState.Call(dwUserIndex, uintptr(pVibration))
	return r
}
