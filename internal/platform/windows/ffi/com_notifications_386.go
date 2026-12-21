//go:build windows

package ffi

import (
	"unsafe"
)

func MapLookup(self uintptr, k uintptr, v unsafe.Pointer) uintptr {
	return comCall(self, 6, k, uintptr(v))
}

func PropertyValueGetString(self uintptr, h *uintptr) uintptr {
	return comCall(self, 19, uintptr(unsafe.Pointer(h)))
}

func ScheduledToast2GetGroup(self uintptr, group *uintptr) uintptr {
	return comCall(self, 9, uintptr(unsafe.Pointer(group)))
}

func ScheduledToast2GetTag(self uintptr, tag *uintptr) uintptr {
	return comCall(self, 7, uintptr(unsafe.Pointer(tag)))
}

func TaskbarHrInit(self uintptr) uintptr {
	return comCall(self, 3)
}

func TaskbarSetOverlayIcon(self uintptr, hwnd uintptr, icon uintptr, desc *uint16) {
	comCall(self, 18, hwnd, icon, uintptr(unsafe.Pointer(desc)))
}

func TaskbarSetProgressState(self uintptr, hwnd uintptr, state uintptr) {
	comCall(self, 10, hwnd, state)
}

func Toast2PutGroup(self uintptr, group uintptr) uintptr {
	return comCall(self, 8, group)
}

func Toast2PutSuppressPopup(self uintptr, a0 uintptr) uintptr {
	return comCall(self, 10, a0)
}

func Toast2PutTag(self uintptr, tag uintptr) uintptr {
	return comCall(self, 6, tag)
}

func Toast3PutNotificationMirroring(self uintptr, notificationMirroringDisabled uintptr) {
	comCall(self, 7, notificationMirroringDisabled)
}

func ToastAddActivated(self uintptr, pressed uintptr, activatedTok unsafe.Pointer) uintptr {
	return comCall(self, 11, pressed, uintptr(activatedTok))
}

func ToastAddDismissed(self uintptr, dismissed uintptr, dismissedTok unsafe.Pointer) uintptr {
	return comCall(self, 9, dismissed, uintptr(dismissedTok))
}

func ToastAddFailed(self uintptr, failedHandler uintptr, failedTok unsafe.Pointer) uintptr {
	return comCall(self, 13, failedHandler, uintptr(failedTok))
}

func ToastArgs2UserInput(self uintptr, set unsafe.Pointer) uintptr {
	return comCall(self, 6, uintptr(set))
}

func ToastArgsArguments(self uintptr, h *uintptr) uintptr {
	return comCall(self, 6, uintptr(unsafe.Pointer(h)))
}

func ToastFactoryCreate(self uintptr, doc uintptr, toast unsafe.Pointer) uintptr {
	return comCall(self, 6, doc, uintptr(toast))
}

func ToastHistoryRemoveGroup(self uintptr, group uintptr) {
	comCall(self, 6, group)
}

func ToastHistoryRemoveGroupID(self uintptr, group uintptr, aumid uintptr) {
	comCall(self, 7, group, aumid)
}

func ToastHistoryRemoveGroupedTag(self uintptr, tag uintptr, group uintptr) {
	comCall(self, 9, tag, group)
}

func ToastHistoryRemoveGroupedTagID(self uintptr, tag uintptr, group uintptr, aumid uintptr) {
	comCall(self, 8, tag, group, aumid)
}

func ToastNotifierAddToSchedule(self uintptr, toast uintptr) uintptr {
	return comCall(self, 9, toast)
}

func ToastNotifierGetScheduled(self uintptr, list unsafe.Pointer) uintptr {
	return comCall(self, 11, uintptr(list))
}

func ToastNotifierHide(self uintptr, toast uintptr) {
	comCall(self, 7, toast)
}

func ToastNotifierRemoveFromSchedule(self uintptr, toast uintptr) {
	comCall(self, 10, toast)
}

func ToastNotifierSetting(self uintptr, initialSetting *int32) uintptr {
	return comCall(self, 8, uintptr(unsafe.Pointer(initialSetting)))
}

func ToastNotifierShow(self uintptr, toast uintptr) uintptr {
	return comCall(self, 6, toast)
}

func ToastRemoveActivated(self uintptr, value uint64) {
	comCall(self, 12, uintptr(uint32(value)), uintptr(value>>32))
}

func ToastRemoveDismissed(self uintptr, value uint64) {
	comCall(self, 10, uintptr(uint32(value)), uintptr(value>>32))
}

func ToastRemoveFailed(self uintptr, value uint64) {
	comCall(self, 14, uintptr(uint32(value)), uintptr(value>>32))
}

func ToastStatics2History(self uintptr, history unsafe.Pointer) uintptr {
	return comCall(self, 6, uintptr(history))
}

func ToastStaticsCreateNotifier(self uintptr, notifier unsafe.Pointer) uintptr {
	return comCall(self, 6, uintptr(notifier))
}

func ToastStaticsCreateNotifierWithID(self uintptr, idStr uintptr, notifier unsafe.Pointer) uintptr {
	return comCall(self, 7, idStr, uintptr(notifier))
}

func VectorViewGetAt(self uintptr, i uintptr, toast unsafe.Pointer) uintptr {
	return comCall(self, 6, i, uintptr(toast))
}

func VectorViewSize(self uintptr, size *uint32) uintptr {
	return comCall(self, 7, uintptr(unsafe.Pointer(size)))
}

func XmlDocumentIOLoadXML(self uintptr, content uintptr) uintptr {
	return comCall(self, 6, content)
}

func TaskbarSetProgressValue(self uintptr, hwnd uintptr, completed uint64, total uint64) uintptr {
	return comCall(self, 9, hwnd, uintptr(uint32(completed)), uintptr(uint64(completed)>>32), uintptr(uint32(total)), uintptr(uint64(total)>>32))
}

func ScheduledToastFactoryCreate(self uintptr, content uintptr, deliveryTime int64, toast unsafe.Pointer) uintptr {
	return comCall(self, 6, content, uintptr(uint32(deliveryTime)), uintptr(uint64(deliveryTime)>>32), uintptr(toast))
}
