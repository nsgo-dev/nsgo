//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// The COM methods of webwindow.go reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:com
type webwindowMethods interface {
	//c0:slot 44
	WebAddNewWindowRequested(self uintptr, handler uintptr, token unsafe.Pointer) uintptr
	//c0:slot 6
	WindowArgsPutHandled(self uintptr, handled uintptr)
}
