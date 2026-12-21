//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// Leaves: XInput reads and sets a controller's state and calls no one back.
//
//c0:c noreenter
type xinputLeaves interface {
	//c0:fn procXInputGetState.Addr()
	XInputGetState(user uintptr, state unsafe.Pointer) uintptr
	//c0:fn procXInputGetCapabilities.Addr()
	XInputGetCapabilities(user uintptr, flags uintptr, caps unsafe.Pointer) uintptr
	//c0:fn procXInputSetState.Addr()
	XInputSetState(user uintptr, vibration unsafe.Pointer) uintptr
}
