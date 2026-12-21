//go:build windows

package ffi

import (
	"unsafe"
)

func UiaClientsAreListening() uintptr {
	r, _, _ := ProcUiaClientsAreListening.Call()
	return r
}

func UiaDisconnectProvider(pProvider unsafe.Pointer) {
	ProcUiaDisconnectProvider.Call(uintptr(pProvider))
}

func UiaHostProviderFromHwnd(hwnd uintptr, ppProvider *uintptr) uintptr {
	r, _, _ := procUiaHostProviderFromHwnd.Call(hwnd, uintptr(unsafe.Pointer(ppProvider)))
	return r
}

func UiaRaiseAutomationEvent(pProvider unsafe.Pointer, id uintptr) {
	procUiaRaiseAutomationEvent.Call(uintptr(pProvider), id)
}

// UiaRaiseAutomationPropertyChangedEvent pushes the VARIANTs was and now
// point to, four words each, as 386 passes them by value.
func UiaRaiseAutomationPropertyChangedEvent(pProvider uintptr, id int32, oldValue unsafe.Pointer, newValue unsafe.Pointer) {
	a, b := (*[4]uintptr)(oldValue), (*[4]uintptr)(newValue)
	procUiaRaiseAutomationPropertyChangedEvent.Call(pProvider, uintptr(id), a[0], a[1], a[2], a[3], b[0], b[1], b[2], b[3])
}

func UiaRaiseNotificationEvent(provider unsafe.Pointer, notificationKind uintptr, notificationProcessing uintptr, displayString uintptr, activityId uintptr) {
	ProcUiaRaiseNotificationEvent.Call(uintptr(provider), notificationKind, notificationProcessing, displayString, activityId)
}

func UiaRaiseStructureChangedEvent(pProvider unsafe.Pointer, structureChangeType uintptr, pRuntimeId *int32, cRuntimeIdLen uintptr) {
	procUiaRaiseStructureChangedEvent.Call(uintptr(pProvider), structureChangeType, uintptr(unsafe.Pointer(pRuntimeId)), cRuntimeIdLen)
}

func UiaReturnRawElementProvider(hwnd uintptr, wParam uintptr, lParam uintptr, el unsafe.Pointer) uintptr {
	r, _, _ := ProcUiaReturnRawElementProvider.Call(hwnd, wParam, lParam, uintptr(el))
	return r
}
