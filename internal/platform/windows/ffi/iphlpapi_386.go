//go:build windows

package ffi

import "unsafe"

func CancelMibChangeNotify2(notificationHandle uintptr) uintptr {
	r, _, _ := procCancelMibChangeNotify2.Call(notificationHandle)
	return r
}

func NotifyIpInterfaceChange(family uintptr, callback uintptr, callerContext uintptr, initialNotification uintptr, notificationHandle unsafe.Pointer) uintptr {
	r, _, _ := procNotifyIpInterfaceChange.Call(family, callback, callerContext, initialNotification, uintptr(notificationHandle))
	return r
}
