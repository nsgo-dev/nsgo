//go:build windows && (amd64 || arm64)

package ffi

import "unsafe"

// The functions of iphlpapi.dll reenter: canceling a notification waits
// for its callbacks, which run on threads of their own.
//
//c0:c
type iphlpapiCalls interface {
	//c0:fn procCancelMibChangeNotify2.Addr()
	CancelMibChangeNotify2(notificationHandle uintptr) uintptr
	//c0:fn procNotifyIpInterfaceChange.Addr()
	NotifyIpInterfaceChange(family uintptr, callback uintptr, callerContext uintptr, initialNotification uintptr, notificationHandle unsafe.Pointer) uintptr
}
