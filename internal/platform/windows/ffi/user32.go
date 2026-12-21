//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// The functions of user32.dll reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:c
type user32Calls interface {
	//c0:fn procActivateKeyboardLayout.Addr()
	ActivateKeyboardLayout(hkl uintptr, klfSetForProcess uintptr) uintptr
	//c0:fn procAllowSetForegroundWindow.Addr()
	AllowSetForegroundWindow(pid uintptr)
	//c0:fn procAttachThreadInput.Addr()
	AttachThreadInput(own uintptr, other uintptr, a2 uintptr)
	//c0:fn procBeginPaint.Addr()
	BeginPaint(hwnd uintptr, ps unsafe.Pointer)
	//c0:fn procBringWindowToTop.Addr()
	BringWindowToTop(hwnd uintptr)
	//c0:fn procCallNextHookEx.Addr()
	CallNextHookEx(a0 uintptr, nCode uintptr, wParam uintptr, lParam uintptr) uintptr
	//c0:fn procChangeWindowMessageFilterEx.Addr()
	ChangeWindowMessageFilterEx(hwnd uintptr, taskbarButtonCreated uintptr, msgfltAllow uintptr, a3 uintptr)
	//c0:fn procCloseClipboard.Addr()
	CloseClipboard()
	//c0:fn procCloseGestureInfoHandle.Addr()
	CloseGestureInfoHandle(lParam uintptr)
	//c0:fn procCopyAcceleratorTableW.Addr()
	CopyAcceleratorTableW(accelerators uintptr, table unsafe.Pointer, a2 uintptr) uintptr
	//c0:fn procCreateAcceleratorTableW.Addr()
	CreateAcceleratorTableW(table unsafe.Pointer, a1 uintptr) uintptr
	//c0:fn procCreateMenu.Addr()
	CreateMenu() uintptr
	//c0:fn procCreatePopupMenu.Addr()
	CreatePopupMenu() uintptr
	//c0:fn ProcDefWindowProcW.Addr()
	DefWindowProcW(hwnd uintptr, message uintptr, wParam uintptr, lParam uintptr) uintptr
	//c0:fn procDeleteMenu.Addr()
	DeleteMenu(menu uintptr, pos uintptr, mfByPosition uintptr)
	//c0:fn procDestroyAcceleratorTable.Addr()
	DestroyAcceleratorTable(accelerators uintptr)
	//c0:fn procDestroyMenu.Addr()
	DestroyMenu(menu uintptr)
	//c0:fn procDestroyWindow.Addr()
	DestroyWindow(hwnd uintptr)
	//c0:fn procDispatchMessageW.Addr()
	DispatchMessageW(m unsafe.Pointer)
	//c0:fn ProcDisplayConfigGetDeviceInfo.Addr()
	DisplayConfigGetDeviceInfo(adv unsafe.Pointer) uintptr
	//c0:fn procDrawMenuBar.Addr()
	DrawMenuBar(hwnd uintptr)
	//c0:fn procEndMenu.Addr()
	EndMenu()
	//c0:fn procEndPaint.Addr()
	EndPaint(hwnd uintptr, ps unsafe.Pointer)
	//c0:fn procEnumChildWindows.Addr()
	EnumChildWindows(hwnd uintptr, frameChildCallback uintptr, query unsafe.Pointer)
	//c0:fn procEnumDisplayMonitors.Addr()
	EnumDisplayMonitors(a0 uintptr, a1 uintptr, monitorFound uintptr, a3 uintptr)
	//c0:fn procEnumDisplaySettingsW.Addr()
	EnumDisplaySettingsW(device *uint16, currentSettings uintptr, mode unsafe.Pointer) uintptr
	//c0:fn procEnumWindows.Addr()
	EnumWindows(callback uintptr, a1 uintptr)
	//c0:fn procFindWindowExW.Addr()
	FindWindowExW(parent uintptr, child uintptr, a2 *uint16, a3 uintptr) uintptr
	//c0:fn procFindWindowW.Addr()
	FindWindowW(a0 *uint16, a1 *uint16) uintptr
	//c0:fn procGetClipboardData.Addr()
	GetClipboardData(cfHDrop uintptr) uintptr
	//c0:fn ProcGetDisplayConfigBufferSizes.Addr()
	GetDisplayConfigBufferSizes(qdcOnlyActivePaths uintptr, numPaths *uint32, numModes *uint32) uintptr
	//c0:fn procGetDlgItem.Addr()
	GetDlgItem(dlg uintptr, fileName uintptr) uintptr
	//c0:fn procGetMenu.Addr()
	GetMenu(hwnd uintptr) uintptr
	//c0:fn procGetMenuItemCount.Addr()
	GetMenuItemCount(bar2 uintptr) uintptr
	//c0:fn procGetMenuItemInfoW.Addr()
	GetMenuItemInfoW(m uintptr, i uintptr, a2 uintptr, mi unsafe.Pointer)
	//c0:fn procGetMenuStringW.Addr()
	GetMenuStringW(menu uintptr, i uintptr, buf *uint16, a3 uintptr, mfByPosition uintptr)
	//c0:fn procGetMessageW.Addr()
	GetMessageW(m unsafe.Pointer, a1 uintptr, a2 uintptr, a3 uintptr) uintptr
	//c0:fn procGetWindowTextLengthW.Addr()
	GetWindowTextLengthW(hwnd uintptr) uintptr
	//c0:fn procGetWindowTextW.Addr()
	GetWindowTextW(hwnd uintptr, buf *uint16, a2 uintptr) uintptr
	//c0:fn procInsertMenuItemW.Addr()
	InsertMenuItemW(menu uintptr, pos uintptr, a2 uintptr, mi unsafe.Pointer)
	//c0:fn procLoadKeyboardLayoutW.Addr()
	LoadKeyboardLayoutW(klid *uint16, klfNoTellShell uintptr) uintptr
	//c0:fn procPeekMessageW.Addr()
	PeekMessageW(m unsafe.Pointer, a1 uintptr, a2 uintptr, a3 uintptr, pmNoRemove uintptr) uintptr
	//c0:fn procPrintWindow.Addr()
	PrintWindow(hwnd uintptr, mem uintptr, clientOnly uintptr) uintptr
	//c0:fn ProcQueryDisplayConfig.Addr()
	QueryDisplayConfig(qdcOnlyActivePaths uintptr, numPaths *uint32, paths unsafe.Pointer, numModes *uint32, modes unsafe.Pointer, a5 uintptr) uintptr
	//c0:fn procRegisterPowerSettingNotification.Addr()
	RegisterPowerSettingNotification(hwnd uintptr, guidBatteryPercentage unsafe.Pointer, deviceNotifyWindowHandle uintptr) uintptr
	//c0:fn procRegisterRawInputDevices.Addr()
	RegisterRawInputDevices(registration unsafe.Pointer, a1 uintptr, a2 uintptr) uintptr
	//c0:fn ProcRegisterSuspendResumeNotification.Addr()
	RegisterSuspendResumeNotification(hwnd uintptr, deviceNotifyWindowHandle uintptr) uintptr
	//c0:fn procReleaseCapture.Addr()
	ReleaseCapture()
	//c0:fn procSendMessageW.Addr()
	SendMessageW(hwnd uintptr, msg uintptr, wParam uintptr, lParam uintptr) uintptr
	//c0:fn procSetCapture.Addr()
	SetCapture(hwnd uintptr)
	//c0:fn procSetCursorPos.Addr()
	SetCursorPos(x uintptr, y uintptr)
	//c0:fn procSetFocus.Addr()
	SetFocus(hwnd uintptr)
	//c0:fn procSetForegroundWindow.Addr()
	SetForegroundWindow(hwnd uintptr)
	//c0:fn procSetGestureConfig.Addr()
	SetGestureConfig(hwnd uintptr, a1 uintptr, a2 uintptr, configs unsafe.Pointer, a4 uintptr)
	//c0:fn procSetKeyboardState.Addr()
	SetKeyboardState(saved unsafe.Pointer)
	//c0:fn procSetLayeredWindowAttributes.Addr()
	SetLayeredWindowAttributes(hwnd uintptr, a1 uintptr, a2 uintptr, lwaAlpha uintptr)
	//c0:fn procSetMenu.Addr()
	SetMenu(hwnd uintptr, bar uintptr)
	//c0:fn procSetMenuItemInfoW.Addr()
	SetMenuItemInfoW(menu uintptr, pos uintptr, a2 uintptr, mi unsafe.Pointer)
	//c0:fn procSetProcessDpiAwarenessContext.Addr()
	SetProcessDpiAwarenessContext(perMonitorAwareV2 uintptr)
	//c0:fn procSetWinEventHook.Addr()
	SetWinEventHook(eventObjectLocationChange uintptr, eventObjectLocationChange2 uintptr, a2 uintptr, frontmostEvent uintptr, pid uintptr, a5 uintptr, winEventOutOfContext uintptr) uintptr
	//c0:fn ProcSetWindowDisplayAffinity.Addr()
	SetWindowDisplayAffinity(hwnd uintptr, affinity uintptr) uintptr
	//c0:fn procSetWindowLongPtrW.Addr()
	SetWindowLongPtrW(hwnd uintptr, gwlStyle uintptr, next uintptr)
	//c0:fn procSetWindowPlacement.Addr()
	SetWindowPlacement(hwnd uintptr, savedPlace unsafe.Pointer)
	//c0:fn procSetWindowPos.Addr()
	SetWindowPos(hwnd uintptr, hwndTopmost uintptr, left uintptr, top uintptr, cx uintptr, cy uintptr, flags uintptr)
	//c0:fn procSetWindowRgn.Addr()
	SetWindowRgn(hwnd uintptr, region uintptr, a2 uintptr) uintptr
	//c0:fn procSetWindowTextW.Addr()
	SetWindowTextW(hwnd uintptr, a1 *uint16)
	//c0:fn procSetWindowsHookExW.Addr()
	SetWindowsHookExW(whMouseLL uintptr, a1 uintptr, inst uintptr, a3 uintptr) uintptr
	//c0:fn procShowWindow.Addr()
	ShowWindow(hwnd uintptr, swHide uintptr)
	//c0:fn procSystemParametersInfoW.Addr()
	SystemParametersInfoW(action uintptr, size uintptr, animation unsafe.Pointer, a3 uintptr) uintptr
	//c0:fn procTrackPopupMenuEx.Addr()
	TrackPopupMenuEx(menu uintptr, flags uintptr, x uintptr, y uintptr, hwnd uintptr, params uintptr) uintptr
	//c0:fn procTranslateMessage.Addr()
	TranslateMessage(m unsafe.Pointer)
	//c0:fn procUnhookWinEvent.Addr()
	UnhookWinEvent(frontmostFront uintptr)
	//c0:fn procUnhookWindowsHookEx.Addr()
	UnhookWindowsHookEx(hook uintptr)
	//c0:fn procUnloadKeyboardLayout.Addr()
	UnloadKeyboardLayout(hkl uintptr)
	//c0:fn procUnregisterClassW.Addr()
	UnregisterClassW(name *uint16, instance uintptr)
	//c0:fn procUnregisterHotKey.Addr()
	UnregisterHotKey(hwnd uintptr, probe uintptr)
	//c0:fn procUnregisterPowerSettingNotification.Addr()
	UnregisterPowerSettingNotification(batteryNotification uintptr)
	//c0:fn ProcUnregisterSuspendResumeNotification.Addr()
	UnregisterSuspendResumeNotification(suspendResumeNotification uintptr)
	//c0:fn procKeybdEvent.Addr()
	KeybdEvent(vkEscape uintptr, scan uintptr, keyUp uintptr, a3 uintptr)
	//c0:fn procMouseEvent.Addr()
	MouseEvent(leftUp uintptr, a1 uintptr, a2 uintptr, data uintptr, a4 uintptr)
	//c0:fn procEnumDisplayDevicesW.Addr()
	EnumDisplayDevicesW(device *uint16, index uintptr, dd unsafe.Pointer, flags uintptr) uintptr
}

// The functions of user32.dll reenter: they may run Go on the calling goroutine, or no one has shown they cannot. Their last error is returned after their result.
//
//c0:c errno
type user32CallsErrno interface {
	//c0:fn procCreateDesktopW.Addr()
	CreateDesktopW(a0 *uint16, a1 uintptr, a2 uintptr, a3 uintptr, genericAll uintptr, a5 uintptr) uintptr
	//c0:fn procCreateWindowExW.Addr()
	CreateWindowExW(ex uintptr, className *uint16, a2 *uint16, style uintptr, cwUseDefault uintptr, cwUseDefault2 uintptr, width uintptr, height uintptr, hwnd uintptr, a9 uintptr, instance uintptr, a11 uintptr) uintptr
	//c0:fn procCreateWindowStationW.Addr()
	CreateWindowStationW(name *uint16, a1 uintptr, genericAll uintptr, a3 uintptr) uintptr
	//c0:fn procEmptyClipboard.Addr()
	EmptyClipboard() uintptr
	//c0:fn procEnumClipboardFormats.Addr()
	EnumClipboardFormats(format uintptr) uintptr
	//c0:fn procOpenClipboard.Addr()
	OpenClipboard(hwnd uintptr) uintptr
	//c0:fn procRegisterClassExW.Addr()
	RegisterClassExW(wc unsafe.Pointer) uintptr
	//c0:fn procRegisterHotKey.Addr()
	RegisterHotKey(hwnd uintptr, probe uintptr, a2 uintptr, vk uintptr) uintptr
	//c0:fn procSendMessageTimeoutW.Addr()
	SendMessageTimeoutW(hwnd uintptr, a1 uintptr, a2 uintptr, buf *uint16, smtoAbortIfHung uintptr, a5 uintptr, result *uintptr) uintptr
	//c0:fn procSetClipboardData.Addr()
	SetClipboardData(format uintptr, h uintptr) uintptr
	//c0:fn procSetParent.Addr()
	SetParent(hwnd uintptr, hwnd2 uintptr) uintptr
	//c0:fn procSetProcessWindowStation.Addr()
	SetProcessWindowStation(station uintptr) uintptr
	//c0:fn procSetThreadDesktop.Addr()
	SetThreadDesktop(desktop uintptr) uintptr
}

// Leaves: posting a message, invalidating a region, setting a timer or the cursor and loading or freeing icons and device contexts send no message to a window.
//
//c0:c noreenter
type user32Posts interface {
	//c0:fn procClipCursor.Addr()
	ClipCursor(box unsafe.Pointer) uintptr
	//c0:fn procCreateIconIndirect.Addr()
	CreateIconIndirect(info unsafe.Pointer) uintptr
	//c0:fn procDestroyCursor.Addr()
	DestroyCursor(h uintptr)
	//c0:fn procDestroyIcon.Addr()
	DestroyIcon(icon uintptr)
	//c0:fn procDrawTextW.Addr()
	DrawTextW(dc uintptr, text *uint16, a2 uintptr, box unsafe.Pointer, a4 uintptr)
	//c0:fn ProcGetDC.Addr()
	GetDC(hwnd uintptr) uintptr
	//c0:fn procGetIconInfo.Addr()
	GetIconInfo(icon uintptr, info unsafe.Pointer) uintptr
	//c0:fn procInvalidateRect.Addr()
	InvalidateRect(hwnd uintptr, a1 uintptr, a2 uintptr)
	//c0:fn procKillTimer.Addr()
	KillTimer(hwnd uintptr, longPressTimer uintptr)
	//c0:fn procLoadCursorW.Addr()
	LoadCursorW(a0 uintptr, idcArrow uintptr) uintptr
	//c0:fn procLoadIconW.Addr()
	LoadIconW(instance uintptr, appIcon uintptr) uintptr
	//c0:fn procLoadImageW.Addr()
	LoadImageW(instance uintptr, appIcon uintptr, imageIcon uintptr, a3 uintptr, a4 uintptr, a5 uintptr) uintptr
	//c0:fn procPostQuitMessage.Addr()
	PostQuitMessage(code uintptr)
	//c0:fn procPostThreadMessageW.Addr()
	PostThreadMessageW(threadID uintptr, wmQuit uintptr, a2 uintptr, a3 uintptr)
	//c0:fn procReleaseDC.Addr()
	ReleaseDC(hwnd uintptr, dc uintptr) uintptr
	//c0:fn procSetCursor.Addr()
	SetCursor(cursor uintptr) uintptr
	//c0:fn procSetTimer.Addr()
	SetTimer(hwnd uintptr, caretTimer uintptr, passMillis uintptr, a3 uintptr) uintptr
	//c0:fn procShowCursor.Addr()
	ShowCursor(a0 uintptr) uintptr
	//c0:fn procTrackMouseEvent.Addr()
	TrackMouseEvent(t unsafe.Pointer)
}

// Leaves: posting a message, invalidating a region, setting a timer or the cursor and loading or freeing icons and device contexts send no message to a window. Their last error is returned after their result.
//
//c0:c noreenter errno
type user32PostsErrno interface {
	//c0:fn procPostMessageW.Addr()
	PostMessageW(hwnd uintptr, wmClose uintptr, mkLButton uintptr, at uintptr) uintptr
}

// Leaves: reading window, input, monitor and keyboard state sends no message to a window, so no window procedure runs.
//
//c0:c noreenter
type user32Queries interface {
	//c0:fn procAdjustWindowRect.Addr()
	AdjustWindowRect(frame unsafe.Pointer, style uintptr, a2 uintptr)
	//c0:fn procAdjustWindowRectEx.Addr()
	AdjustWindowRectEx(frame unsafe.Pointer, style uintptr, a2 uintptr, ex uintptr)
	//c0:fn ProcAdjustWindowRectExForDpi.Addr()
	AdjustWindowRectExForDpi(frame unsafe.Pointer, style uintptr, a2 uintptr, ex uintptr, dpi uintptr)
	//c0:fn procClientToScreen.Addr()
	ClientToScreen(hwnd uintptr, at unsafe.Pointer) uintptr
	//c0:fn procGetAncestor.Addr()
	GetAncestor(hwnd uintptr, gaRoot uintptr) uintptr
	//c0:fn procGetAsyncKeyState.Addr()
	GetAsyncKeyState(vk uintptr) uintptr
	//c0:fn procGetCapture.Addr()
	GetCapture() uintptr
	//c0:fn procGetCaretBlinkTime.Addr()
	GetCaretBlinkTime() uintptr
	//c0:fn procGetClassNameW.Addr()
	GetClassNameW(hwnd uintptr, class *uint16, a2 uintptr) uintptr
	//c0:fn procGetClientRect.Addr()
	GetClientRect(hwnd uintptr, client unsafe.Pointer) uintptr
	//c0:fn procGetClipCursor.Addr()
	GetClipCursor(prior unsafe.Pointer) uintptr
	//c0:fn procGetClipboardFormatNameW.Addr()
	GetClipboardFormatNameW(format uintptr, name *uint16, a2 uintptr) uintptr
	//c0:fn procGetClipboardSequenceNumber.Addr()
	GetClipboardSequenceNumber() uintptr
	//c0:fn procGetCursorPos.Addr()
	GetCursorPos(at unsafe.Pointer) uintptr
	//c0:fn procGetDoubleClickTime.Addr()
	GetDoubleClickTime() uintptr
	//c0:fn procGetDpiForSystem.Addr()
	GetDpiForSystem() uintptr
	//c0:fn procGetDpiForWindow.Addr()
	GetDpiForWindow(hwnd uintptr) uintptr
	//c0:fn procGetFocus.Addr()
	GetFocus() uintptr
	//c0:fn procGetForegroundWindow.Addr()
	GetForegroundWindow() uintptr
	//c0:fn procGetGUIThreadInfo.Addr()
	GetGUIThreadInfo(thread uintptr, info unsafe.Pointer)
	//c0:fn procGetGestureInfo.Addr()
	GetGestureInfo(lParam uintptr, gi unsafe.Pointer) uintptr
	//c0:fn procGetKeyState.Addr()
	GetKeyState(vk uintptr) uintptr
	//c0:fn procGetKeyboardLayout.Addr()
	GetKeyboardLayout(a0 uintptr) uintptr
	//c0:fn procGetKeyboardLayoutList.Addr()
	GetKeyboardLayoutList(n uintptr, enabled *uintptr) uintptr
	//c0:fn procGetKeyboardLayoutNameW.Addr()
	GetKeyboardLayoutNameW(name *uint16) uintptr
	//c0:fn procGetKeyboardState.Addr()
	GetKeyboardState(saved unsafe.Pointer) uintptr
	//c0:fn procGetLastInputInfo.Addr()
	GetLastInputInfo(info unsafe.Pointer) uintptr
	//c0:fn procGetMessageExtraInfo.Addr()
	GetMessageExtraInfo() uintptr
	//c0:fn procGetMessagePos.Addr()
	GetMessagePos() uintptr
	//c0:fn procGetMessageTime.Addr()
	GetMessageTime() uintptr
	//c0:fn procGetMonitorInfoW.Addr()
	GetMonitorInfoW(monitor uintptr, mi unsafe.Pointer) uintptr
	//c0:fn procGetParent.Addr()
	GetParent(child uintptr) uintptr
	//c0:fn procGetPointerDeviceRects.Addr()
	GetPointerDeviceRects(sourceDevice uintptr, device unsafe.Pointer, display unsafe.Pointer)
	//c0:fn procGetPointerInfo.Addr()
	GetPointerInfo(id uintptr, pointerInfo unsafe.Pointer) uintptr
	//c0:fn procGetPointerPenInfo.Addr()
	GetPointerPenInfo(id uintptr, pen unsafe.Pointer) uintptr
	//c0:fn procGetPointerPenInfoHistory.Addr()
	GetPointerPenInfoHistory(id uintptr, count *uint32, history unsafe.Pointer) uintptr
	//c0:fn procGetPointerTouchInfo.Addr()
	GetPointerTouchInfo(id uintptr, info unsafe.Pointer) uintptr
	//c0:fn procGetPointerType.Addr()
	GetPointerType(id uintptr, kind *uint32) uintptr
	//c0:fn procGetRawInputData.Addr()
	GetRawInputData(handle uintptr, input uintptr, raw unsafe.Pointer, size *uint32, a4 uintptr) uintptr
	//c0:fn procGetSysColor.Addr()
	GetSysColor(nIndex uintptr) uintptr
	//c0:fn procGetSystemMetrics.Addr()
	GetSystemMetrics(smCXDoubleClk uintptr) uintptr
	//c0:fn ProcGetSystemMetricsForDpi.Addr()
	GetSystemMetricsForDpi(smCxPaddedBorder uintptr, dpi uintptr) uintptr
	//c0:fn procGetWindow.Addr()
	GetWindow(at uintptr, gwOwner uintptr) uintptr
	//c0:fn procGetWindowDisplayAffinity.Addr()
	GetWindowDisplayAffinity(hwnd uintptr, got *uint32) uintptr
	//c0:fn procGetWindowLongPtrW.Addr()
	GetWindowLongPtrW(hwnd uintptr, gwlStyle uintptr) uintptr
	//c0:fn procGetWindowPlacement.Addr()
	GetWindowPlacement(hwnd uintptr, savedPlace unsafe.Pointer) uintptr
	//c0:fn procGetWindowRgnBox.Addr()
	GetWindowRgnBox(child uintptr, region unsafe.Pointer)
	//c0:fn procGetWindowThreadProcessId.Addr()
	GetWindowThreadProcessId(fg uintptr, pid *uint32) uintptr
	//c0:fn procIsChild.Addr()
	IsChild(hwnd uintptr, hwnd2 uintptr) uintptr
	//c0:fn procIsClipboardFormatAvailable.Addr()
	IsClipboardFormatAvailable(cf uintptr) uintptr
	//c0:fn procIsIconic.Addr()
	IsIconic(hwnd uintptr) uintptr
	//c0:fn procIsWindow.Addr()
	IsWindow(hwnd uintptr) uintptr
	//c0:fn procIsWindowVisible.Addr()
	IsWindowVisible(hwnd uintptr) uintptr
	//c0:fn procIsZoomed.Addr()
	IsZoomed(hwnd uintptr) uintptr
	//c0:fn ProcMBGetString.Addr()
	MBGetString(a0 uintptr) uintptr
	//c0:fn procMapVirtualKeyExW.Addr()
	MapVirtualKeyExW(scan uintptr, scanToVirtualKey uintptr, layout uintptr) uintptr
	//c0:fn procMapVirtualKeyW.Addr()
	MapVirtualKeyW(k uintptr, mapvkVKToChar uintptr) uintptr
	//c0:fn procMapWindowPoints.Addr()
	MapWindowPoints(hwnd uintptr, hwnd2 uintptr, at unsafe.Pointer, a3 uintptr)
	//c0:fn procMonitorFromRect.Addr()
	MonitorFromRect(bounds unsafe.Pointer, monitorDefaultNear uintptr) uintptr
	//c0:fn procMonitorFromWindow.Addr()
	MonitorFromWindow(hwnd uintptr, monitorDefaultNear uintptr) uintptr
	//c0:fn procRegisterWindowMessageW.Addr()
	RegisterWindowMessageW(a0 *uint16) uintptr
	//c0:fn procScreenToClient.Addr()
	ScreenToClient(hwnd uintptr, at unsafe.Pointer) uintptr
	//c0:fn procToUnicodeEx.Addr()
	ToUnicodeEx(vk uintptr, scan uintptr, state *byte, chars *uint16, a4 uintptr, keepKeyboardState uintptr, layout uintptr) uintptr
	//c0:fn procWindowFromPoint.Addr()
	WindowFromPoint(pt Point) uintptr
	//c0:fn procGetShellWindow.Addr()
	GetShellWindow() uintptr
	//c0:fn procGetActiveWindow.Addr()
	GetActiveWindow() uintptr
	//c0:fn procGetRawInputDeviceList.Addr()
	GetRawInputDeviceList(list unsafe.Pointer, count *uint32, size uintptr) uintptr
	//c0:fn procGetRawInputDeviceInfoW.Addr()
	GetRawInputDeviceInfoW(device uintptr, command uintptr, data unsafe.Pointer, size *uint32) uintptr
}

// Leaves: reading window, input, monitor and keyboard state sends no message to a window, so no window procedure runs. Their last error is returned after their result.
//
//c0:c noreenter errno
type user32QueriesErrno interface {
	//c0:fn procGetRegisteredRawInputDevices.Addr()
	GetRegisteredRawInputDevices(devices unsafe.Pointer, count *uint32, size uintptr) uintptr
	//c0:fn procGetWindowRect.Addr()
	GetWindowRect(hwnd uintptr, outer unsafe.Pointer) uintptr
	//c0:fn procRegisterClipboardFormatW.Addr()
	RegisterClipboardFormatW(name *uint16) uintptr
}
