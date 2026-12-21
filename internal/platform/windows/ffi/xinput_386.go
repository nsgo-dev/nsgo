//go:build windows

package ffi

import (
	"unsafe"
)

func XInputGetState(user uintptr, state unsafe.Pointer) uintptr {
	r, _, _ := procXInputGetState.Call(user, uintptr(state))
	return r
}

func XInputGetCapabilities(user uintptr, flags uintptr, caps unsafe.Pointer) uintptr {
	r, _, _ := procXInputGetCapabilities.Call(user, flags, uintptr(caps))
	return r
}

func XInputSetState(user uintptr, vibration unsafe.Pointer) uintptr {
	r, _, _ := procXInputSetState.Call(user, uintptr(vibration))
	return r
}
