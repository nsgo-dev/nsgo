//go:build windows

package ffi

import "unsafe"

func CancelMibChangeNotify2(handle uintptr) uintptr {
	r, _, _ := procCancelMibChangeNotify2.Call(handle)
	return r
}

func NotifyIpInterfaceChange(family uintptr, callback uintptr, context uintptr, initial uintptr, handle unsafe.Pointer) uintptr {
	r, _, _ := procNotifyIpInterfaceChange.Call(family, callback, context, initial, uintptr(handle))
	return r
}
