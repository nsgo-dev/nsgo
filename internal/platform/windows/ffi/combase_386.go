//go:build windows

package ffi

import (
	"unsafe"
)

func RoActivateInstance(class uintptr, inspectable unsafe.Pointer) uintptr {
	r, _, _ := procRoActivateInstance.Call(class, uintptr(inspectable))
	return r
}

func RoGetActivationFactory(h uintptr, iid unsafe.Pointer, f unsafe.Pointer) uintptr {
	r, _, _ := ProcRoGetActivationFactory.Call(h, uintptr(iid), uintptr(f))
	return r
}

func RoInitialize(multiThreaded uintptr) uintptr {
	r, _, _ := ProcRoInitialize.Call(multiThreaded)
	return r
}

func RoUninitialize() {
	procRoUninitialize.Call()
}

func WindowsCreateString(u *uint16, a1 uintptr, h *uintptr) {
	ProcWindowsCreateString.Call(uintptr(unsafe.Pointer(u)), a1, uintptr(unsafe.Pointer(h)))
}

func WindowsDeleteString(h uintptr) {
	ProcWindowsDeleteString.Call(h)
}

func WindowsGetStringRawBuffer(h uintptr, n *uint32) uintptr {
	r, _, _ := procWindowsGetStringRawBuffer.Call(h, uintptr(unsafe.Pointer(n)))
	return r
}
