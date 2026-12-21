//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// The functions of uiautomationcore.dll reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:c
type uiautomationcoreCalls interface {
	//c0:fn ProcUiaClientsAreListening.Addr()
	UiaClientsAreListening() uintptr
	//c0:fn ProcUiaDisconnectProvider.Addr()
	UiaDisconnectProvider(simple unsafe.Pointer)
	//c0:fn procUiaHostProviderFromHwnd.Addr()
	UiaHostProviderFromHwnd(hwnd uintptr, out *uintptr) uintptr
	//c0:fn procUiaRaiseAutomationEvent.Addr()
	UiaRaiseAutomationEvent(simple unsafe.Pointer, eventFocusChanged uintptr)
	// was and now are VARIANTs by value, which amd64 and arm64 pass as
	// pointers to copies the callee may change.
	//
	//c0:fn procUiaRaiseAutomationPropertyChangedEvent.Addr()
	UiaRaiseAutomationPropertyChangedEvent(provider uintptr, property int32, was unsafe.Pointer, now unsafe.Pointer)
	//c0:fn ProcUiaRaiseNotificationEvent.Addr()
	UiaRaiseNotificationEvent(simple unsafe.Pointer, kindItemCompleted uintptr, processingAll uintptr, msg uintptr, activity uintptr)
	//c0:fn procUiaRaiseStructureChangedEvent.Addr()
	UiaRaiseStructureChangedEvent(simple unsafe.Pointer, structureInvalidated uintptr, id *int32, a3 uintptr)
	//c0:fn ProcUiaReturnRawElementProvider.Addr()
	UiaReturnRawElementProvider(hwnd uintptr, wParam uintptr, lParam uintptr, simple unsafe.Pointer) uintptr
}
