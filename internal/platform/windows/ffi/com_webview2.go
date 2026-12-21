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
	AcceleratorArgsGetKeyEventKind(self uintptr, kind *uint32) uintptr
	//c0:slot 5
	AcceleratorArgsGetLParam(self uintptr, lParam *int32) uintptr
	//c0:slot 4
	AcceleratorArgsGetVirtualKey(self uintptr, key *uint32) uintptr
	//c0:slot 8
	AcceleratorArgsPutHandled(self uintptr, a0 uintptr)
	//c0:slot 1
	ComAddRef(self uintptr)
	//c0:slot 0
	ComQueryInterface(self uintptr, iid unsafe.Pointer, info unsafe.Pointer) uintptr
	//c0:slot 2
	ComRelease(self uintptr) uintptr
	//c0:slot 7
	CompGetCursor(self uintptr, cursor *uintptr) uintptr
	//c0:slot 4
	CompPutRootVisualTarget(self uintptr, inner uintptr) uintptr
	//c0:slot 6
	CompSendPointerInput(self uintptr, kind uintptr, p uintptr) uintptr
	//c0:slot 24
	ControllerClose(self uintptr)
	//c0:slot 25
	ControllerGetCoreWebView2(self uintptr, web unsafe.Pointer)
	//c0:slot 7
	ControllerGetZoomFactor(self uintptr, zoom *float64) uintptr
	//c0:slot 12
	ControllerMoveFocus(self uintptr, programmatic uintptr)
	//c0:slot 23
	ControllerNotifyParentPositionChanged(self uintptr)
	//c0:slot 6
	ControllerOptionsPutIsInPrivateModeEnabled(self uintptr, a0 uintptr) uintptr
	//c0:slot 6
	ControllerPutBounds(self uintptr, rect Rect)
	//c0:slot 27
	ControllerPutDefaultBackgroundColor(self uintptr, color uintptr)
	//c0:slot 4
	ControllerPutIsVisible(self uintptr, a0 uintptr)
	//c0:slot 29
	ControllerPutRasterizationScale(self uintptr, a0 float64)
	//c0:slot 31
	ControllerPutShouldDetectMonitorScaleChanges(self uintptr, a0 uintptr)
	//c0:slot 3
	DownloadArgsGetOperation(self uintptr, op unsafe.Pointer) uintptr
	//c0:slot 5
	DownloadArgsPutCancel(self uintptr, a0 uintptr)
	//c0:slot 9
	DownloadArgsPutHandled(self uintptr, a0 uintptr) uintptr
	//c0:slot 7
	DownloadArgsPutResultPath(self uintptr, a0 *uint16) uintptr
	//c0:slot 18
	DownloadCancel(self uintptr)
	//c0:slot 13
	DownloadGetBytes(self uintptr, bytes *int64) uintptr
	//c0:slot 17
	DownloadGetInterrupt(self uintptr, reason *int32) uintptr
	//c0:slot 16
	DownloadGetState(self uintptr, state *int32) uintptr
	//c0:slot 22
	Env10CreateCompositionWithOpts(self uintptr, hwnd uintptr, options unsafe.Pointer, h uintptr) uintptr
	//c0:slot 20
	Env10CreateControllerOptions(self uintptr, options unsafe.Pointer) uintptr
	//c0:slot 8
	Env2CreateWebResourceRequest(self uintptr, a0 *uint16, a1 *uint16, a2 uintptr, a3 *uint16, request unsafe.Pointer) uintptr
	//c0:slot 9
	EnvCreateCompositionController(self uintptr, hwnd uintptr, h uintptr) uintptr
	//c0:slot 10
	EnvCreatePointerInfo(self uintptr, p unsafe.Pointer) uintptr
	//c0:slot 4
	EnvCreateWebResourceResponse(self uintptr, s uintptr, status uintptr, a2 *uint16, a3 *uint16, resource unsafe.Pointer) uintptr
	//c0:slot 5
	MessageTryGetString(self uintptr, p **uint16) uintptr
	//c0:slot 5
	MoveFocusPutHandled(self uintptr, a0 uintptr)
	//c0:slot 5
	NavigationGetNavigationId(self uintptr, id *uint64)
	//c0:slot 4
	NavigationGetWebErrorStatus(self uintptr, status *int32)
	//c0:slot 12
	NavigationStartingGetKind(self uintptr, kind *int32) uintptr
	//c0:slot 9
	NavigationStartingGetNavigationId(self uintptr, id *uint64)
	//c0:slot 8
	NavigationStartingPutCancel(self uintptr, a0 uintptr)
	//c0:slot 4
	PermissionGetKind(self uintptr, kind *int32) uintptr
	//c0:slot 12
	PermissionPutSavesInProfile(self uintptr, a0 uintptr)
	//c0:slot 7
	PermissionPutState(self uintptr, state uintptr)
	//c0:slot 14
	PointerPutDisplayRect(self uintptr, rect Rect)
	//c0:slot 12
	PointerPutPointerDeviceRect(self uintptr, rect Rect)
	//c0:slot 52
	PointerPutTouchContact(self uintptr, rect Rect)
	//c0:slot 54
	PointerPutTouchContactRaw(self uintptr, rect Rect)
	//c0:slot 5
	ProcessFailedGetExitCode(self uintptr, exitCode *int32)
	//c0:slot 3
	ProcessFailedGetKind(self uintptr, kind *int32)
	//c0:slot 4
	ProcessFailedGetReason(self uintptr, reason *int32)
	//c0:slot 7
	ResourceArgsGetContext(self uintptr, context *int32)
	//c0:slot 3
	ResourceArgsGetRequest(self uintptr, request unsafe.Pointer) uintptr
	//c0:slot 5
	ResourceArgsPutResponse(self uintptr, resource uintptr)
	//c0:slot 30
	SettingsPutIsPinchZoomEnabled(self uintptr, a0 uintptr)
	//c0:slot 4
	SettingsPutIsScriptEnabled(self uintptr, a0 uintptr)
	//c0:slot 10
	SettingsPutIsStatusBarEnabled(self uintptr, a0 uintptr)
	//c0:slot 32
	SettingsPutIsSwipeNavigationEnabled(self uintptr, a0 uintptr)
	//c0:slot 18
	SettingsPutIsZoomControlEnabled(self uintptr, a0 uintptr)
	//c0:slot 22
	SettingsPutUserAgent(self uintptr, a0 *uint16)
	//c0:slot 123
	Web22AddWebResourceRequestedFilterWithRequestSourceKinds(self uintptr, a0 *uint16, webResourceContextAll uintptr, allSources uintptr)
	//c0:slot 63
	Web2NavigateWithWebResourceRequest(self uintptr, request uintptr) uintptr
	//c0:slot 83
	Web8GetIsMuted(self uintptr, muted *int32) uintptr
	//c0:slot 84
	Web8PutIsMuted(self uintptr, a0 uintptr)
	//c0:slot 27
	WebAddScriptOnDocumentCreated(self uintptr, a0 *uint16, h uintptr) uintptr
	//c0:slot 57
	WebAddWebResourceRequestedFilter(self uintptr, a0 *uint16, webResourceContextAll uintptr)
	//c0:slot 36
	WebCallDevTools(self uintptr, a0 *uint16, a1 *uint16, h uintptr) uintptr
	//c0:slot 29
	WebExecuteScript(self uintptr, a0 *uint16, executed uintptr)
	//c0:slot 3
	WebGetSettings(self uintptr, settings unsafe.Pointer)
	//c0:slot 5
	WebNavigate(self uintptr, a0 *uint16) uintptr
	//c0:slot 6
	WebNavigateToString(self uintptr, a0 *uint16) uintptr
	//c0:slot 31
	WebReload(self uintptr) uintptr
	//c0:slot 28
	WebRemoveScriptOnDocumentCreated(self uintptr, a0 *uint16)
	//c0:slot 43
	WebStop(self uintptr)
}

// The composition controller's input reenters: WebView2 may call the app's handlers.
//
//c0:com
type compositionInput interface {
	//c0:slot 5
	CompSendMouseInput(self uintptr, kind uintptr, keys uintptr, data uintptr, at Point) uintptr
}
