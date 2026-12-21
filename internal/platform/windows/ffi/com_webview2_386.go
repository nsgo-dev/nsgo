//go:build windows

package ffi

import (
	"math"
	"unsafe"
)

func AcceleratorArgsGetKeyEventKind(self uintptr, keyEventKind *uint32) uintptr {
	return comCall(self, 3, uintptr(unsafe.Pointer(keyEventKind)))
}

func AcceleratorArgsGetLParam(self uintptr, lParam *int32) uintptr {
	return comCall(self, 5, uintptr(unsafe.Pointer(lParam)))
}

func AcceleratorArgsGetVirtualKey(self uintptr, virtualKey *uint32) uintptr {
	return comCall(self, 4, uintptr(unsafe.Pointer(virtualKey)))
}

func AcceleratorArgsPutHandled(self uintptr, handled uintptr) {
	comCall(self, 8, handled)
}

func ComAddRef(self uintptr) {
	comCall(self, 1)
}

func ComQueryInterface(self uintptr, riid unsafe.Pointer, ppvObject unsafe.Pointer) uintptr {
	return comCall(self, 0, uintptr(riid), uintptr(ppvObject))
}

func ComRelease(self uintptr) uintptr {
	return comCall(self, 2)
}

func CompGetCursor(self uintptr, cursor *uintptr) uintptr {
	return comCall(self, 7, uintptr(unsafe.Pointer(cursor)))
}

func CompPutRootVisualTarget(self uintptr, target uintptr) uintptr {
	return comCall(self, 4, target)
}

func CompSendPointerInput(self uintptr, eventKind uintptr, pointerInfo uintptr) uintptr {
	return comCall(self, 6, eventKind, pointerInfo)
}

func ControllerClose(self uintptr) {
	comCall(self, 24)
}

func ControllerGetCoreWebView2(self uintptr, coreWebView2 unsafe.Pointer) {
	comCall(self, 25, uintptr(coreWebView2))
}

func ControllerGetZoomFactor(self uintptr, zoomFactor *float64) uintptr {
	return comCall(self, 7, uintptr(unsafe.Pointer(zoomFactor)))
}

func ControllerMoveFocus(self uintptr, reason uintptr) {
	comCall(self, 12, reason)
}

func ControllerNotifyParentPositionChanged(self uintptr) {
	comCall(self, 23)
}

func ControllerOptionsPutIsInPrivateModeEnabled(self uintptr, bEnabled uintptr) uintptr {
	return comCall(self, 6, bEnabled)
}

func ControllerPutBounds(self uintptr, bounds Rect) {
	comCall(self, 6, uintptr(bounds.Left), uintptr(bounds.Top), uintptr(bounds.Right), uintptr(bounds.Bottom))
}

func ControllerPutDefaultBackgroundColor(self uintptr, value uintptr) {
	comCall(self, 27, value)
}

func ControllerPutIsVisible(self uintptr, isVisible uintptr) {
	comCall(self, 4, isVisible)
}

func ControllerPutRasterizationScale(self uintptr, scale float64) {
	comCall(self, 29, uintptr(uint32(math.Float64bits(scale))), uintptr(math.Float64bits(scale)>>32))
}

func ControllerPutShouldDetectMonitorScaleChanges(self uintptr, value uintptr) {
	comCall(self, 31, value)
}

func DownloadArgsGetOperation(self uintptr, downloadOperation unsafe.Pointer) uintptr {
	return comCall(self, 3, uintptr(downloadOperation))
}

func DownloadArgsPutCancel(self uintptr, pCallback uintptr) {
	comCall(self, 5, pCallback)
}

func DownloadArgsPutHandled(self uintptr, handled uintptr) uintptr {
	return comCall(self, 9, handled)
}

func DownloadArgsPutResultPath(self uintptr, resultFilePath *uint16) uintptr {
	return comCall(self, 7, uintptr(unsafe.Pointer(resultFilePath)))
}

func DownloadCancel(self uintptr) {
	comCall(self, 18)
}

func DownloadGetBytes(self uintptr, bytesReceived *int64) uintptr {
	return comCall(self, 13, uintptr(unsafe.Pointer(bytesReceived)))
}

func DownloadGetInterrupt(self uintptr, interruptReason *int32) uintptr {
	return comCall(self, 17, uintptr(unsafe.Pointer(interruptReason)))
}

func DownloadGetState(self uintptr, downloadState *int32) uintptr {
	return comCall(self, 16, uintptr(unsafe.Pointer(downloadState)))
}

func Env10CreateCompositionWithOpts(self uintptr, parentWindow uintptr, options unsafe.Pointer, handler uintptr) uintptr {
	return comCall(self, 22, parentWindow, uintptr(options), handler)
}

func Env10CreateControllerOptions(self uintptr, value unsafe.Pointer) uintptr {
	return comCall(self, 20, uintptr(value))
}

func Env2CreateWebResourceRequest(self uintptr, uri *uint16, method *uint16, postData uintptr, headers *uint16, value unsafe.Pointer) uintptr {
	return comCall(self, 8, uintptr(unsafe.Pointer(uri)), uintptr(unsafe.Pointer(method)), postData, uintptr(unsafe.Pointer(headers)), uintptr(value))
}

func EnvCreateCompositionController(self uintptr, parentWindow uintptr, handler uintptr) uintptr {
	return comCall(self, 9, parentWindow, handler)
}

func EnvCreatePointerInfo(self uintptr, value unsafe.Pointer) uintptr {
	return comCall(self, 10, uintptr(value))
}

func EnvCreateWebResourceResponse(self uintptr, content uintptr, statusCode uintptr, reasonPhrase *uint16, headers *uint16, response unsafe.Pointer) uintptr {
	return comCall(self, 4, content, statusCode, uintptr(unsafe.Pointer(reasonPhrase)), uintptr(unsafe.Pointer(headers)), uintptr(response))
}

func MessageTryGetString(self uintptr, value **uint16) uintptr {
	return comCall(self, 5, uintptr(unsafe.Pointer(value)))
}

func MoveFocusPutHandled(self uintptr, value uintptr) {
	comCall(self, 5, value)
}

func NavigationGetNavigationId(self uintptr, navigationId *uint64) {
	comCall(self, 5, uintptr(unsafe.Pointer(navigationId)))
}

func NavigationGetWebErrorStatus(self uintptr, webErrorStatus *int32) {
	comCall(self, 4, uintptr(unsafe.Pointer(webErrorStatus)))
}

func NavigationStartingGetKind(self uintptr, value *int32) uintptr {
	return comCall(self, 12, uintptr(unsafe.Pointer(value)))
}

func NavigationStartingGetNavigationId(self uintptr, navigationId *uint64) {
	comCall(self, 9, uintptr(unsafe.Pointer(navigationId)))
}

func NavigationStartingPutCancel(self uintptr, cancel uintptr) {
	comCall(self, 8, cancel)
}

func PermissionGetKind(self uintptr, kind *int32) uintptr {
	return comCall(self, 4, uintptr(unsafe.Pointer(kind)))
}

func PermissionPutSavesInProfile(self uintptr, value uintptr) {
	comCall(self, 12, value)
}

func PermissionPutState(self uintptr, state uintptr) {
	comCall(self, 7, state)
}

func PointerPutDisplayRect(self uintptr, displayRect Rect) {
	comCall(self, 14, uintptr(displayRect.Left), uintptr(displayRect.Top), uintptr(displayRect.Right), uintptr(displayRect.Bottom))
}

func PointerPutPointerDeviceRect(self uintptr, pointerDeviceRect Rect) {
	comCall(self, 12, uintptr(pointerDeviceRect.Left), uintptr(pointerDeviceRect.Top), uintptr(pointerDeviceRect.Right), uintptr(pointerDeviceRect.Bottom))
}

func PointerPutTouchContact(self uintptr, touchContact Rect) {
	comCall(self, 52, uintptr(touchContact.Left), uintptr(touchContact.Top), uintptr(touchContact.Right), uintptr(touchContact.Bottom))
}

func PointerPutTouchContactRaw(self uintptr, touchContactRaw Rect) {
	comCall(self, 54, uintptr(touchContactRaw.Left), uintptr(touchContactRaw.Top), uintptr(touchContactRaw.Right), uintptr(touchContactRaw.Bottom))
}

func ProcessFailedGetExitCode(self uintptr, exitCode *int32) {
	comCall(self, 5, uintptr(unsafe.Pointer(exitCode)))
}

func ProcessFailedGetKind(self uintptr, value *int32) {
	comCall(self, 3, uintptr(unsafe.Pointer(value)))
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

func ResourceArgsPutResponse(self uintptr, response uintptr) {
	comCall(self, 5, response)
}

func SettingsPutIsPinchZoomEnabled(self uintptr, value uintptr) {
	comCall(self, 30, value)
}

func SettingsPutIsScriptEnabled(self uintptr, isScriptEnabled uintptr) {
	comCall(self, 4, isScriptEnabled)
}

func SettingsPutIsStatusBarEnabled(self uintptr, isStatusBarEnabled uintptr) {
	comCall(self, 10, isStatusBarEnabled)
}

func SettingsPutIsSwipeNavigationEnabled(self uintptr, value uintptr) {
	comCall(self, 32, value)
}

func SettingsPutIsZoomControlEnabled(self uintptr, enabled uintptr) {
	comCall(self, 18, enabled)
}

func SettingsPutUserAgent(self uintptr, value *uint16) {
	comCall(self, 22, uintptr(unsafe.Pointer(value)))
}

func Web22AddWebResourceRequestedFilterWithRequestSourceKinds(self uintptr, uri *uint16, resourceContext uintptr, requestSourceKinds uintptr) {
	comCall(self, 123, uintptr(unsafe.Pointer(uri)), resourceContext, requestSourceKinds)
}

func Web2NavigateWithWebResourceRequest(self uintptr, request uintptr) uintptr {
	return comCall(self, 63, request)
}

func Web8GetIsMuted(self uintptr, value *int32) uintptr {
	return comCall(self, 83, uintptr(unsafe.Pointer(value)))
}

func Web8PutIsMuted(self uintptr, value uintptr) {
	comCall(self, 84, value)
}

func WebAddScriptOnDocumentCreated(self uintptr, javaScript *uint16, handler uintptr) uintptr {
	return comCall(self, 27, uintptr(unsafe.Pointer(javaScript)), handler)
}

func WebAddWebResourceRequestedFilter(self uintptr, uri *uint16, resourceContext uintptr) {
	comCall(self, 57, uintptr(unsafe.Pointer(uri)), resourceContext)
}

func WebCallDevTools(self uintptr, methodName *uint16, parametersAsJson *uint16, handler uintptr) uintptr {
	return comCall(self, 36, uintptr(unsafe.Pointer(methodName)), uintptr(unsafe.Pointer(parametersAsJson)), handler)
}

func WebExecuteScript(self uintptr, javaScript *uint16, handler uintptr) {
	comCall(self, 29, uintptr(unsafe.Pointer(javaScript)), handler)
}

func WebGetSettings(self uintptr, settings unsafe.Pointer) {
	comCall(self, 3, uintptr(settings))
}

func WebNavigate(self uintptr, uri *uint16) uintptr {
	return comCall(self, 5, uintptr(unsafe.Pointer(uri)))
}

func WebNavigateToString(self uintptr, htmlContent *uint16) uintptr {
	return comCall(self, 6, uintptr(unsafe.Pointer(htmlContent)))
}

func WebReload(self uintptr) uintptr {
	return comCall(self, 31)
}

func WebRemoveScriptOnDocumentCreated(self uintptr, id *uint16) {
	comCall(self, 28, uintptr(unsafe.Pointer(id)))
}

func WebStop(self uintptr) {
	comCall(self, 43)
}

func CompSendMouseInput(self uintptr, eventKind uintptr, virtualKeys uintptr, mouseData uintptr, point Point) uintptr {
	return comCall(self, 5, eventKind, virtualKeys, mouseData, uintptr(point.X), uintptr(point.Y))
}
