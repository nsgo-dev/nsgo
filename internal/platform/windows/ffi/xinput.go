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
	XInputGetState(dwUserIndex uintptr, pState unsafe.Pointer) uintptr
	//c0:fn procXInputGetCapabilities.Addr()
	XInputGetCapabilities(dwUserIndex uintptr, dwFlags uintptr, pCapabilities unsafe.Pointer) uintptr
	//c0:fn procXInputSetState.Addr()
	XInputSetState(dwUserIndex uintptr, pVibration unsafe.Pointer) uintptr
}
