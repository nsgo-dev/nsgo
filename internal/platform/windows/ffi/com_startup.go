//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// The COM methods of startup.go reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:com
type startupMethods interface {
	//c0:slot 7
	StartupDisable(self uintptr) uintptr
	//c0:slot 7
	StartupGetAsync(self uintptr, taskId uintptr, operation unsafe.Pointer) uintptr
	//c0:slot 6
	StartupRequestEnable(self uintptr, fEnable unsafe.Pointer) uintptr
	//c0:slot 8
	StartupState(self uintptr, value *int32) uintptr
}

// App activation's getters reenter as WinRT's do.
//
//c0:com
type activationMethods interface {
	//c0:slot 7
	AppInstanceStaticsGetActivatedEventArgs(self uintptr, result unsafe.Pointer) uintptr
	//c0:slot 6
	ActivatedEventArgsKind(self uintptr, value unsafe.Pointer) uintptr
}
