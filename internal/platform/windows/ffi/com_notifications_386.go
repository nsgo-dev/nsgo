//go:build windows

package ffi

import (
	"unsafe"
)

func MapLookup(self uintptr, key uintptr, value unsafe.Pointer) uintptr {
	return comCall(self, 6, key, uintptr(value))
}

func PropertyValueGetString(self uintptr, value *uintptr) uintptr {
	return comCall(self, 19, uintptr(unsafe.Pointer(value)))
}

func ScheduledToast2GetGroup(self uintptr, value *uintptr) uintptr {
	return comCall(self, 9, uintptr(unsafe.Pointer(value)))
}

func ScheduledToast2GetTag(self uintptr, value *uintptr) uintptr {
	return comCall(self, 7, uintptr(unsafe.Pointer(value)))
}

func TaskbarHrInit(self uintptr) uintptr {
	return comCall(self, 3)
}

func TaskbarSetOverlayIcon(self uintptr, hwnd uintptr, hIcon uintptr, pszDescription *uint16) {
	comCall(self, 18, hwnd, hIcon, uintptr(unsafe.Pointer(pszDescription)))
}

func TaskbarSetProgressState(self uintptr, hwnd uintptr, tbpFlags uintptr) {
	comCall(self, 10, hwnd, tbpFlags)
}

func Toast2PutGroup(self uintptr, value uintptr) uintptr {
	return comCall(self, 8, value)
}

func Toast2PutSuppressPopup(self uintptr, value uintptr) uintptr {
	return comCall(self, 10, value)
}

func Toast2PutTag(self uintptr, value uintptr) uintptr {
	return comCall(self, 6, value)
}

func Toast3PutNotificationMirroring(self uintptr, value uintptr) {
	comCall(self, 7, value)
}

func ToastAddActivated(self uintptr, handler uintptr, token unsafe.Pointer) uintptr {
	return comCall(self, 11, handler, uintptr(token))
}

func ToastAddDismissed(self uintptr, handler uintptr, token unsafe.Pointer) uintptr {
	return comCall(self, 9, handler, uintptr(token))
}

func ToastAddFailed(self uintptr, handler uintptr, token unsafe.Pointer) uintptr {
	return comCall(self, 13, handler, uintptr(token))
}

func ToastArgs2UserInput(self uintptr, value unsafe.Pointer) uintptr {
	return comCall(self, 6, uintptr(value))
}

func ToastArgsArguments(self uintptr, value *uintptr) uintptr {
	return comCall(self, 6, uintptr(unsafe.Pointer(value)))
}

func ToastFactoryCreate(self uintptr, content uintptr, value unsafe.Pointer) uintptr {
	return comCall(self, 6, content, uintptr(value))
}

func ToastHistoryRemoveGroup(self uintptr, group uintptr) {
	comCall(self, 6, group)
}

func ToastHistoryRemoveGroupID(self uintptr, group uintptr, applicationId uintptr) {
	comCall(self, 7, group, applicationId)
}

func ToastHistoryRemoveGroupedTag(self uintptr, tag uintptr, group uintptr) {
	comCall(self, 9, tag, group)
}

func ToastHistoryRemoveGroupedTagID(self uintptr, tag uintptr, group uintptr, applicationId uintptr) {
	comCall(self, 8, tag, group, applicationId)
}

func ToastNotifierAddToSchedule(self uintptr, scheduledToast uintptr) uintptr {
	return comCall(self, 9, scheduledToast)
}

func ToastNotifierGetScheduled(self uintptr, result unsafe.Pointer) uintptr {
	return comCall(self, 11, uintptr(result))
}

func ToastNotifierHide(self uintptr, notification uintptr) {
	comCall(self, 7, notification)
}

func ToastNotifierRemoveFromSchedule(self uintptr, scheduledToast uintptr) {
	comCall(self, 10, scheduledToast)
}

func ToastNotifierSetting(self uintptr, value *int32) uintptr {
	return comCall(self, 8, uintptr(unsafe.Pointer(value)))
}

func ToastNotifierShow(self uintptr, notification uintptr) uintptr {
	return comCall(self, 6, notification)
}

func ToastRemoveActivated(self uintptr, token uint64) {
	comCall(self, 12, uintptr(uint32(token)), uintptr(token>>32))
}

func ToastRemoveDismissed(self uintptr, token uint64) {
	comCall(self, 10, uintptr(uint32(token)), uintptr(token>>32))
}

func ToastRemoveFailed(self uintptr, token uint64) {
	comCall(self, 14, uintptr(uint32(token)), uintptr(token>>32))
}

func ToastStatics2History(self uintptr, value unsafe.Pointer) uintptr {
	return comCall(self, 6, uintptr(value))
}

func ToastStaticsCreateNotifier(self uintptr, result unsafe.Pointer) uintptr {
	return comCall(self, 6, uintptr(result))
}

func ToastStaticsCreateNotifierWithID(self uintptr, applicationId uintptr, result unsafe.Pointer) uintptr {
	return comCall(self, 7, applicationId, uintptr(result))
}

func VectorViewGetAt(self uintptr, userIndex uintptr, user unsafe.Pointer) uintptr {
	return comCall(self, 6, userIndex, uintptr(user))
}

func VectorViewSize(self uintptr, size *uint32) uintptr {
	return comCall(self, 7, uintptr(unsafe.Pointer(size)))
}

func XmlDocumentIOLoadXML(self uintptr, xml uintptr) uintptr {
	return comCall(self, 6, xml)
}

func TaskbarSetProgressValue(self uintptr, hwnd uintptr, ullCompleted uint64, ullTotal uint64) uintptr {
	return comCall(self, 9, hwnd, uintptr(uint32(ullCompleted)), uintptr(uint64(ullCompleted)>>32), uintptr(uint32(ullTotal)), uintptr(uint64(ullTotal)>>32))
}

func ScheduledToastFactoryCreate(self uintptr, content uintptr, deliveryTime int64, value unsafe.Pointer) uintptr {
	return comCall(self, 6, content, uintptr(uint32(deliveryTime)), uintptr(uint64(deliveryTime)>>32), uintptr(value))
}
