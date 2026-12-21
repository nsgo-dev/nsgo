//go:build windows

package ffi

import (
	"math"
	"unsafe"
)

func AcceleratorArgsGetKeyEventKind(self uintptr, kind *uint32) uintptr {
	return comCall(self, 3, uintptr(unsafe.Pointer(kind)))
}

func AcceleratorArgsGetLParam(self uintptr, lParam *int32) uintptr {
	return comCall(self, 5, uintptr(unsafe.Pointer(lParam)))
}

func AcceleratorArgsGetVirtualKey(self uintptr, key *uint32) uintptr {
	return comCall(self, 4, uintptr(unsafe.Pointer(key)))
}

func AcceleratorArgsPutHandled(self uintptr, a0 uintptr) {
	comCall(self, 8, a0)
}

func ComAddRef(self uintptr) {
	comCall(self, 1)
}

func ComQueryInterface(self uintptr, iid unsafe.Pointer, info unsafe.Pointer) uintptr {
	return comCall(self, 0, uintptr(iid), uintptr(info))
}

func ComRelease(self uintptr) uintptr {
	return comCall(self, 2)
}

func CompGetCursor(self uintptr, cursor *uintptr) uintptr {
	return comCall(self, 7, uintptr(unsafe.Pointer(cursor)))
}

func CompPutRootVisualTarget(self uintptr, inner uintptr) uintptr {
	return comCall(self, 4, inner)
}

func CompSendPointerInput(self uintptr, kind uintptr, p uintptr) uintptr {
	return comCall(self, 6, kind, p)
}

func ControllerClose(self uintptr) {
	comCall(self, 24)
}

func ControllerGetCoreWebView2(self uintptr, web unsafe.Pointer) {
	comCall(self, 25, uintptr(web))
}

func ControllerGetZoomFactor(self uintptr, zoom *float64) uintptr {
	return comCall(self, 7, uintptr(unsafe.Pointer(zoom)))
}

func ControllerMoveFocus(self uintptr, programmatic uintptr) {
	comCall(self, 12, programmatic)
}

func ControllerNotifyParentPositionChanged(self uintptr) {
	comCall(self, 23)
}

func ControllerOptionsPutIsInPrivateModeEnabled(self uintptr, a0 uintptr) uintptr {
	return comCall(self, 6, a0)
}

func ControllerPutBounds(self uintptr, rect Rect) {
	comCall(self, 6, uintptr(rect.Left), uintptr(rect.Top), uintptr(rect.Right), uintptr(rect.Bottom))
}

func ControllerPutDefaultBackgroundColor(self uintptr, color uintptr) {
	comCall(self, 27, color)
}

func ControllerPutIsVisible(self uintptr, a0 uintptr) {
	comCall(self, 4, a0)
}

func ControllerPutRasterizationScale(self uintptr, a0 float64) {
	comCall(self, 29, uintptr(uint32(math.Float64bits(a0))), uintptr(math.Float64bits(a0)>>32))
}

func ControllerPutShouldDetectMonitorScaleChanges(self uintptr, a0 uintptr) {
	comCall(self, 31, a0)
}

func DownloadArgsGetOperation(self uintptr, op unsafe.Pointer) uintptr {
	return comCall(self, 3, uintptr(op))
}

func DownloadArgsPutCancel(self uintptr, a0 uintptr) {
	comCall(self, 5, a0)
}

func DownloadArgsPutHandled(self uintptr, a0 uintptr) uintptr {
	return comCall(self, 9, a0)
}

func DownloadArgsPutResultPath(self uintptr, a0 *uint16) uintptr {
	return comCall(self, 7, uintptr(unsafe.Pointer(a0)))
}

func DownloadCancel(self uintptr) {
	comCall(self, 18)
}

func DownloadGetBytes(self uintptr, bytes *int64) uintptr {
	return comCall(self, 13, uintptr(unsafe.Pointer(bytes)))
}

func DownloadGetInterrupt(self uintptr, reason *int32) uintptr {
	return comCall(self, 17, uintptr(unsafe.Pointer(reason)))
}

func DownloadGetState(self uintptr, state *int32) uintptr {
	return comCall(self, 16, uintptr(unsafe.Pointer(state)))
}

func Env10CreateCompositionWithOpts(self uintptr, hwnd uintptr, options unsafe.Pointer, h uintptr) uintptr {
	return comCall(self, 22, hwnd, uintptr(options), h)
}

func Env10CreateControllerOptions(self uintptr, options unsafe.Pointer) uintptr {
	return comCall(self, 20, uintptr(options))
}

func Env2CreateWebResourceRequest(self uintptr, a0 *uint16, a1 *uint16, a2 uintptr, a3 *uint16, request unsafe.Pointer) uintptr {
	return comCall(self, 8, uintptr(unsafe.Pointer(a0)), uintptr(unsafe.Pointer(a1)), a2, uintptr(unsafe.Pointer(a3)), uintptr(request))
}

func EnvCreateCompositionController(self uintptr, hwnd uintptr, h uintptr) uintptr {
	return comCall(self, 9, hwnd, h)
}

func EnvCreatePointerInfo(self uintptr, p unsafe.Pointer) uintptr {
	return comCall(self, 10, uintptr(p))
}

func EnvCreateWebResourceResponse(self uintptr, s uintptr, status uintptr, a2 *uint16, a3 *uint16, resource unsafe.Pointer) uintptr {
	return comCall(self, 4, s, status, uintptr(unsafe.Pointer(a2)), uintptr(unsafe.Pointer(a3)), uintptr(resource))
}

func MessageTryGetString(self uintptr, p **uint16) uintptr {
	return comCall(self, 5, uintptr(unsafe.Pointer(p)))
}

func MoveFocusPutHandled(self uintptr, a0 uintptr) {
	comCall(self, 5, a0)
}

func NavigationGetNavigationId(self uintptr, id *uint64) {
	comCall(self, 5, uintptr(unsafe.Pointer(id)))
}

func NavigationGetWebErrorStatus(self uintptr, status *int32) {
	comCall(self, 4, uintptr(unsafe.Pointer(status)))
}

func NavigationStartingGetKind(self uintptr, kind *int32) uintptr {
	return comCall(self, 12, uintptr(unsafe.Pointer(kind)))
}

func NavigationStartingGetNavigationId(self uintptr, id *uint64) {
	comCall(self, 9, uintptr(unsafe.Pointer(id)))
}

func NavigationStartingPutCancel(self uintptr, a0 uintptr) {
	comCall(self, 8, a0)
}

func PermissionGetKind(self uintptr, kind *int32) uintptr {
	return comCall(self, 4, uintptr(unsafe.Pointer(kind)))
}

func PermissionPutSavesInProfile(self uintptr, a0 uintptr) {
	comCall(self, 12, a0)
}

func PermissionPutState(self uintptr, state uintptr) {
	comCall(self, 7, state)
}

func PointerPutDisplayRect(self uintptr, rect Rect) {
	comCall(self, 14, uintptr(rect.Left), uintptr(rect.Top), uintptr(rect.Right), uintptr(rect.Bottom))
}

func PointerPutPointerDeviceRect(self uintptr, rect Rect) {
	comCall(self, 12, uintptr(rect.Left), uintptr(rect.Top), uintptr(rect.Right), uintptr(rect.Bottom))
}

func PointerPutTouchContact(self uintptr, rect Rect) {
	comCall(self, 52, uintptr(rect.Left), uintptr(rect.Top), uintptr(rect.Right), uintptr(rect.Bottom))
}

func PointerPutTouchContactRaw(self uintptr, rect Rect) {
	comCall(self, 54, uintptr(rect.Left), uintptr(rect.Top), uintptr(rect.Right), uintptr(rect.Bottom))
}

func ProcessFailedGetExitCode(self uintptr, exitCode *int32) {
	comCall(self, 5, uintptr(unsafe.Pointer(exitCode)))
}

func ProcessFailedGetKind(self uintptr, kind *int32) {
	comCall(self, 3, uintptr(unsafe.Pointer(kind)))
}

func ProcessFailedGetReason(self uintptr, reason *int32) {
	comCall(self, 4, uintptr(unsafe.Pointer(reason)))
}

func ResourceArgsGetContext(self uintptr, context *int32) {
	comCall(self, 7, uintptr(unsafe.Pointer(context)))
}

func ResourceArgsGetRequest(self uintptr, request unsafe.Pointer) uintptr {
	return comCall(self, 3, uintptr(request))
}

func ResourceArgsPutResponse(self uintptr, resource uintptr) {
	comCall(self, 5, resource)
}

func SettingsPutIsPinchZoomEnabled(self uintptr, a0 uintptr) {
	comCall(self, 30, a0)
}

func SettingsPutIsScriptEnabled(self uintptr, a0 uintptr) {
	comCall(self, 4, a0)
}

func SettingsPutIsStatusBarEnabled(self uintptr, a0 uintptr) {
	comCall(self, 10, a0)
}

func SettingsPutIsSwipeNavigationEnabled(self uintptr, a0 uintptr) {
	comCall(self, 32, a0)
}

func SettingsPutIsZoomControlEnabled(self uintptr, a0 uintptr) {
	comCall(self, 18, a0)
}

func SettingsPutUserAgent(self uintptr, a0 *uint16) {
	comCall(self, 22, uintptr(unsafe.Pointer(a0)))
}

func Web22AddWebResourceRequestedFilterWithRequestSourceKinds(self uintptr, a0 *uint16, webResourceContextAll uintptr, allSources uintptr) {
	comCall(self, 123, uintptr(unsafe.Pointer(a0)), webResourceContextAll, allSources)
}

func Web2NavigateWithWebResourceRequest(self uintptr, request uintptr) uintptr {
	return comCall(self, 63, request)
}

func Web8GetIsMuted(self uintptr, muted *int32) uintptr {
	return comCall(self, 83, uintptr(unsafe.Pointer(muted)))
}

func Web8PutIsMuted(self uintptr, a0 uintptr) {
	comCall(self, 84, a0)
}

func WebAddScriptOnDocumentCreated(self uintptr, a0 *uint16, h uintptr) uintptr {
	return comCall(self, 27, uintptr(unsafe.Pointer(a0)), h)
}

func WebAddWebResourceRequestedFilter(self uintptr, a0 *uint16, webResourceContextAll uintptr) {
	comCall(self, 57, uintptr(unsafe.Pointer(a0)), webResourceContextAll)
}

func WebCallDevTools(self uintptr, a0 *uint16, a1 *uint16, h uintptr) uintptr {
	return comCall(self, 36, uintptr(unsafe.Pointer(a0)), uintptr(unsafe.Pointer(a1)), h)
}

func WebExecuteScript(self uintptr, a0 *uint16, executed uintptr) {
	comCall(self, 29, uintptr(unsafe.Pointer(a0)), executed)
}

func WebGetSettings(self uintptr, settings unsafe.Pointer) {
	comCall(self, 3, uintptr(settings))
}

func WebNavigate(self uintptr, a0 *uint16) uintptr {
	return comCall(self, 5, uintptr(unsafe.Pointer(a0)))
}

func WebNavigateToString(self uintptr, a0 *uint16) uintptr {
	return comCall(self, 6, uintptr(unsafe.Pointer(a0)))
}

func WebReload(self uintptr) uintptr {
	return comCall(self, 31)
}

func WebRemoveScriptOnDocumentCreated(self uintptr, a0 *uint16) {
	comCall(self, 28, uintptr(unsafe.Pointer(a0)))
}

func WebStop(self uintptr) {
	comCall(self, 43)
}

func CompSendMouseInput(self uintptr, kind uintptr, keys uintptr, data uintptr, at Point) uintptr {
	return comCall(self, 5, kind, keys, data, uintptr(at.X), uintptr(at.Y))
}
