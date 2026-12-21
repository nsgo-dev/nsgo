//go:build windows

package ffi

import (
	"syscall"
	"unsafe"
)

func ActivateKeyboardLayout(hkl uintptr, flags uintptr) uintptr {
	r, _, _ := procActivateKeyboardLayout.Call(hkl, flags)
	return r
}

func AdjustWindowRect(lpRect unsafe.Pointer, dwStyle uintptr, bMenu uintptr) {
	procAdjustWindowRect.Call(uintptr(lpRect), dwStyle, bMenu)
}

func AdjustWindowRectEx(lpRect unsafe.Pointer, dwStyle uintptr, bMenu uintptr, dwExStyle uintptr) {
	procAdjustWindowRectEx.Call(uintptr(lpRect), dwStyle, bMenu, dwExStyle)
}

func AdjustWindowRectExForDpi(lpRect unsafe.Pointer, dwStyle uintptr, bMenu uintptr, dwExStyle uintptr, dpi uintptr) {
	ProcAdjustWindowRectExForDpi.Call(uintptr(lpRect), dwStyle, bMenu, dwExStyle, dpi)
}

func AllowSetForegroundWindow(dwProcessId uintptr) {
	procAllowSetForegroundWindow.Call(dwProcessId)
}

func AttachThreadInput(idAttach uintptr, idAttachTo uintptr, fAttach uintptr) {
	procAttachThreadInput.Call(idAttach, idAttachTo, fAttach)
}

func BeginPaint(hWnd uintptr, lpPaint unsafe.Pointer) {
	procBeginPaint.Call(hWnd, uintptr(lpPaint))
}

func BringWindowToTop(hWnd uintptr) {
	procBringWindowToTop.Call(hWnd)
}

func CallNextHookEx(hhk uintptr, nCode uintptr, wParam uintptr, lParam uintptr) uintptr {
	r, _, _ := procCallNextHookEx.Call(hhk, nCode, wParam, lParam)
	return r
}

func ChangeWindowMessageFilterEx(hwnd uintptr, message uintptr, action uintptr, pChangeFilterStruct uintptr) {
	procChangeWindowMessageFilterEx.Call(hwnd, message, action, pChangeFilterStruct)
}

func ClientToScreen(hWnd uintptr, lpPoint unsafe.Pointer) uintptr {
	r, _, _ := procClientToScreen.Call(hWnd, uintptr(lpPoint))
	return r
}

func ClipCursor(lpRect unsafe.Pointer) uintptr {
	r, _, _ := procClipCursor.Call(uintptr(lpRect))
	return r
}

func CloseClipboard() {
	procCloseClipboard.Call()
}

func CloseGestureInfoHandle(hGestureInfo uintptr) {
	procCloseGestureInfoHandle.Call(hGestureInfo)
}

func CopyAcceleratorTableW(hAccelSrc uintptr, lpAccelDst unsafe.Pointer, cAccelEntries uintptr) uintptr {
	r, _, _ := procCopyAcceleratorTableW.Call(hAccelSrc, uintptr(lpAccelDst), cAccelEntries)
	return r
}

func CreateAcceleratorTableW(paccel unsafe.Pointer, cAccel uintptr) uintptr {
	r, _, _ := procCreateAcceleratorTableW.Call(uintptr(paccel), cAccel)
	return r
}

func CreateDesktopW(lpszDesktop *uint16, lpszDevice uintptr, pDevmode uintptr, dwFlags uintptr, dwDesiredAccess uintptr, lpsa uintptr) (uintptr, uintptr) {
	r, _, err := procCreateDesktopW.Call(uintptr(unsafe.Pointer(lpszDesktop)), lpszDevice, pDevmode, dwFlags, dwDesiredAccess, lpsa)
	return r, uintptr(err.(syscall.Errno))
}

func CreateIconIndirect(piconinfo unsafe.Pointer) uintptr {
	r, _, _ := procCreateIconIndirect.Call(uintptr(piconinfo))
	return r
}

func CreateMenu() uintptr {
	r, _, _ := procCreateMenu.Call()
	return r
}

func CreatePopupMenu() uintptr {
	r, _, _ := procCreatePopupMenu.Call()
	return r
}

func CreateWindowExW(dwExStyle uintptr, lpClassName *uint16, lpWindowName *uint16, dwStyle uintptr, x uintptr, y uintptr, nWidth uintptr, nHeight uintptr, hWndParent uintptr, hMenu uintptr, hInstance uintptr, lpParam uintptr) (uintptr, uintptr) {
	r, _, err := procCreateWindowExW.Call(dwExStyle, uintptr(unsafe.Pointer(lpClassName)), uintptr(unsafe.Pointer(lpWindowName)), dwStyle, x, y, nWidth, nHeight, hWndParent, hMenu, hInstance, lpParam)
	return r, uintptr(err.(syscall.Errno))
}

func CreateWindowStationW(lpwinsta *uint16, dwFlags uintptr, dwDesiredAccess uintptr, lpsa uintptr) (uintptr, uintptr) {
	r, _, err := procCreateWindowStationW.Call(uintptr(unsafe.Pointer(lpwinsta)), dwFlags, dwDesiredAccess, lpsa)
	return r, uintptr(err.(syscall.Errno))
}

func DefWindowProcW(hWnd uintptr, msg uintptr, wParam uintptr, lParam uintptr) uintptr {
	r, _, _ := ProcDefWindowProcW.Call(hWnd, msg, wParam, lParam)
	return r
}

func DeleteMenu(hMenu uintptr, uPosition uintptr, uFlags uintptr) {
	procDeleteMenu.Call(hMenu, uPosition, uFlags)
}

func DestroyAcceleratorTable(hAccel uintptr) {
	procDestroyAcceleratorTable.Call(hAccel)
}

func DestroyCursor(hCursor uintptr) {
	procDestroyCursor.Call(hCursor)
}

func DestroyIcon(hIcon uintptr) {
	procDestroyIcon.Call(hIcon)
}

func DestroyMenu(hMenu uintptr) {
	procDestroyMenu.Call(hMenu)
}

func DestroyWindow(hWnd uintptr) {
	procDestroyWindow.Call(hWnd)
}

func DispatchMessageW(lpMsg unsafe.Pointer) {
	procDispatchMessageW.Call(uintptr(lpMsg))
}

func DisplayConfigGetDeviceInfo(requestPacket unsafe.Pointer) uintptr {
	r, _, _ := ProcDisplayConfigGetDeviceInfo.Call(uintptr(requestPacket))
	return r
}

func DrawMenuBar(hWnd uintptr) {
	procDrawMenuBar.Call(hWnd)
}

func DrawTextW(hdc uintptr, lpchText *uint16, cchText uintptr, lprc unsafe.Pointer, format uintptr) {
	procDrawTextW.Call(hdc, uintptr(unsafe.Pointer(lpchText)), cchText, uintptr(lprc), format)
}

func EmptyClipboard() (uintptr, uintptr) {
	r, _, err := procEmptyClipboard.Call()
	return r, uintptr(err.(syscall.Errno))
}

func EndMenu() {
	procEndMenu.Call()
}

func EndPaint(hWnd uintptr, lpPaint unsafe.Pointer) {
	procEndPaint.Call(hWnd, uintptr(lpPaint))
}

func EnumChildWindows(hWndParent uintptr, lpEnumFunc uintptr, lParam unsafe.Pointer) {
	procEnumChildWindows.Call(hWndParent, lpEnumFunc, uintptr(lParam))
}

func EnumClipboardFormats(format uintptr) (uintptr, uintptr) {
	r, _, err := procEnumClipboardFormats.Call(format)
	return r, uintptr(err.(syscall.Errno))
}

func EnumDisplayMonitors(hdc uintptr, lprcClip uintptr, lpfnEnum uintptr, dwData uintptr) {
	procEnumDisplayMonitors.Call(hdc, lprcClip, lpfnEnum, dwData)
}

func EnumDisplaySettingsW(lpszDeviceName *uint16, iModeNum uintptr, lpDevMode unsafe.Pointer) uintptr {
	r, _, _ := procEnumDisplaySettingsW.Call(uintptr(unsafe.Pointer(lpszDeviceName)), iModeNum, uintptr(lpDevMode))
	return r
}

func EnumWindows(lpEnumFunc uintptr, lParam uintptr) {
	procEnumWindows.Call(lpEnumFunc, lParam)
}

func FindWindowExW(hWndParent uintptr, hWndChildAfter uintptr, lpszClass *uint16, lpszWindow uintptr) uintptr {
	r, _, _ := procFindWindowExW.Call(hWndParent, hWndChildAfter, uintptr(unsafe.Pointer(lpszClass)), lpszWindow)
	return r
}

func FindWindowW(lpClassName *uint16, lpWindowName *uint16) uintptr {
	r, _, _ := procFindWindowW.Call(uintptr(unsafe.Pointer(lpClassName)), uintptr(unsafe.Pointer(lpWindowName)))
	return r
}

func GetAncestor(hwnd uintptr, gaFlags uintptr) uintptr {
	r, _, _ := procGetAncestor.Call(hwnd, gaFlags)
	return r
}

func GetAsyncKeyState(vKey uintptr) uintptr {
	r, _, _ := procGetAsyncKeyState.Call(vKey)
	return r
}

func GetCapture() uintptr {
	r, _, _ := procGetCapture.Call()
	return r
}

func GetCaretBlinkTime() uintptr {
	r, _, _ := procGetCaretBlinkTime.Call()
	return r
}

func GetClassNameW(hWnd uintptr, lpClassName *uint16, nMaxCount uintptr) uintptr {
	r, _, _ := procGetClassNameW.Call(hWnd, uintptr(unsafe.Pointer(lpClassName)), nMaxCount)
	return r
}

func GetClientRect(hWnd uintptr, lpRect unsafe.Pointer) uintptr {
	r, _, _ := procGetClientRect.Call(hWnd, uintptr(lpRect))
	return r
}

func GetClipCursor(lpRect unsafe.Pointer) uintptr {
	r, _, _ := procGetClipCursor.Call(uintptr(lpRect))
	return r
}

func GetClipboardData(uFormat uintptr) uintptr {
	r, _, _ := procGetClipboardData.Call(uFormat)
	return r
}

func GetClipboardFormatNameW(format uintptr, lpszFormatName *uint16, cchMaxCount uintptr) uintptr {
	r, _, _ := procGetClipboardFormatNameW.Call(format, uintptr(unsafe.Pointer(lpszFormatName)), cchMaxCount)
	return r
}

func GetClipboardSequenceNumber() uintptr {
	r, _, _ := procGetClipboardSequenceNumber.Call()
	return r
}

func GetCursorPos(lpPoint unsafe.Pointer) uintptr {
	r, _, _ := procGetCursorPos.Call(uintptr(lpPoint))
	return r
}

func GetDC(hWnd uintptr) uintptr {
	r, _, _ := ProcGetDC.Call(hWnd)
	return r
}

func GetDisplayConfigBufferSizes(flags uintptr, numPathArrayElements *uint32, numModeInfoArrayElements *uint32) uintptr {
	r, _, _ := ProcGetDisplayConfigBufferSizes.Call(flags, uintptr(unsafe.Pointer(numPathArrayElements)), uintptr(unsafe.Pointer(numModeInfoArrayElements)))
	return r
}

func GetDlgItem(hDlg uintptr, nIDDlgItem uintptr) uintptr {
	r, _, _ := procGetDlgItem.Call(hDlg, nIDDlgItem)
	return r
}

func GetDoubleClickTime() uintptr {
	r, _, _ := procGetDoubleClickTime.Call()
	return r
}

func GetDpiForSystem() uintptr {
	r, _, _ := procGetDpiForSystem.Call()
	return r
}

func GetDpiForWindow(hwnd uintptr) uintptr {
	r, _, _ := procGetDpiForWindow.Call(hwnd)
	return r
}

func GetFocus() uintptr {
	r, _, _ := procGetFocus.Call()
	return r
}

func GetForegroundWindow() uintptr {
	r, _, _ := procGetForegroundWindow.Call()
	return r
}

func GetGUIThreadInfo(idThread uintptr, pgui unsafe.Pointer) {
	procGetGUIThreadInfo.Call(idThread, uintptr(pgui))
}

func GetGestureInfo(hGestureInfo uintptr, pGestureInfo unsafe.Pointer) uintptr {
	r, _, _ := procGetGestureInfo.Call(hGestureInfo, uintptr(pGestureInfo))
	return r
}

func GetIconInfo(hIcon uintptr, piconinfo unsafe.Pointer) uintptr {
	r, _, _ := procGetIconInfo.Call(hIcon, uintptr(piconinfo))
	return r
}

func GetKeyState(nVirtKey uintptr) uintptr {
	r, _, _ := procGetKeyState.Call(nVirtKey)
	return r
}

func GetKeyboardLayout(idThread uintptr) uintptr {
	r, _, _ := procGetKeyboardLayout.Call(idThread)
	return r
}

func GetKeyboardLayoutList(nBuff uintptr, lpList *uintptr) uintptr {
	r, _, _ := procGetKeyboardLayoutList.Call(nBuff, uintptr(unsafe.Pointer(lpList)))
	return r
}

func GetKeyboardLayoutNameW(pwszKLID *uint16) uintptr {
	r, _, _ := procGetKeyboardLayoutNameW.Call(uintptr(unsafe.Pointer(pwszKLID)))
	return r
}

func GetKeyboardState(lpKeyState unsafe.Pointer) uintptr {
	r, _, _ := procGetKeyboardState.Call(uintptr(lpKeyState))
	return r
}

func GetLastInputInfo(plii unsafe.Pointer) uintptr {
	r, _, _ := procGetLastInputInfo.Call(uintptr(plii))
	return r
}

func GetMenu(hWnd uintptr) uintptr {
	r, _, _ := procGetMenu.Call(hWnd)
	return r
}

func GetMenuItemCount(hMenu uintptr) uintptr {
	r, _, _ := procGetMenuItemCount.Call(hMenu)
	return r
}

func GetMenuItemInfoW(hmenu uintptr, item uintptr, fByPosition uintptr, lpmii unsafe.Pointer) {
	procGetMenuItemInfoW.Call(hmenu, item, fByPosition, uintptr(lpmii))
}

func GetMenuStringW(hMenu uintptr, uIDItem uintptr, lpString *uint16, cchMax uintptr, flags uintptr) {
	procGetMenuStringW.Call(hMenu, uIDItem, uintptr(unsafe.Pointer(lpString)), cchMax, flags)
}

func GetMessageExtraInfo() uintptr {
	r, _, _ := procGetMessageExtraInfo.Call()
	return r
}

func GetMessagePos() uintptr {
	r, _, _ := procGetMessagePos.Call()
	return r
}

func GetMessageTime() uintptr {
	r, _, _ := procGetMessageTime.Call()
	return r
}

func GetMessageW(lpMsg unsafe.Pointer, hWnd uintptr, wMsgFilterMin uintptr, wMsgFilterMax uintptr) uintptr {
	r, _, _ := procGetMessageW.Call(uintptr(lpMsg), hWnd, wMsgFilterMin, wMsgFilterMax)
	return r
}

func GetMonitorInfoW(hMonitor uintptr, lpmi unsafe.Pointer) uintptr {
	r, _, _ := procGetMonitorInfoW.Call(hMonitor, uintptr(lpmi))
	return r
}

func GetParent(hWnd uintptr) uintptr {
	r, _, _ := procGetParent.Call(hWnd)
	return r
}

func GetPointerDeviceRects(device uintptr, pointerDeviceRect unsafe.Pointer, displayRect unsafe.Pointer) {
	procGetPointerDeviceRects.Call(device, uintptr(pointerDeviceRect), uintptr(displayRect))
}

func GetPointerInfo(pointerId uintptr, pointerInfo unsafe.Pointer) uintptr {
	r, _, _ := procGetPointerInfo.Call(pointerId, uintptr(pointerInfo))
	return r
}

func GetPointerPenInfo(pointerId uintptr, penInfo unsafe.Pointer) uintptr {
	r, _, _ := procGetPointerPenInfo.Call(pointerId, uintptr(penInfo))
	return r
}

func GetPointerPenInfoHistory(pointerId uintptr, entriesCount *uint32, penInfo unsafe.Pointer) uintptr {
	r, _, _ := procGetPointerPenInfoHistory.Call(pointerId, uintptr(unsafe.Pointer(entriesCount)), uintptr(penInfo))
	return r
}

func GetPointerTouchInfo(pointerId uintptr, touchInfo unsafe.Pointer) uintptr {
	r, _, _ := procGetPointerTouchInfo.Call(pointerId, uintptr(touchInfo))
	return r
}

func GetPointerType(pointerId uintptr, pointerType *uint32) uintptr {
	r, _, _ := procGetPointerType.Call(pointerId, uintptr(unsafe.Pointer(pointerType)))
	return r
}

func GetRawInputData(hRawInput uintptr, uiCommand uintptr, pData unsafe.Pointer, pcbSize *uint32, cbSizeHeader uintptr) uintptr {
	r, _, _ := procGetRawInputData.Call(hRawInput, uiCommand, uintptr(pData), uintptr(unsafe.Pointer(pcbSize)), cbSizeHeader)
	return r
}

func GetRegisteredRawInputDevices(pRawInputDevices unsafe.Pointer, puiNumDevices *uint32, cbSize uintptr) (uintptr, uintptr) {
	r, _, err := procGetRegisteredRawInputDevices.Call(uintptr(pRawInputDevices), uintptr(unsafe.Pointer(puiNumDevices)), cbSize)
	return r, uintptr(err.(syscall.Errno))
}

func GetSysColor(nIndex uintptr) uintptr {
	r, _, _ := procGetSysColor.Call(nIndex)
	return r
}

func GetSystemMetrics(nIndex uintptr) uintptr {
	r, _, _ := procGetSystemMetrics.Call(nIndex)
	return r
}

func GetSystemMetricsForDpi(nIndex uintptr, dpi uintptr) uintptr {
	r, _, _ := ProcGetSystemMetricsForDpi.Call(nIndex, dpi)
	return r
}

func GetWindow(hWnd uintptr, uCmd uintptr) uintptr {
	r, _, _ := procGetWindow.Call(hWnd, uCmd)
	return r
}

func GetWindowDisplayAffinity(hWnd uintptr, pdwAffinity *uint32) uintptr {
	r, _, _ := procGetWindowDisplayAffinity.Call(hWnd, uintptr(unsafe.Pointer(pdwAffinity)))
	return r
}

func GetWindowLongPtrW(hWnd uintptr, nIndex uintptr) uintptr {
	r, _, _ := procGetWindowLongW.Call(hWnd, nIndex)
	return r
}

func GetWindowPlacement(hWnd uintptr, lpwndpl unsafe.Pointer) uintptr {
	r, _, _ := procGetWindowPlacement.Call(hWnd, uintptr(lpwndpl))
	return r
}

func GetWindowRect(hWnd uintptr, lpRect unsafe.Pointer) (uintptr, uintptr) {
	r, _, err := procGetWindowRect.Call(hWnd, uintptr(lpRect))
	return r, uintptr(err.(syscall.Errno))
}

func GetWindowRgnBox(hWnd uintptr, lprc unsafe.Pointer) {
	procGetWindowRgnBox.Call(hWnd, uintptr(lprc))
}

func GetWindowTextLengthW(hWnd uintptr) uintptr {
	r, _, _ := procGetWindowTextLengthW.Call(hWnd)
	return r
}

func GetWindowTextW(hWnd uintptr, lpString *uint16, nMaxCount uintptr) uintptr {
	r, _, _ := procGetWindowTextW.Call(hWnd, uintptr(unsafe.Pointer(lpString)), nMaxCount)
	return r
}

func GetWindowThreadProcessId(hWnd uintptr, lpdwProcessId *uint32) uintptr {
	r, _, _ := procGetWindowThreadProcessId.Call(hWnd, uintptr(unsafe.Pointer(lpdwProcessId)))
	return r
}

func InsertMenuItemW(hmenu uintptr, item uintptr, fByPosition uintptr, lpmi unsafe.Pointer) {
	procInsertMenuItemW.Call(hmenu, item, fByPosition, uintptr(lpmi))
}

func InvalidateRect(hWnd uintptr, lpRect uintptr, bErase uintptr) {
	procInvalidateRect.Call(hWnd, lpRect, bErase)
}

func IsChild(hWndParent uintptr, hWnd uintptr) uintptr {
	r, _, _ := procIsChild.Call(hWndParent, hWnd)
	return r
}

func IsClipboardFormatAvailable(format uintptr) uintptr {
	r, _, _ := procIsClipboardFormatAvailable.Call(format)
	return r
}

func IsIconic(hWnd uintptr) uintptr {
	r, _, _ := procIsIconic.Call(hWnd)
	return r
}

func IsWindow(hWnd uintptr) uintptr {
	r, _, _ := procIsWindow.Call(hWnd)
	return r
}

func IsWindowVisible(hWnd uintptr) uintptr {
	r, _, _ := procIsWindowVisible.Call(hWnd)
	return r
}

func IsZoomed(hWnd uintptr) uintptr {
	r, _, _ := procIsZoomed.Call(hWnd)
	return r
}

func KillTimer(hWnd uintptr, uIDEvent uintptr) {
	procKillTimer.Call(hWnd, uIDEvent)
}

func LoadCursorW(hInstance uintptr, lpCursorName uintptr) uintptr {
	r, _, _ := procLoadCursorW.Call(hInstance, lpCursorName)
	return r
}

func LoadIconW(hInstance uintptr, lpIconName uintptr) uintptr {
	r, _, _ := procLoadIconW.Call(hInstance, lpIconName)
	return r
}

func LoadImageW(hInst uintptr, name uintptr, typ uintptr, cx uintptr, cy uintptr, fuLoad uintptr) uintptr {
	r, _, _ := procLoadImageW.Call(hInst, name, typ, cx, cy, fuLoad)
	return r
}

func LoadKeyboardLayoutW(pwszKLID *uint16, flags uintptr) uintptr {
	r, _, _ := procLoadKeyboardLayoutW.Call(uintptr(unsafe.Pointer(pwszKLID)), flags)
	return r
}

func MBGetString(wBtn uintptr) uintptr {
	r, _, _ := ProcMBGetString.Call(wBtn)
	return r
}

func MapVirtualKeyExW(uCode uintptr, uMapType uintptr, dwhkl uintptr) uintptr {
	r, _, _ := procMapVirtualKeyExW.Call(uCode, uMapType, dwhkl)
	return r
}

func MapVirtualKeyW(uCode uintptr, uMapType uintptr) uintptr {
	r, _, _ := procMapVirtualKeyW.Call(uCode, uMapType)
	return r
}

func MapWindowPoints(hWndFrom uintptr, hWndTo uintptr, lpPoints unsafe.Pointer, cPoints uintptr) {
	procMapWindowPoints.Call(hWndFrom, hWndTo, uintptr(lpPoints), cPoints)
}

func MonitorFromRect(lprc unsafe.Pointer, dwFlags uintptr) uintptr {
	r, _, _ := procMonitorFromRect.Call(uintptr(lprc), dwFlags)
	return r
}

func MonitorFromWindow(hwnd uintptr, dwFlags uintptr) uintptr {
	r, _, _ := procMonitorFromWindow.Call(hwnd, dwFlags)
	return r
}

func OpenClipboard(hWndNewOwner uintptr) (uintptr, uintptr) {
	r, _, err := procOpenClipboard.Call(hWndNewOwner)
	return r, uintptr(err.(syscall.Errno))
}

func PeekMessageW(lpMsg unsafe.Pointer, hWnd uintptr, wMsgFilterMin uintptr, wMsgFilterMax uintptr, wRemoveMsg uintptr) uintptr {
	r, _, _ := procPeekMessageW.Call(uintptr(lpMsg), hWnd, wMsgFilterMin, wMsgFilterMax, wRemoveMsg)
	return r
}

func PostMessageW(hWnd uintptr, msg uintptr, wParam uintptr, lParam uintptr) (uintptr, uintptr) {
	r, _, err := procPostMessageW.Call(hWnd, msg, wParam, lParam)
	return r, uintptr(err.(syscall.Errno))
}

func PostQuitMessage(nExitCode uintptr) {
	procPostQuitMessage.Call(nExitCode)
}

func PostThreadMessageW(idThread uintptr, msg uintptr, wParam uintptr, lParam uintptr) {
	procPostThreadMessageW.Call(idThread, msg, wParam, lParam)
}

func PrintWindow(hwnd uintptr, hdcBlt uintptr, nFlags uintptr) uintptr {
	r, _, _ := procPrintWindow.Call(hwnd, hdcBlt, nFlags)
	return r
}

func QueryDisplayConfig(flags uintptr, numPathArrayElements *uint32, pathArray unsafe.Pointer, numModeInfoArrayElements *uint32, modeInfoArray unsafe.Pointer, currentTopologyId uintptr) uintptr {
	r, _, _ := ProcQueryDisplayConfig.Call(flags, uintptr(unsafe.Pointer(numPathArrayElements)), uintptr(pathArray), uintptr(unsafe.Pointer(numModeInfoArrayElements)), uintptr(modeInfoArray), currentTopologyId)
	return r
}

func RegisterClassExW(param0 unsafe.Pointer) (uintptr, uintptr) {
	r, _, err := procRegisterClassExW.Call(uintptr(param0))
	return r, uintptr(err.(syscall.Errno))
}

func RegisterClipboardFormatW(lpszFormat *uint16) (uintptr, uintptr) {
	r, _, err := procRegisterClipboardFormatW.Call(uintptr(unsafe.Pointer(lpszFormat)))
	return r, uintptr(err.(syscall.Errno))
}

func RegisterHotKey(hWnd uintptr, id uintptr, fsModifiers uintptr, vk uintptr) (uintptr, uintptr) {
	r, _, err := procRegisterHotKey.Call(hWnd, id, fsModifiers, vk)
	return r, uintptr(err.(syscall.Errno))
}

func RegisterPowerSettingNotification(hRecipient uintptr, powerSettingGuid unsafe.Pointer, flags uintptr) uintptr {
	r, _, _ := procRegisterPowerSettingNotification.Call(hRecipient, uintptr(powerSettingGuid), flags)
	return r
}

func RegisterRawInputDevices(pRawInputDevices unsafe.Pointer, uiNumDevices uintptr, cbSize uintptr) uintptr {
	r, _, _ := procRegisterRawInputDevices.Call(uintptr(pRawInputDevices), uiNumDevices, cbSize)
	return r
}

func RegisterSuspendResumeNotification(hRecipient uintptr, flags uintptr) uintptr {
	r, _, _ := ProcRegisterSuspendResumeNotification.Call(hRecipient, flags)
	return r
}

func RegisterWindowMessageW(lpString *uint16) uintptr {
	r, _, _ := procRegisterWindowMessageW.Call(uintptr(unsafe.Pointer(lpString)))
	return r
}

func ReleaseCapture() {
	procReleaseCapture.Call()
}

func ReleaseDC(hWnd uintptr, hDC uintptr) uintptr {
	r, _, _ := procReleaseDC.Call(hWnd, hDC)
	return r
}

func ScreenToClient(hWnd uintptr, lpPoint unsafe.Pointer) uintptr {
	r, _, _ := procScreenToClient.Call(hWnd, uintptr(lpPoint))
	return r
}

func SendMessageTimeoutW(hWnd uintptr, msg uintptr, wParam uintptr, lParam *uint16, fuFlags uintptr, uTimeout uintptr, lpdwResult *uintptr) (uintptr, uintptr) {
	r, _, err := procSendMessageTimeoutW.Call(hWnd, msg, wParam, uintptr(unsafe.Pointer(lParam)), fuFlags, uTimeout, uintptr(unsafe.Pointer(lpdwResult)))
	return r, uintptr(err.(syscall.Errno))
}

func SendMessageW(hWnd uintptr, msg uintptr, wParam uintptr, lParam uintptr) uintptr {
	r, _, _ := procSendMessageW.Call(hWnd, msg, wParam, lParam)
	return r
}

func SetCapture(hWnd uintptr) {
	procSetCapture.Call(hWnd)
}

func SetClipboardData(uFormat uintptr, hMem uintptr) (uintptr, uintptr) {
	r, _, err := procSetClipboardData.Call(uFormat, hMem)
	return r, uintptr(err.(syscall.Errno))
}

func SetCursor(hCursor uintptr) uintptr {
	r, _, _ := procSetCursor.Call(hCursor)
	return r
}

func SetCursorPos(x uintptr, y uintptr) {
	procSetCursorPos.Call(x, y)
}

func SetFocus(hWnd uintptr) {
	procSetFocus.Call(hWnd)
}

func SetForegroundWindow(hWnd uintptr) {
	procSetForegroundWindow.Call(hWnd)
}

func SetGestureConfig(hwnd uintptr, dwReserved uintptr, cIDs uintptr, pGestureConfig unsafe.Pointer, cbSize uintptr) {
	procSetGestureConfig.Call(hwnd, dwReserved, cIDs, uintptr(pGestureConfig), cbSize)
}

func SetKeyboardState(lpKeyState unsafe.Pointer) {
	procSetKeyboardState.Call(uintptr(lpKeyState))
}

func SetLayeredWindowAttributes(hwnd uintptr, crKey uintptr, bAlpha uintptr, dwFlags uintptr) {
	procSetLayeredWindowAttributes.Call(hwnd, crKey, bAlpha, dwFlags)
}

func SetMenu(hWnd uintptr, hMenu uintptr) {
	procSetMenu.Call(hWnd, hMenu)
}

func SetMenuItemInfoW(hmenu uintptr, item uintptr, fByPositon uintptr, lpmii unsafe.Pointer) {
	procSetMenuItemInfoW.Call(hmenu, item, fByPositon, uintptr(lpmii))
}

func SetParent(hWndChild uintptr, hWndNewParent uintptr) (uintptr, uintptr) {
	r, _, err := procSetParent.Call(hWndChild, hWndNewParent)
	return r, uintptr(err.(syscall.Errno))
}

func SetProcessDpiAwarenessContext(value uintptr) {
	procSetProcessDpiAwarenessContext.Call(value)
}

func SetProcessWindowStation(hWinSta uintptr) (uintptr, uintptr) {
	r, _, err := procSetProcessWindowStation.Call(hWinSta)
	return r, uintptr(err.(syscall.Errno))
}

func SetThreadDesktop(hDesktop uintptr) (uintptr, uintptr) {
	r, _, err := procSetThreadDesktop.Call(hDesktop)
	return r, uintptr(err.(syscall.Errno))
}

func SetTimer(hWnd uintptr, nIDEvent uintptr, uElapse uintptr, lpTimerFunc uintptr) uintptr {
	r, _, _ := procSetTimer.Call(hWnd, nIDEvent, uElapse, lpTimerFunc)
	return r
}

func SetWinEventHook(eventMin uintptr, eventMax uintptr, hmodWinEventProc uintptr, pfnWinEventProc uintptr, idProcess uintptr, idThread uintptr, dwFlags uintptr) uintptr {
	r, _, _ := procSetWinEventHook.Call(eventMin, eventMax, hmodWinEventProc, pfnWinEventProc, idProcess, idThread, dwFlags)
	return r
}

func SetWindowDisplayAffinity(hWnd uintptr, dwAffinity uintptr) uintptr {
	r, _, _ := ProcSetWindowDisplayAffinity.Call(hWnd, dwAffinity)
	return r
}

func SetWindowLongPtrW(hWnd uintptr, nIndex uintptr, dwNewLong uintptr) {
	procSetWindowLongW.Call(hWnd, nIndex, dwNewLong)
}

func SetWindowPlacement(hWnd uintptr, lpwndpl unsafe.Pointer) {
	procSetWindowPlacement.Call(hWnd, uintptr(lpwndpl))
}

func SetWindowPos(hWnd uintptr, hWndInsertAfter uintptr, x uintptr, y uintptr, cx uintptr, cy uintptr, uFlags uintptr) {
	procSetWindowPos.Call(hWnd, hWndInsertAfter, x, y, cx, cy, uFlags)
}

func SetWindowRgn(hWnd uintptr, hRgn uintptr, bRedraw uintptr) uintptr {
	r, _, _ := procSetWindowRgn.Call(hWnd, hRgn, bRedraw)
	return r
}

func SetWindowTextW(hWnd uintptr, lpString *uint16) {
	procSetWindowTextW.Call(hWnd, uintptr(unsafe.Pointer(lpString)))
}

func SetWindowsHookExW(idHook uintptr, lpfn uintptr, hmod uintptr, dwThreadId uintptr) uintptr {
	r, _, _ := procSetWindowsHookExW.Call(idHook, lpfn, hmod, dwThreadId)
	return r
}

func ShowCursor(bShow uintptr) uintptr {
	r, _, _ := procShowCursor.Call(bShow)
	return r
}

func ShowWindow(hWnd uintptr, nCmdShow uintptr) {
	procShowWindow.Call(hWnd, nCmdShow)
}

func SystemParametersInfoW(uiAction uintptr, uiParam uintptr, pvParam unsafe.Pointer, fWinIni uintptr) uintptr {
	r, _, _ := procSystemParametersInfoW.Call(uiAction, uiParam, uintptr(pvParam), fWinIni)
	return r
}

func ToUnicodeEx(wVirtKey uintptr, wScanCode uintptr, lpKeyState *byte, pwszBuff *uint16, cchBuff uintptr, wFlags uintptr, dwhkl uintptr) uintptr {
	r, _, _ := procToUnicodeEx.Call(wVirtKey, wScanCode, uintptr(unsafe.Pointer(lpKeyState)), uintptr(unsafe.Pointer(pwszBuff)), cchBuff, wFlags, dwhkl)
	return r
}

func TrackMouseEvent(lpEventTrack unsafe.Pointer) {
	procTrackMouseEvent.Call(uintptr(lpEventTrack))
}

func TrackPopupMenuEx(hMenu uintptr, uFlags uintptr, x uintptr, y uintptr, hwnd uintptr, lptpm uintptr) uintptr {
	r, _, _ := procTrackPopupMenuEx.Call(hMenu, uFlags, x, y, hwnd, lptpm)
	return r
}

func TranslateMessage(lpMsg unsafe.Pointer) {
	procTranslateMessage.Call(uintptr(lpMsg))
}

func UnhookWinEvent(hWinEventHook uintptr) {
	procUnhookWinEvent.Call(hWinEventHook)
}

func UnhookWindowsHookEx(hhk uintptr) {
	procUnhookWindowsHookEx.Call(hhk)
}

func UnloadKeyboardLayout(hkl uintptr) {
	procUnloadKeyboardLayout.Call(hkl)
}

func UnregisterClassW(lpClassName *uint16, hInstance uintptr) {
	procUnregisterClassW.Call(uintptr(unsafe.Pointer(lpClassName)), hInstance)
}

func UnregisterHotKey(hWnd uintptr, id uintptr) {
	procUnregisterHotKey.Call(hWnd, id)
}

func UnregisterPowerSettingNotification(handle uintptr) {
	procUnregisterPowerSettingNotification.Call(handle)
}

func UnregisterSuspendResumeNotification(handle uintptr) {
	ProcUnregisterSuspendResumeNotification.Call(handle)
}

func WindowFromPoint(point Point) uintptr {
	r, _, _ := procWindowFromPoint.Call(uintptr(point.X), uintptr(point.Y))
	return r
}

func KeybdEvent(bVk uintptr, bScan uintptr, dwFlags uintptr, dwExtraInfo uintptr) {
	procKeybdEvent.Call(bVk, bScan, dwFlags, dwExtraInfo)
}

func MouseEvent(dwFlags uintptr, dx uintptr, dy uintptr, dwData uintptr, dwExtraInfo uintptr) {
	procMouseEvent.Call(dwFlags, dx, dy, dwData, dwExtraInfo)
}

// 32-bit user32 has no GetWindowLongPtrW or SetWindowLongPtrW, which its
// headers define as GetWindowLongW and SetWindowLongW.
var (
	procGetWindowLongW = ModUser32.NewProc("GetWindowLongW")
	procSetWindowLongW = ModUser32.NewProc("SetWindowLongW")
)

func EnumDisplayDevicesW(lpDevice *uint16, iDevNum uintptr, lpDisplayDevice unsafe.Pointer, dwFlags uintptr) uintptr {
	r, _, _ := procEnumDisplayDevicesW.Call(uintptr(unsafe.Pointer(lpDevice)), iDevNum, uintptr(lpDisplayDevice), dwFlags)
	return r
}

func GetShellWindow() uintptr {
	r, _, _ := procGetShellWindow.Call()
	return r
}

func GetActiveWindow() uintptr {
	r, _, _ := procGetActiveWindow.Call()
	return r
}

func GetRawInputDeviceList(pRawInputDeviceList unsafe.Pointer, puiNumDevices *uint32, cbSize uintptr) uintptr {
	r, _, _ := procGetRawInputDeviceList.Call(uintptr(pRawInputDeviceList), uintptr(unsafe.Pointer(puiNumDevices)), cbSize)
	return r
}

func GetRawInputDeviceInfoW(hDevice uintptr, uiCommand uintptr, pData unsafe.Pointer, pcbSize *uint32) uintptr {
	r, _, _ := procGetRawInputDeviceInfoW.Call(hDevice, uiCommand, uintptr(pData), uintptr(unsafe.Pointer(pcbSize)))
	return r
}
