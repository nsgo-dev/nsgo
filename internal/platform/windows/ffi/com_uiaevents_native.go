//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// The COM methods of uiaevents_native.go reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:com
type uiaeventsNativeMethods interface {
	//c0:slot 68
	UIAAddNotificationEventHandler(self uintptr, element uintptr, scope uintptr, cacheRequest uintptr, handler unsafe.Pointer) uintptr
	//c0:slot 34
	UIAAddPropertyChangedEventHandlerNativeArr(self uintptr, element uintptr, scope uintptr, cacheRequest uintptr, handler unsafe.Pointer, propertyArray *int32, propertyCount uintptr) uintptr
	//c0:slot 21
	UIACreateTrueCondition(self uintptr, newCondition unsafe.Pointer) uintptr
	//c0:slot 6
	UIAElementFindAll(self uintptr, scope uintptr, condition uintptr, found unsafe.Pointer) uintptr
	//c0:slot 6
	UIAElementFromHandle(self uintptr, hwnd uintptr, element unsafe.Pointer) uintptr
	//c0:slot 5
	UIAGetRootElement(self uintptr, root unsafe.Pointer) uintptr
	//c0:slot 41
	UIARemoveAllEventHandlers(self uintptr)
}
