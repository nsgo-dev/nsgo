//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// The COM methods of webview2.go reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:com
type webview2Methods interface {
	//c0:slot 3
	AcceleratorArgsGetKeyEventKind(self uintptr, keyEventKind *uint32) uintptr
	//c0:slot 5
	AcceleratorArgsGetLParam(self uintptr, lParam *int32) uintptr
	//c0:slot 4
	AcceleratorArgsGetVirtualKey(self uintptr, virtualKey *uint32) uintptr
	//c0:slot 8
	AcceleratorArgsPutHandled(self uintptr, handled uintptr)
	//c0:slot 1
	ComAddRef(self uintptr)
	//c0:slot 0
	ComQueryInterface(self uintptr, riid unsafe.Pointer, ppvObject unsafe.Pointer) uintptr
	//c0:slot 2
	ComRelease(self uintptr) uintptr
	//c0:slot 7
	CompGetCursor(self uintptr, cursor *uintptr) uintptr
	//c0:slot 4
	CompPutRootVisualTarget(self uintptr, target uintptr) uintptr
	//c0:slot 6
	CompSendPointerInput(self uintptr, eventKind uintptr, pointerInfo uintptr) uintptr
	//c0:slot 24
	ControllerClose(self uintptr)
	//c0:slot 25
	ControllerGetCoreWebView2(self uintptr, coreWebView2 unsafe.Pointer)
	//c0:slot 7
	ControllerGetZoomFactor(self uintptr, zoomFactor *float64) uintptr
	//c0:slot 12
	ControllerMoveFocus(self uintptr, reason uintptr)
	//c0:slot 23
	ControllerNotifyParentPositionChanged(self uintptr)
	//c0:slot 6
	ControllerOptionsPutIsInPrivateModeEnabled(self uintptr, bEnabled uintptr) uintptr
	//c0:slot 6
	ControllerPutBounds(self uintptr, bounds Rect)
	//c0:slot 27
	ControllerPutDefaultBackgroundColor(self uintptr, value uintptr)
	//c0:slot 4
	ControllerPutIsVisible(self uintptr, isVisible uintptr)
	//c0:slot 29
	ControllerPutRasterizationScale(self uintptr, scale float64)
	//c0:slot 31
	ControllerPutShouldDetectMonitorScaleChanges(self uintptr, value uintptr)
	//c0:slot 3
	DownloadArgsGetOperation(self uintptr, downloadOperation unsafe.Pointer) uintptr
	//c0:slot 5
	DownloadArgsPutCancel(self uintptr, pCallback uintptr)
	//c0:slot 9
	DownloadArgsPutHandled(self uintptr, handled uintptr) uintptr
	//c0:slot 7
	DownloadArgsPutResultPath(self uintptr, resultFilePath *uint16) uintptr
	//c0:slot 18
	DownloadCancel(self uintptr)
	//c0:slot 13
	DownloadGetBytes(self uintptr, bytesReceived *int64) uintptr
	//c0:slot 17
	DownloadGetInterrupt(self uintptr, interruptReason *int32) uintptr
	//c0:slot 16
	DownloadGetState(self uintptr, downloadState *int32) uintptr
	//c0:slot 22
	Env10CreateCompositionWithOpts(self uintptr, parentWindow uintptr, options unsafe.Pointer, handler uintptr) uintptr
	//c0:slot 20
	Env10CreateControllerOptions(self uintptr, value unsafe.Pointer) uintptr
	//c0:slot 8
	Env2CreateWebResourceRequest(self uintptr, uri *uint16, method *uint16, postData uintptr, headers *uint16, value unsafe.Pointer) uintptr
	//c0:slot 9
	EnvCreateCompositionController(self uintptr, parentWindow uintptr, handler uintptr) uintptr
	//c0:slot 10
	EnvCreatePointerInfo(self uintptr, value unsafe.Pointer) uintptr
	//c0:slot 4
	EnvCreateWebResourceResponse(self uintptr, content uintptr, statusCode uintptr, reasonPhrase *uint16, headers *uint16, response unsafe.Pointer) uintptr
	//c0:slot 5
	MessageTryGetString(self uintptr, value **uint16) uintptr
	//c0:slot 5
	MoveFocusPutHandled(self uintptr, value uintptr)
	//c0:slot 5
	NavigationGetNavigationId(self uintptr, navigationId *uint64)
	//c0:slot 4
	NavigationGetWebErrorStatus(self uintptr, webErrorStatus *int32)
	//c0:slot 12
	NavigationStartingGetKind(self uintptr, value *int32) uintptr
	//c0:slot 9
	NavigationStartingGetNavigationId(self uintptr, navigationId *uint64)
	//c0:slot 8
	NavigationStartingPutCancel(self uintptr, cancel uintptr)
	//c0:slot 4
	PermissionGetKind(self uintptr, kind *int32) uintptr
	//c0:slot 12
	PermissionPutSavesInProfile(self uintptr, value uintptr)
	//c0:slot 7
	PermissionPutState(self uintptr, state uintptr)
	//c0:slot 14
	PointerPutDisplayRect(self uintptr, displayRect Rect)
	//c0:slot 12
	PointerPutPointerDeviceRect(self uintptr, pointerDeviceRect Rect)
	//c0:slot 52
	PointerPutTouchContact(self uintptr, touchContact Rect)
	//c0:slot 54
	PointerPutTouchContactRaw(self uintptr, touchContactRaw Rect)
	//c0:slot 5
	ProcessFailedGetExitCode(self uintptr, exitCode *int32)
	//c0:slot 3
	ProcessFailedGetKind(self uintptr, value *int32)
	//c0:slot 4
	ProcessFailedGetReason(self uintptr, reason *int32)
	//c0:slot 7
	ResourceArgsGetContext(self uintptr, context *int32)
	//c0:slot 3
	ResourceArgsGetRequest(self uintptr, request unsafe.Pointer) uintptr
	//c0:slot 5
	ResourceArgsPutResponse(self uintptr, response uintptr)
	//c0:slot 30
	SettingsPutIsPinchZoomEnabled(self uintptr, value uintptr)
	//c0:slot 4
	SettingsPutIsScriptEnabled(self uintptr, isScriptEnabled uintptr)
	//c0:slot 10
	SettingsPutIsStatusBarEnabled(self uintptr, isStatusBarEnabled uintptr)
	//c0:slot 32
	SettingsPutIsSwipeNavigationEnabled(self uintptr, value uintptr)
	//c0:slot 18
	SettingsPutIsZoomControlEnabled(self uintptr, enabled uintptr)
	//c0:slot 22
	SettingsPutUserAgent(self uintptr, value *uint16)
	//c0:slot 123
	Web22AddWebResourceRequestedFilterWithRequestSourceKinds(self uintptr, uri *uint16, resourceContext uintptr, requestSourceKinds uintptr)
	//c0:slot 63
	Web2NavigateWithWebResourceRequest(self uintptr, request uintptr) uintptr
	//c0:slot 83
	Web8GetIsMuted(self uintptr, value *int32) uintptr
	//c0:slot 84
	Web8PutIsMuted(self uintptr, value uintptr)
	//c0:slot 27
	WebAddScriptOnDocumentCreated(self uintptr, javaScript *uint16, handler uintptr) uintptr
	//c0:slot 57
	WebAddWebResourceRequestedFilter(self uintptr, uri *uint16, resourceContext uintptr)
	//c0:slot 36
	WebCallDevTools(self uintptr, methodName *uint16, parametersAsJson *uint16, handler uintptr) uintptr
	//c0:slot 29
	WebExecuteScript(self uintptr, javaScript *uint16, handler uintptr)
	//c0:slot 3
	WebGetSettings(self uintptr, settings unsafe.Pointer)
	//c0:slot 5
	WebNavigate(self uintptr, uri *uint16) uintptr
	//c0:slot 6
	WebNavigateToString(self uintptr, htmlContent *uint16) uintptr
	//c0:slot 31
	WebReload(self uintptr) uintptr
	//c0:slot 28
	WebRemoveScriptOnDocumentCreated(self uintptr, id *uint16)
	//c0:slot 43
	WebStop(self uintptr)
}

// The composition controller's input reenters: WebView2 may call the app's handlers.
//
//c0:com
type compositionInput interface {
	//c0:slot 5
	CompSendMouseInput(self uintptr, eventKind uintptr, virtualKeys uintptr, mouseData uintptr, point Point) uintptr
}
