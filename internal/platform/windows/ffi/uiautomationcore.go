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
	UiaDisconnectProvider(pProvider unsafe.Pointer)
	//c0:fn procUiaHostProviderFromHwnd.Addr()
	UiaHostProviderFromHwnd(hwnd uintptr, ppProvider *uintptr) uintptr
	//c0:fn procUiaRaiseAutomationEvent.Addr()
	UiaRaiseAutomationEvent(pProvider unsafe.Pointer, id uintptr)
	// was and now are VARIANTs by value, which amd64 and arm64 pass as
	// pointers to copies the callee may change.
	//
	//c0:fn procUiaRaiseAutomationPropertyChangedEvent.Addr()
	UiaRaiseAutomationPropertyChangedEvent(pProvider uintptr, id int32, oldValue unsafe.Pointer, newValue unsafe.Pointer)
	//c0:fn ProcUiaRaiseNotificationEvent.Addr()
	UiaRaiseNotificationEvent(provider unsafe.Pointer, notificationKind uintptr, notificationProcessing uintptr, displayString uintptr, activityId uintptr)
	//c0:fn procUiaRaiseStructureChangedEvent.Addr()
	UiaRaiseStructureChangedEvent(pProvider unsafe.Pointer, structureChangeType uintptr, pRuntimeId *int32, cRuntimeIdLen uintptr)
	//c0:fn ProcUiaReturnRawElementProvider.Addr()
	UiaReturnRawElementProvider(hwnd uintptr, wParam uintptr, lParam uintptr, el unsafe.Pointer) uintptr
}
