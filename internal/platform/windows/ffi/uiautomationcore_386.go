//go:build windows

package ffi

import (
	"unsafe"
)

func UiaClientsAreListening() uintptr {
	r, _, _ := ProcUiaClientsAreListening.Call()
	return r
}

func UiaDisconnectProvider(simple unsafe.Pointer) {
	ProcUiaDisconnectProvider.Call(uintptr(simple))
}

func UiaHostProviderFromHwnd(hwnd uintptr, out *uintptr) uintptr {
	r, _, _ := procUiaHostProviderFromHwnd.Call(hwnd, uintptr(unsafe.Pointer(out)))
	return r
}

func UiaRaiseAutomationEvent(simple unsafe.Pointer, eventFocusChanged uintptr) {
	procUiaRaiseAutomationEvent.Call(uintptr(simple), eventFocusChanged)
}

// UiaRaiseAutomationPropertyChangedEvent pushes the VARIANTs was and now
// point to, four words each, as 386 passes them by value.
func UiaRaiseAutomationPropertyChangedEvent(provider uintptr, property int32, was unsafe.Pointer, now unsafe.Pointer) {
	a, b := (*[4]uintptr)(was), (*[4]uintptr)(now)
	procUiaRaiseAutomationPropertyChangedEvent.Call(provider, uintptr(property), a[0], a[1], a[2], a[3], b[0], b[1], b[2], b[3])
}

func UiaRaiseNotificationEvent(simple unsafe.Pointer, kindItemCompleted uintptr, processingAll uintptr, msg uintptr, activity uintptr) {
	ProcUiaRaiseNotificationEvent.Call(uintptr(simple), kindItemCompleted, processingAll, msg, activity)
}

func UiaRaiseStructureChangedEvent(simple unsafe.Pointer, structureInvalidated uintptr, id *int32, a3 uintptr) {
	procUiaRaiseStructureChangedEvent.Call(uintptr(simple), structureInvalidated, uintptr(unsafe.Pointer(id)), a3)
}

func UiaReturnRawElementProvider(hwnd uintptr, wParam uintptr, lParam uintptr, simple unsafe.Pointer) uintptr {
	r, _, _ := ProcUiaReturnRawElementProvider.Call(hwnd, wParam, lParam, uintptr(simple))
	return r
}
