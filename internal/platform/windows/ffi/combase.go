//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// The functions of combase.dll reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:c
type combaseCalls interface {
	//c0:fn procRoActivateInstance.Addr()
	RoActivateInstance(class uintptr, inspectable unsafe.Pointer) uintptr
	//c0:fn ProcRoGetActivationFactory.Addr()
	RoGetActivationFactory(h uintptr, iid unsafe.Pointer, f unsafe.Pointer) uintptr
	//c0:fn procRoInitialize.Addr()
	RoInitialize(multiThreaded uintptr) uintptr
	//c0:fn procRoUninitialize.Addr()
	RoUninitialize()
}

// Leaves: allocating and freeing memory and strings releases no object.
//
//c0:c noreenter
type combaseStrings interface {
	//c0:fn ProcWindowsCreateString.Addr()
	WindowsCreateString(u *uint16, a1 uintptr, h *uintptr)
	//c0:fn ProcWindowsDeleteString.Addr()
	WindowsDeleteString(h uintptr)
	//c0:fn procWindowsGetStringRawBuffer.Addr()
	WindowsGetStringRawBuffer(h uintptr, n *uint32) uintptr
}
