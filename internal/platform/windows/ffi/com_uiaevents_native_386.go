//go:build windows

package ffi

import (
	"unsafe"
)

func UIAAddNotificationEventHandler(self uintptr, root uintptr, treeScopeSubtree uintptr, a2 uintptr, handler unsafe.Pointer) uintptr {
	return comCall(self, 68, root, treeScopeSubtree, a2, uintptr(handler))
}

func UIAAddPropertyChangedEventHandlerNativeArr(self uintptr, root uintptr, treeScopeSubtree uintptr, a2 uintptr, handler unsafe.Pointer, properties *int32, a5 uintptr) uintptr {
	return comCall(self, 34, root, treeScopeSubtree, a2, uintptr(handler), uintptr(unsafe.Pointer(properties)), a5)
}

func UIACreateTrueCondition(self uintptr, condition unsafe.Pointer) uintptr {
	return comCall(self, 21, uintptr(condition))
}

func UIAElementFindAll(self uintptr, treeScopeDescendants uintptr, condition uintptr, all unsafe.Pointer) uintptr {
	return comCall(self, 6, treeScopeDescendants, condition, uintptr(all))
}

func UIAElementFromHandle(self uintptr, hwnd uintptr, root unsafe.Pointer) uintptr {
	return comCall(self, 6, hwnd, uintptr(root))
}

func UIAGetRootElement(self uintptr, target unsafe.Pointer) uintptr {
	return comCall(self, 5, uintptr(target))
}

func UIARemoveAllEventHandlers(self uintptr) {
	comCall(self, 41)
}
