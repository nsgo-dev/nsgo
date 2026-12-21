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
	RoActivateInstance(activatableClassId uintptr, instance unsafe.Pointer) uintptr
	//c0:fn ProcRoGetActivationFactory.Addr()
	RoGetActivationFactory(activatableClassId uintptr, iid unsafe.Pointer, factory unsafe.Pointer) uintptr
	//c0:fn ProcRoInitialize.Addr()
	RoInitialize(initType uintptr) uintptr
	//c0:fn procRoUninitialize.Addr()
	RoUninitialize()
}

// Leaves: allocating and freeing memory and strings releases no object.
//
//c0:c noreenter
type combaseStrings interface {
	//c0:fn ProcWindowsCreateString.Addr()
	WindowsCreateString(sourceString *uint16, length uintptr, stringArg *uintptr)
	//c0:fn ProcWindowsDeleteString.Addr()
	WindowsDeleteString(stringArg uintptr)
	//c0:fn procWindowsGetStringRawBuffer.Addr()
	WindowsGetStringRawBuffer(stringArg uintptr, length *uint32) uintptr
}
