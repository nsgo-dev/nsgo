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
	MapLookup(self uintptr, key uintptr, value unsafe.Pointer) uintptr
	//c0:slot 19
	PropertyValueGetString(self uintptr, value *uintptr) uintptr
	//c0:slot 9
	ScheduledToast2GetGroup(self uintptr, value *uintptr) uintptr
	//c0:slot 7
	ScheduledToast2GetTag(self uintptr, value *uintptr) uintptr
	//c0:slot 3
	TaskbarHrInit(self uintptr) uintptr
	//c0:slot 18
	TaskbarSetOverlayIcon(self uintptr, hwnd uintptr, hIcon uintptr, pszDescription *uint16)
	//c0:slot 10
	TaskbarSetProgressState(self uintptr, hwnd uintptr, tbpFlags uintptr)
	//c0:slot 8
	Toast2PutGroup(self uintptr, value uintptr) uintptr
	//c0:slot 10
	Toast2PutSuppressPopup(self uintptr, value uintptr) uintptr
	//c0:slot 6
	Toast2PutTag(self uintptr, value uintptr) uintptr
	//c0:slot 7
	Toast3PutNotificationMirroring(self uintptr, value uintptr)
	//c0:slot 11
	ToastAddActivated(self uintptr, handler uintptr, token unsafe.Pointer) uintptr
	//c0:slot 9
	ToastAddDismissed(self uintptr, handler uintptr, token unsafe.Pointer) uintptr
	//c0:slot 13
	ToastAddFailed(self uintptr, handler uintptr, token unsafe.Pointer) uintptr
	//c0:slot 6
	ToastArgs2UserInput(self uintptr, value unsafe.Pointer) uintptr
	//c0:slot 6
	ToastArgsArguments(self uintptr, value *uintptr) uintptr
	//c0:slot 6
	ToastFactoryCreate(self uintptr, content uintptr, value unsafe.Pointer) uintptr
	//c0:slot 6
	ToastHistoryRemoveGroup(self uintptr, group uintptr)
	//c0:slot 7
	ToastHistoryRemoveGroupID(self uintptr, group uintptr, applicationId uintptr)
	//c0:slot 9
	ToastHistoryRemoveGroupedTag(self uintptr, tag uintptr, group uintptr)
	//c0:slot 8
	ToastHistoryRemoveGroupedTagID(self uintptr, tag uintptr, group uintptr, applicationId uintptr)
	//c0:slot 9
	ToastNotifierAddToSchedule(self uintptr, scheduledToast uintptr) uintptr
	//c0:slot 11
	ToastNotifierGetScheduled(self uintptr, result unsafe.Pointer) uintptr
	//c0:slot 7
	ToastNotifierHide(self uintptr, notification uintptr)
	//c0:slot 10
	ToastNotifierRemoveFromSchedule(self uintptr, scheduledToast uintptr)
	//c0:slot 8
	ToastNotifierSetting(self uintptr, value *int32) uintptr
	//c0:slot 6
	ToastNotifierShow(self uintptr, notification uintptr) uintptr
	//c0:slot 12
	ToastRemoveActivated(self uintptr, token uint64)
	//c0:slot 10
	ToastRemoveDismissed(self uintptr, token uint64)
	//c0:slot 14
	ToastRemoveFailed(self uintptr, token uint64)
	//c0:slot 6
	ToastStatics2History(self uintptr, value unsafe.Pointer) uintptr
	//c0:slot 6
	ToastStaticsCreateNotifier(self uintptr, result unsafe.Pointer) uintptr
	//c0:slot 7
	ToastStaticsCreateNotifierWithID(self uintptr, applicationId uintptr, result unsafe.Pointer) uintptr
	//c0:slot 6
	VectorViewGetAt(self uintptr, userIndex uintptr, user unsafe.Pointer) uintptr
	//c0:slot 7
	VectorViewSize(self uintptr, size *uint32) uintptr
	//c0:slot 6
	XmlDocumentIOLoadXML(self uintptr, xml uintptr) uintptr
}

// These take 64-bit values, a word each on amd64 and arm64; they reenter as the shell's do.
//
//c0:com
type notificationValues interface {
	//c0:slot 9
	TaskbarSetProgressValue(self uintptr, hwnd uintptr, ullCompleted uint64, ullTotal uint64) uintptr
	//c0:slot 6
	ScheduledToastFactoryCreate(self uintptr, content uintptr, deliveryTime int64, value unsafe.Pointer) uintptr
}
