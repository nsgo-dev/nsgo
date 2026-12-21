//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// The COM methods of notifications.go reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:com
type notificationsMethods interface {
	//c0:slot 6
	MapLookup(self uintptr, k uintptr, v unsafe.Pointer) uintptr
	//c0:slot 19
	PropertyValueGetString(self uintptr, h *uintptr) uintptr
	//c0:slot 9
	ScheduledToast2GetGroup(self uintptr, group *uintptr) uintptr
	//c0:slot 7
	ScheduledToast2GetTag(self uintptr, tag *uintptr) uintptr
	//c0:slot 3
	TaskbarHrInit(self uintptr) uintptr
	//c0:slot 18
	TaskbarSetOverlayIcon(self uintptr, hwnd uintptr, icon uintptr, desc *uint16)
	//c0:slot 10
	TaskbarSetProgressState(self uintptr, hwnd uintptr, state uintptr)
	//c0:slot 8
	Toast2PutGroup(self uintptr, group uintptr) uintptr
	//c0:slot 10
	Toast2PutSuppressPopup(self uintptr, a0 uintptr) uintptr
	//c0:slot 6
	Toast2PutTag(self uintptr, tag uintptr) uintptr
	//c0:slot 7
	Toast3PutNotificationMirroring(self uintptr, notificationMirroringDisabled uintptr)
	//c0:slot 11
	ToastAddActivated(self uintptr, pressed uintptr, activatedTok unsafe.Pointer) uintptr
	//c0:slot 9
	ToastAddDismissed(self uintptr, dismissed uintptr, dismissedTok unsafe.Pointer) uintptr
	//c0:slot 13
	ToastAddFailed(self uintptr, failedHandler uintptr, failedTok unsafe.Pointer) uintptr
	//c0:slot 6
	ToastArgs2UserInput(self uintptr, set unsafe.Pointer) uintptr
	//c0:slot 6
	ToastArgsArguments(self uintptr, h *uintptr) uintptr
	//c0:slot 6
	ToastFactoryCreate(self uintptr, doc uintptr, toast unsafe.Pointer) uintptr
	//c0:slot 6
	ToastHistoryRemoveGroup(self uintptr, group uintptr)
	//c0:slot 7
	ToastHistoryRemoveGroupID(self uintptr, group uintptr, aumid uintptr)
	//c0:slot 9
	ToastHistoryRemoveGroupedTag(self uintptr, tag uintptr, group uintptr)
	//c0:slot 8
	ToastHistoryRemoveGroupedTagID(self uintptr, tag uintptr, group uintptr, aumid uintptr)
	//c0:slot 9
	ToastNotifierAddToSchedule(self uintptr, toast uintptr) uintptr
	//c0:slot 11
	ToastNotifierGetScheduled(self uintptr, list unsafe.Pointer) uintptr
	//c0:slot 7
	ToastNotifierHide(self uintptr, toast uintptr)
	//c0:slot 10
	ToastNotifierRemoveFromSchedule(self uintptr, toast uintptr)
	//c0:slot 8
	ToastNotifierSetting(self uintptr, initialSetting *int32) uintptr
	//c0:slot 6
	ToastNotifierShow(self uintptr, toast uintptr) uintptr
	//c0:slot 12
	ToastRemoveActivated(self uintptr, value uint64)
	//c0:slot 10
	ToastRemoveDismissed(self uintptr, value uint64)
	//c0:slot 14
	ToastRemoveFailed(self uintptr, value uint64)
	//c0:slot 6
	ToastStatics2History(self uintptr, history unsafe.Pointer) uintptr
	//c0:slot 6
	ToastStaticsCreateNotifier(self uintptr, notifier unsafe.Pointer) uintptr
	//c0:slot 7
	ToastStaticsCreateNotifierWithID(self uintptr, idStr uintptr, notifier unsafe.Pointer) uintptr
	//c0:slot 6
	VectorViewGetAt(self uintptr, i uintptr, toast unsafe.Pointer) uintptr
	//c0:slot 7
	VectorViewSize(self uintptr, size *uint32) uintptr
	//c0:slot 6
	XmlDocumentIOLoadXML(self uintptr, content uintptr) uintptr
}

// These take 64-bit values, a word each on amd64 and arm64; they reenter as the shell's do.
//
//c0:com
type notificationValues interface {
	//c0:slot 9
	TaskbarSetProgressValue(self uintptr, hwnd uintptr, completed uint64, total uint64) uintptr
	//c0:slot 6
	ScheduledToastFactoryCreate(self uintptr, content uintptr, deliveryTime int64, toast unsafe.Pointer) uintptr
}
