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
	ActivateKeyboardLayout(hkl uintptr, flags uintptr) uintptr
	//c0:fn procAllowSetForegroundWindow.Addr()
	AllowSetForegroundWindow(dwProcessId uintptr)
	//c0:fn procAttachThreadInput.Addr()
	AttachThreadInput(idAttach uintptr, idAttachTo uintptr, fAttach uintptr)
	//c0:fn procBeginPaint.Addr()
	BeginPaint(hWnd uintptr, lpPaint unsafe.Pointer)
	//c0:fn procBringWindowToTop.Addr()
	BringWindowToTop(hWnd uintptr)
	//c0:fn procCallNextHookEx.Addr()
	CallNextHookEx(hhk uintptr, nCode uintptr, wParam uintptr, lParam uintptr) uintptr
	//c0:fn procChangeWindowMessageFilterEx.Addr()
	ChangeWindowMessageFilterEx(hwnd uintptr, message uintptr, action uintptr, pChangeFilterStruct uintptr)
	//c0:fn procCloseClipboard.Addr()
	CloseClipboard()
	//c0:fn procCloseGestureInfoHandle.Addr()
	CloseGestureInfoHandle(hGestureInfo uintptr)
	//c0:fn procCopyAcceleratorTableW.Addr()
	CopyAcceleratorTableW(hAccelSrc uintptr, lpAccelDst unsafe.Pointer, cAccelEntries uintptr) uintptr
	//c0:fn procCreateAcceleratorTableW.Addr()
	CreateAcceleratorTableW(paccel unsafe.Pointer, cAccel uintptr) uintptr
	//c0:fn procCreateMenu.Addr()
	CreateMenu() uintptr
	//c0:fn procCreatePopupMenu.Addr()
	CreatePopupMenu() uintptr
	//c0:fn ProcDefWindowProcW.Addr()
	DefWindowProcW(hWnd uintptr, msg uintptr, wParam uintptr, lParam uintptr) uintptr
	//c0:fn procDeleteMenu.Addr()
	DeleteMenu(hMenu uintptr, uPosition uintptr, uFlags uintptr)
	//c0:fn procDestroyAcceleratorTable.Addr()
	DestroyAcceleratorTable(hAccel uintptr)
	//c0:fn procDestroyMenu.Addr()
	DestroyMenu(hMenu uintptr)
	//c0:fn procDestroyWindow.Addr()
	DestroyWindow(hWnd uintptr)
	//c0:fn procDispatchMessageW.Addr()
	DispatchMessageW(lpMsg unsafe.Pointer)
	//c0:fn ProcDisplayConfigGetDeviceInfo.Addr()
	DisplayConfigGetDeviceInfo(requestPacket unsafe.Pointer) uintptr
	//c0:fn procDrawMenuBar.Addr()
	DrawMenuBar(hWnd uintptr)
	//c0:fn procEndMenu.Addr()
	EndMenu()
	//c0:fn procEndPaint.Addr()
	EndPaint(hWnd uintptr, lpPaint unsafe.Pointer)
	//c0:fn procEnumChildWindows.Addr()
	EnumChildWindows(hWndParent uintptr, lpEnumFunc uintptr, lParam unsafe.Pointer)
	//c0:fn procEnumDisplayMonitors.Addr()
	EnumDisplayMonitors(hdc uintptr, lprcClip uintptr, lpfnEnum uintptr, dwData uintptr)
	//c0:fn procEnumDisplaySettingsW.Addr()
	EnumDisplaySettingsW(lpszDeviceName *uint16, iModeNum uintptr, lpDevMode unsafe.Pointer) uintptr
	//c0:fn procEnumWindows.Addr()
	EnumWindows(lpEnumFunc uintptr, lParam uintptr)
	//c0:fn procFindWindowExW.Addr()
	FindWindowExW(hWndParent uintptr, hWndChildAfter uintptr, lpszClass *uint16, lpszWindow uintptr) uintptr
	//c0:fn procFindWindowW.Addr()
	FindWindowW(lpClassName *uint16, lpWindowName *uint16) uintptr
	//c0:fn procGetClipboardData.Addr()
	GetClipboardData(uFormat uintptr) uintptr
	//c0:fn ProcGetDisplayConfigBufferSizes.Addr()
	GetDisplayConfigBufferSizes(flags uintptr, numPathArrayElements *uint32, numModeInfoArrayElements *uint32) uintptr
	//c0:fn procGetDlgItem.Addr()
	GetDlgItem(hDlg uintptr, nIDDlgItem uintptr) uintptr
	//c0:fn procGetMenu.Addr()
	GetMenu(hWnd uintptr) uintptr
	//c0:fn procGetMenuItemCount.Addr()
	GetMenuItemCount(hMenu uintptr) uintptr
	//c0:fn procGetMenuItemInfoW.Addr()
	GetMenuItemInfoW(hmenu uintptr, item uintptr, fByPosition uintptr, lpmii unsafe.Pointer)
	//c0:fn procGetMenuStringW.Addr()
	GetMenuStringW(hMenu uintptr, uIDItem uintptr, lpString *uint16, cchMax uintptr, flags uintptr)
	//c0:fn procGetMessageW.Addr()
	GetMessageW(lpMsg unsafe.Pointer, hWnd uintptr, wMsgFilterMin uintptr, wMsgFilterMax uintptr) uintptr
	//c0:fn procGetWindowTextLengthW.Addr()
	GetWindowTextLengthW(hWnd uintptr) uintptr
	//c0:fn procGetWindowTextW.Addr()
	GetWindowTextW(hWnd uintptr, lpString *uint16, nMaxCount uintptr) uintptr
	//c0:fn procInsertMenuItemW.Addr()
	InsertMenuItemW(hmenu uintptr, item uintptr, fByPosition uintptr, lpmi unsafe.Pointer)
	//c0:fn procLoadKeyboardLayoutW.Addr()
	LoadKeyboardLayoutW(pwszKLID *uint16, flags uintptr) uintptr
	//c0:fn procPeekMessageW.Addr()
	PeekMessageW(lpMsg unsafe.Pointer, hWnd uintptr, wMsgFilterMin uintptr, wMsgFilterMax uintptr, wRemoveMsg uintptr) uintptr
	//c0:fn procPrintWindow.Addr()
	PrintWindow(hwnd uintptr, hdcBlt uintptr, nFlags uintptr) uintptr
	//c0:fn ProcQueryDisplayConfig.Addr()
	QueryDisplayConfig(flags uintptr, numPathArrayElements *uint32, pathArray unsafe.Pointer, numModeInfoArrayElements *uint32, modeInfoArray unsafe.Pointer, currentTopologyId uintptr) uintptr
	//c0:fn procRegisterPowerSettingNotification.Addr()
	RegisterPowerSettingNotification(hRecipient uintptr, powerSettingGuid unsafe.Pointer, flags uintptr) uintptr
	//c0:fn procRegisterRawInputDevices.Addr()
	RegisterRawInputDevices(pRawInputDevices unsafe.Pointer, uiNumDevices uintptr, cbSize uintptr) uintptr
	//c0:fn ProcRegisterSuspendResumeNotification.Addr()
	RegisterSuspendResumeNotification(hRecipient uintptr, flags uintptr) uintptr
	//c0:fn procReleaseCapture.Addr()
	ReleaseCapture()
	//c0:fn procSendMessageW.Addr()
	SendMessageW(hWnd uintptr, msg uintptr, wParam uintptr, lParam uintptr) uintptr
	//c0:fn procSetCapture.Addr()
	SetCapture(hWnd uintptr)
	//c0:fn procSetCursorPos.Addr()
	SetCursorPos(x uintptr, y uintptr)
	//c0:fn procSetFocus.Addr()
	SetFocus(hWnd uintptr)
	//c0:fn procSetForegroundWindow.Addr()
	SetForegroundWindow(hWnd uintptr)
	//c0:fn procSetGestureConfig.Addr()
	SetGestureConfig(hwnd uintptr, dwReserved uintptr, cIDs uintptr, pGestureConfig unsafe.Pointer, cbSize uintptr)
	//c0:fn procSetKeyboardState.Addr()
	SetKeyboardState(lpKeyState unsafe.Pointer)
	//c0:fn procSetLayeredWindowAttributes.Addr()
	SetLayeredWindowAttributes(hwnd uintptr, crKey uintptr, bAlpha uintptr, dwFlags uintptr)
	//c0:fn procSetMenu.Addr()
	SetMenu(hWnd uintptr, hMenu uintptr)
	//c0:fn procSetMenuItemInfoW.Addr()
	SetMenuItemInfoW(hmenu uintptr, item uintptr, fByPositon uintptr, lpmii unsafe.Pointer)
	//c0:fn procSetProcessDpiAwarenessContext.Addr()
	SetProcessDpiAwarenessContext(value uintptr)
	//c0:fn procSetWinEventHook.Addr()
	SetWinEventHook(eventMin uintptr, eventMax uintptr, hmodWinEventProc uintptr, pfnWinEventProc uintptr, idProcess uintptr, idThread uintptr, dwFlags uintptr) uintptr
	//c0:fn ProcSetWindowDisplayAffinity.Addr()
	SetWindowDisplayAffinity(hWnd uintptr, dwAffinity uintptr) uintptr
	//c0:fn procSetWindowLongPtrW.Addr()
	SetWindowLongPtrW(hWnd uintptr, nIndex uintptr, dwNewLong uintptr)
	//c0:fn procSetWindowPlacement.Addr()
	SetWindowPlacement(hWnd uintptr, lpwndpl unsafe.Pointer)
	//c0:fn procSetWindowPos.Addr()
	SetWindowPos(hWnd uintptr, hWndInsertAfter uintptr, x uintptr, y uintptr, cx uintptr, cy uintptr, uFlags uintptr)
	//c0:fn procSetWindowRgn.Addr()
	SetWindowRgn(hWnd uintptr, hRgn uintptr, bRedraw uintptr) uintptr
	//c0:fn procSetWindowTextW.Addr()
	SetWindowTextW(hWnd uintptr, lpString *uint16)
	//c0:fn procSetWindowsHookExW.Addr()
	SetWindowsHookExW(idHook uintptr, lpfn uintptr, hmod uintptr, dwThreadId uintptr) uintptr
	//c0:fn procShowWindow.Addr()
	ShowWindow(hWnd uintptr, nCmdShow uintptr)
	//c0:fn procSystemParametersInfoW.Addr()
	SystemParametersInfoW(uiAction uintptr, uiParam uintptr, pvParam unsafe.Pointer, fWinIni uintptr) uintptr
	//c0:fn procTrackPopupMenuEx.Addr()
	TrackPopupMenuEx(hMenu uintptr, uFlags uintptr, x uintptr, y uintptr, hwnd uintptr, lptpm uintptr) uintptr
	//c0:fn procTranslateMessage.Addr()
	TranslateMessage(lpMsg unsafe.Pointer)
	//c0:fn procUnhookWinEvent.Addr()
	UnhookWinEvent(hWinEventHook uintptr)
	//c0:fn procUnhookWindowsHookEx.Addr()
	UnhookWindowsHookEx(hhk uintptr)
	//c0:fn procUnloadKeyboardLayout.Addr()
	UnloadKeyboardLayout(hkl uintptr)
	//c0:fn procUnregisterClassW.Addr()
	UnregisterClassW(lpClassName *uint16, hInstance uintptr)
	//c0:fn procUnregisterHotKey.Addr()
	UnregisterHotKey(hWnd uintptr, id uintptr)
	//c0:fn procUnregisterPowerSettingNotification.Addr()
	UnregisterPowerSettingNotification(handle uintptr)
	//c0:fn ProcUnregisterSuspendResumeNotification.Addr()
	UnregisterSuspendResumeNotification(handle uintptr)
	//c0:fn procKeybdEvent.Addr()
	KeybdEvent(bVk uintptr, bScan uintptr, dwFlags uintptr, dwExtraInfo uintptr)
	//c0:fn procMouseEvent.Addr()
	MouseEvent(dwFlags uintptr, dx uintptr, dy uintptr, dwData uintptr, dwExtraInfo uintptr)
	//c0:fn procEnumDisplayDevicesW.Addr()
	EnumDisplayDevicesW(lpDevice *uint16, iDevNum uintptr, lpDisplayDevice unsafe.Pointer, dwFlags uintptr) uintptr
}

// The functions of user32.dll reenter: they may run Go on the calling goroutine, or no one has shown they cannot. Their last error is returned after their result.
//
//c0:c errno
type user32CallsErrno interface {
	//c0:fn procCreateDesktopW.Addr()
	CreateDesktopW(lpszDesktop *uint16, lpszDevice uintptr, pDevmode uintptr, dwFlags uintptr, dwDesiredAccess uintptr, lpsa uintptr) uintptr
	//c0:fn procCreateWindowExW.Addr()
	CreateWindowExW(dwExStyle uintptr, lpClassName *uint16, lpWindowName *uint16, dwStyle uintptr, x uintptr, y uintptr, nWidth uintptr, nHeight uintptr, hWndParent uintptr, hMenu uintptr, hInstance uintptr, lpParam uintptr) uintptr
	//c0:fn procCreateWindowStationW.Addr()
	CreateWindowStationW(lpwinsta *uint16, dwFlags uintptr, dwDesiredAccess uintptr, lpsa uintptr) uintptr
	//c0:fn procEmptyClipboard.Addr()
	EmptyClipboard() uintptr
	//c0:fn procEnumClipboardFormats.Addr()
	EnumClipboardFormats(format uintptr) uintptr
	//c0:fn procOpenClipboard.Addr()
	OpenClipboard(hWndNewOwner uintptr) uintptr
	//c0:fn procRegisterClassExW.Addr()
	RegisterClassExW(param0 unsafe.Pointer) uintptr
	//c0:fn procRegisterHotKey.Addr()
	RegisterHotKey(hWnd uintptr, id uintptr, fsModifiers uintptr, vk uintptr) uintptr
	//c0:fn procSendMessageTimeoutW.Addr()
	SendMessageTimeoutW(hWnd uintptr, msg uintptr, wParam uintptr, lParam *uint16, fuFlags uintptr, uTimeout uintptr, lpdwResult *uintptr) uintptr
	//c0:fn procSetClipboardData.Addr()
	SetClipboardData(uFormat uintptr, hMem uintptr) uintptr
	//c0:fn procSetParent.Addr()
	SetParent(hWndChild uintptr, hWndNewParent uintptr) uintptr
	//c0:fn procSetProcessWindowStation.Addr()
	SetProcessWindowStation(hWinSta uintptr) uintptr
	//c0:fn procSetThreadDesktop.Addr()
	SetThreadDesktop(hDesktop uintptr) uintptr
}

// Leaves: posting a message, invalidating a region, setting a timer or the cursor and loading or freeing icons and device contexts send no message to a window.
//
//c0:c noreenter
type user32Posts interface {
	//c0:fn procClipCursor.Addr()
	ClipCursor(lpRect unsafe.Pointer) uintptr
	//c0:fn procCreateIconIndirect.Addr()
	CreateIconIndirect(piconinfo unsafe.Pointer) uintptr
	//c0:fn procDestroyCursor.Addr()
	DestroyCursor(hCursor uintptr)
	//c0:fn procDestroyIcon.Addr()
	DestroyIcon(hIcon uintptr)
	//c0:fn procDrawTextW.Addr()
	DrawTextW(hdc uintptr, lpchText *uint16, cchText uintptr, lprc unsafe.Pointer, format uintptr)
	//c0:fn ProcGetDC.Addr()
	GetDC(hWnd uintptr) uintptr
	//c0:fn procGetIconInfo.Addr()
	GetIconInfo(hIcon uintptr, piconinfo unsafe.Pointer) uintptr
	//c0:fn procInvalidateRect.Addr()
	InvalidateRect(hWnd uintptr, lpRect uintptr, bErase uintptr)
	//c0:fn procKillTimer.Addr()
	KillTimer(hWnd uintptr, uIDEvent uintptr)
	//c0:fn procLoadCursorW.Addr()
	LoadCursorW(hInstance uintptr, lpCursorName uintptr) uintptr
	//c0:fn procLoadIconW.Addr()
	LoadIconW(hInstance uintptr, lpIconName uintptr) uintptr
	//c0:fn procLoadImageW.Addr()
	LoadImageW(hInst uintptr, name uintptr, typ uintptr, cx uintptr, cy uintptr, fuLoad uintptr) uintptr
	//c0:fn procPostQuitMessage.Addr()
	PostQuitMessage(nExitCode uintptr)
	//c0:fn procPostThreadMessageW.Addr()
	PostThreadMessageW(idThread uintptr, msg uintptr, wParam uintptr, lParam uintptr)
	//c0:fn procReleaseDC.Addr()
	ReleaseDC(hWnd uintptr, hDC uintptr) uintptr
	//c0:fn procSetCursor.Addr()
	SetCursor(hCursor uintptr) uintptr
	//c0:fn procSetTimer.Addr()
	SetTimer(hWnd uintptr, nIDEvent uintptr, uElapse uintptr, lpTimerFunc uintptr) uintptr
	//c0:fn procShowCursor.Addr()
	ShowCursor(bShow uintptr) uintptr
	//c0:fn procTrackMouseEvent.Addr()
	TrackMouseEvent(lpEventTrack unsafe.Pointer)
}

// Leaves: posting a message, invalidating a region, setting a timer or the cursor and loading or freeing icons and device contexts send no message to a window. Their last error is returned after their result.
//
//c0:c noreenter errno
type user32PostsErrno interface {
	//c0:fn procPostMessageW.Addr()
	PostMessageW(hWnd uintptr, msg uintptr, wParam uintptr, lParam uintptr) uintptr
}

// Leaves: reading window, input, monitor and keyboard state sends no message to a window, so no window procedure runs.
//
//c0:c noreenter
type user32Queries interface {
	//c0:fn procAdjustWindowRect.Addr()
	AdjustWindowRect(lpRect unsafe.Pointer, dwStyle uintptr, bMenu uintptr)
	//c0:fn procAdjustWindowRectEx.Addr()
	AdjustWindowRectEx(lpRect unsafe.Pointer, dwStyle uintptr, bMenu uintptr, dwExStyle uintptr)
	//c0:fn ProcAdjustWindowRectExForDpi.Addr()
	AdjustWindowRectExForDpi(lpRect unsafe.Pointer, dwStyle uintptr, bMenu uintptr, dwExStyle uintptr, dpi uintptr)
	//c0:fn procClientToScreen.Addr()
	ClientToScreen(hWnd uintptr, lpPoint unsafe.Pointer) uintptr
	//c0:fn procGetAncestor.Addr()
	GetAncestor(hwnd uintptr, gaFlags uintptr) uintptr
	//c0:fn procGetAsyncKeyState.Addr()
	GetAsyncKeyState(vKey uintptr) uintptr
	//c0:fn procGetCapture.Addr()
	GetCapture() uintptr
	//c0:fn procGetCaretBlinkTime.Addr()
	GetCaretBlinkTime() uintptr
	//c0:fn procGetClassNameW.Addr()
	GetClassNameW(hWnd uintptr, lpClassName *uint16, nMaxCount uintptr) uintptr
	//c0:fn procGetClientRect.Addr()
	GetClientRect(hWnd uintptr, lpRect unsafe.Pointer) uintptr
	//c0:fn procGetClipCursor.Addr()
	GetClipCursor(lpRect unsafe.Pointer) uintptr
	//c0:fn procGetClipboardFormatNameW.Addr()
	GetClipboardFormatNameW(format uintptr, lpszFormatName *uint16, cchMaxCount uintptr) uintptr
	//c0:fn procGetClipboardSequenceNumber.Addr()
	GetClipboardSequenceNumber() uintptr
	//c0:fn procGetCursorPos.Addr()
	GetCursorPos(lpPoint unsafe.Pointer) uintptr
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
	GetGUIThreadInfo(idThread uintptr, pgui unsafe.Pointer)
	//c0:fn procGetGestureInfo.Addr()
	GetGestureInfo(hGestureInfo uintptr, pGestureInfo unsafe.Pointer) uintptr
	//c0:fn procGetKeyState.Addr()
	GetKeyState(nVirtKey uintptr) uintptr
	//c0:fn procGetKeyboardLayout.Addr()
	GetKeyboardLayout(idThread uintptr) uintptr
	//c0:fn procGetKeyboardLayoutList.Addr()
	GetKeyboardLayoutList(nBuff uintptr, lpList *uintptr) uintptr
	//c0:fn procGetKeyboardLayoutNameW.Addr()
	GetKeyboardLayoutNameW(pwszKLID *uint16) uintptr
	//c0:fn procGetKeyboardState.Addr()
	GetKeyboardState(lpKeyState unsafe.Pointer) uintptr
	//c0:fn procGetLastInputInfo.Addr()
	GetLastInputInfo(plii unsafe.Pointer) uintptr
	//c0:fn procGetMessageExtraInfo.Addr()
	GetMessageExtraInfo() uintptr
	//c0:fn procGetMessagePos.Addr()
	GetMessagePos() uintptr
	//c0:fn procGetMessageTime.Addr()
	GetMessageTime() uintptr
	//c0:fn procGetMonitorInfoW.Addr()
	GetMonitorInfoW(hMonitor uintptr, lpmi unsafe.Pointer) uintptr
	//c0:fn procGetParent.Addr()
	GetParent(hWnd uintptr) uintptr
	//c0:fn procGetPointerDeviceRects.Addr()
	GetPointerDeviceRects(device uintptr, pointerDeviceRect unsafe.Pointer, displayRect unsafe.Pointer)
	//c0:fn procGetPointerInfo.Addr()
	GetPointerInfo(pointerId uintptr, pointerInfo unsafe.Pointer) uintptr
	//c0:fn procGetPointerPenInfo.Addr()
	GetPointerPenInfo(pointerId uintptr, penInfo unsafe.Pointer) uintptr
	//c0:fn procGetPointerPenInfoHistory.Addr()
	GetPointerPenInfoHistory(pointerId uintptr, entriesCount *uint32, penInfo unsafe.Pointer) uintptr
	//c0:fn procGetPointerTouchInfo.Addr()
	GetPointerTouchInfo(pointerId uintptr, touchInfo unsafe.Pointer) uintptr
	//c0:fn procGetPointerType.Addr()
	GetPointerType(pointerId uintptr, pointerType *uint32) uintptr
	//c0:fn procGetRawInputData.Addr()
	GetRawInputData(hRawInput uintptr, uiCommand uintptr, pData unsafe.Pointer, pcbSize *uint32, cbSizeHeader uintptr) uintptr
	//c0:fn procGetSysColor.Addr()
	GetSysColor(nIndex uintptr) uintptr
	//c0:fn procGetSystemMetrics.Addr()
	GetSystemMetrics(nIndex uintptr) uintptr
	//c0:fn ProcGetSystemMetricsForDpi.Addr()
	GetSystemMetricsForDpi(nIndex uintptr, dpi uintptr) uintptr
	//c0:fn procGetWindow.Addr()
	GetWindow(hWnd uintptr, uCmd uintptr) uintptr
	//c0:fn procGetWindowDisplayAffinity.Addr()
	GetWindowDisplayAffinity(hWnd uintptr, pdwAffinity *uint32) uintptr
	//c0:fn procGetWindowLongPtrW.Addr()
	GetWindowLongPtrW(hWnd uintptr, nIndex uintptr) uintptr
	//c0:fn procGetWindowPlacement.Addr()
	GetWindowPlacement(hWnd uintptr, lpwndpl unsafe.Pointer) uintptr
	//c0:fn procGetWindowRgnBox.Addr()
	GetWindowRgnBox(hWnd uintptr, lprc unsafe.Pointer)
	//c0:fn procGetWindowThreadProcessId.Addr()
	GetWindowThreadProcessId(hWnd uintptr, lpdwProcessId *uint32) uintptr
	//c0:fn procIsChild.Addr()
	IsChild(hWndParent uintptr, hWnd uintptr) uintptr
	//c0:fn procIsClipboardFormatAvailable.Addr()
	IsClipboardFormatAvailable(format uintptr) uintptr
	//c0:fn procIsIconic.Addr()
	IsIconic(hWnd uintptr) uintptr
	//c0:fn procIsWindow.Addr()
	IsWindow(hWnd uintptr) uintptr
	//c0:fn procIsWindowVisible.Addr()
	IsWindowVisible(hWnd uintptr) uintptr
	//c0:fn procIsZoomed.Addr()
	IsZoomed(hWnd uintptr) uintptr
	//c0:fn ProcMBGetString.Addr()
	MBGetString(wBtn uintptr) uintptr
	//c0:fn procMapVirtualKeyExW.Addr()
	MapVirtualKeyExW(uCode uintptr, uMapType uintptr, dwhkl uintptr) uintptr
	//c0:fn procMapVirtualKeyW.Addr()
	MapVirtualKeyW(uCode uintptr, uMapType uintptr) uintptr
	//c0:fn procMapWindowPoints.Addr()
	MapWindowPoints(hWndFrom uintptr, hWndTo uintptr, lpPoints unsafe.Pointer, cPoints uintptr)
	//c0:fn procMonitorFromRect.Addr()
	MonitorFromRect(lprc unsafe.Pointer, dwFlags uintptr) uintptr
	//c0:fn procMonitorFromWindow.Addr()
	MonitorFromWindow(hwnd uintptr, dwFlags uintptr) uintptr
	//c0:fn procRegisterWindowMessageW.Addr()
	RegisterWindowMessageW(lpString *uint16) uintptr
	//c0:fn procScreenToClient.Addr()
	ScreenToClient(hWnd uintptr, lpPoint unsafe.Pointer) uintptr
	//c0:fn procToUnicodeEx.Addr()
	ToUnicodeEx(wVirtKey uintptr, wScanCode uintptr, lpKeyState *byte, pwszBuff *uint16, cchBuff uintptr, wFlags uintptr, dwhkl uintptr) uintptr
	//c0:fn procWindowFromPoint.Addr()
	WindowFromPoint(point Point) uintptr
	//c0:fn procGetShellWindow.Addr()
	GetShellWindow() uintptr
	//c0:fn procGetActiveWindow.Addr()
	GetActiveWindow() uintptr
	//c0:fn procGetRawInputDeviceList.Addr()
	GetRawInputDeviceList(pRawInputDeviceList unsafe.Pointer, puiNumDevices *uint32, cbSize uintptr) uintptr
	//c0:fn procGetRawInputDeviceInfoW.Addr()
	GetRawInputDeviceInfoW(hDevice uintptr, uiCommand uintptr, pData unsafe.Pointer, pcbSize *uint32) uintptr
}

// Leaves: reading window, input, monitor and keyboard state sends no message to a window, so no window procedure runs. Their last error is returned after their result.
//
//c0:c noreenter errno
type user32QueriesErrno interface {
	//c0:fn procGetRegisteredRawInputDevices.Addr()
	GetRegisteredRawInputDevices(pRawInputDevices unsafe.Pointer, puiNumDevices *uint32, cbSize uintptr) uintptr
	//c0:fn procGetWindowRect.Addr()
	GetWindowRect(hWnd uintptr, lpRect unsafe.Pointer) uintptr
	//c0:fn procRegisterClipboardFormatW.Addr()
	RegisterClipboardFormatW(lpszFormat *uint16) uintptr
}
