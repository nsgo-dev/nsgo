//go:build windows

package ffi

import (
	"unsafe"
)

func RoActivateInstance(activatableClassId uintptr, instance unsafe.Pointer) uintptr {
	r, _, _ := procRoActivateInstance.Call(activatableClassId, uintptr(instance))
	return r
}

func RoGetActivationFactory(activatableClassId uintptr, iid unsafe.Pointer, factory unsafe.Pointer) uintptr {
	r, _, _ := ProcRoGetActivationFactory.Call(activatableClassId, uintptr(iid), uintptr(factory))
	return r
}

func RoInitialize(initType uintptr) uintptr {
	r, _, _ := ProcRoInitialize.Call(initType)
	return r
}

func RoUninitialize() {
	procRoUninitialize.Call()
}

func WindowsCreateString(sourceString *uint16, length uintptr, stringArg *uintptr) {
	ProcWindowsCreateString.Call(uintptr(unsafe.Pointer(sourceString)), length, uintptr(unsafe.Pointer(stringArg)))
}

func WindowsDeleteString(stringArg uintptr) {
	ProcWindowsDeleteString.Call(stringArg)
}

func WindowsGetStringRawBuffer(stringArg uintptr, length *uint32) uintptr {
	r, _, _ := procWindowsGetStringRawBuffer.Call(stringArg, uintptr(unsafe.Pointer(length)))
	return r
}
