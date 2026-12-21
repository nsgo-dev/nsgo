//go:build windows

package ffi

import (
	"unsafe"
)

func UIAAddNotificationEventHandler(self uintptr, element uintptr, scope uintptr, cacheRequest uintptr, handler unsafe.Pointer) uintptr {
	return comCall(self, 68, element, scope, cacheRequest, uintptr(handler))
}

func UIAAddPropertyChangedEventHandlerNativeArr(self uintptr, element uintptr, scope uintptr, cacheRequest uintptr, handler unsafe.Pointer, propertyArray *int32, propertyCount uintptr) uintptr {
	return comCall(self, 34, element, scope, cacheRequest, uintptr(handler), uintptr(unsafe.Pointer(propertyArray)), propertyCount)
}

func UIACreateTrueCondition(self uintptr, newCondition unsafe.Pointer) uintptr {
	return comCall(self, 21, uintptr(newCondition))
}

func UIAElementFindAll(self uintptr, scope uintptr, condition uintptr, found unsafe.Pointer) uintptr {
	return comCall(self, 6, scope, condition, uintptr(found))
}

func UIAElementFromHandle(self uintptr, hwnd uintptr, element unsafe.Pointer) uintptr {
	return comCall(self, 6, hwnd, uintptr(element))
}

func UIAGetRootElement(self uintptr, root unsafe.Pointer) uintptr {
	return comCall(self, 5, uintptr(root))
}

func UIARemoveAllEventHandlers(self uintptr) {
	comCall(self, 41)
}
