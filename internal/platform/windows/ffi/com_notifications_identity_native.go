//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// The COM methods of notifications_identity_native.go reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:com
type notificationsIdentityNativeMethods interface {
	//c0:slot 9
	Toast2GetGroup(self uintptr, value *uintptr) uintptr
	//c0:slot 7
	Toast2GetTag(self uintptr, value *uintptr) uintptr
	//c0:slot 6
	ToastGetContent(self uintptr, value unsafe.Pointer) uintptr
	//c0:slot 7
	ToastHistory2GetHistoryID(self uintptr, applicationId uintptr, result unsafe.Pointer) uintptr
	//c0:slot 12
	ToastHistoryClearID(self uintptr, applicationId uintptr)
	//c0:slot 6
	XmlSerializerGetXml(self uintptr, outerXml *uintptr) uintptr
}
