//go:build windows

package ffi

import (
	"syscall"
	"unsafe"
)

func ActivateKeyboardLayout(hkl uintptr, klfSetForProcess uintptr) uintptr {
	r, _, _ := procActivateKeyboardLayout.Call(hkl, klfSetForProcess)
	return r
}

func AdjustWindowRect(frame unsafe.Pointer, style uintptr, a2 uintptr) {
	procAdjustWindowRect.Call(uintptr(frame), style, a2)
}

func AdjustWindowRectEx(frame unsafe.Pointer, style uintptr, a2 uintptr, ex uintptr) {
	procAdjustWindowRectEx.Call(uintptr(frame), style, a2, ex)
}

func AdjustWindowRectExForDpi(frame unsafe.Pointer, style uintptr, a2 uintptr, ex uintptr, dpi uintptr) {
	ProcAdjustWindowRectExForDpi.Call(uintptr(frame), style, a2, ex, dpi)
}

func AllowSetForegroundWindow(pid uintptr) {
	procAllowSetForegroundWindow.Call(pid)
}

func AttachThreadInput(own uintptr, other uintptr, a2 uintptr) {
	procAttachThreadInput.Call(own, other, a2)
}

func BeginPaint(hwnd uintptr, ps unsafe.Pointer) {
	procBeginPaint.Call(hwnd, uintptr(ps))
}

func BringWindowToTop(hwnd uintptr) {
	procBringWindowToTop.Call(hwnd)
}

func CallNextHookEx(a0 uintptr, nCode uintptr, wParam uintptr, lParam uintptr) uintptr {
	r, _, _ := procCallNextHookEx.Call(a0, nCode, wParam, lParam)
	return r
}

func ChangeWindowMessageFilterEx(hwnd uintptr, taskbarButtonCreated uintptr, msgfltAllow uintptr, a3 uintptr) {
	procChangeWindowMessageFilterEx.Call(hwnd, taskbarButtonCreated, msgfltAllow, a3)
}

func ClientToScreen(hwnd uintptr, at unsafe.Pointer) uintptr {
	r, _, _ := procClientToScreen.Call(hwnd, uintptr(at))
	return r
}

func ClipCursor(box unsafe.Pointer) uintptr {
	r, _, _ := procClipCursor.Call(uintptr(box))
	return r
}

func CloseClipboard() {
	procCloseClipboard.Call()
}

func CloseGestureInfoHandle(lParam uintptr) {
	procCloseGestureInfoHandle.Call(lParam)
}

func CopyAcceleratorTableW(accelerators uintptr, table unsafe.Pointer, a2 uintptr) uintptr {
	r, _, _ := procCopyAcceleratorTableW.Call(accelerators, uintptr(table), a2)
	return r
}

func CreateAcceleratorTableW(table unsafe.Pointer, a1 uintptr) uintptr {
	r, _, _ := procCreateAcceleratorTableW.Call(uintptr(table), a1)
	return r
}

func CreateDesktopW(a0 *uint16, a1 uintptr, a2 uintptr, a3 uintptr, genericAll uintptr, a5 uintptr) (uintptr, uintptr) {
	r, _, err := procCreateDesktopW.Call(uintptr(unsafe.Pointer(a0)), a1, a2, a3, genericAll, a5)
	return r, uintptr(err.(syscall.Errno))
}

func CreateIconIndirect(info unsafe.Pointer) uintptr {
	r, _, _ := procCreateIconIndirect.Call(uintptr(info))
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

func CreateWindowExW(ex uintptr, className *uint16, a2 *uint16, style uintptr, cwUseDefault uintptr, cwUseDefault2 uintptr, width uintptr, height uintptr, hwnd uintptr, a9 uintptr, instance uintptr, a11 uintptr) (uintptr, uintptr) {
	r, _, err := procCreateWindowExW.Call(ex, uintptr(unsafe.Pointer(className)), uintptr(unsafe.Pointer(a2)), style, cwUseDefault, cwUseDefault2, width, height, hwnd, a9, instance, a11)
	return r, uintptr(err.(syscall.Errno))
}

func CreateWindowStationW(name *uint16, a1 uintptr, genericAll uintptr, a3 uintptr) (uintptr, uintptr) {
	r, _, err := procCreateWindowStationW.Call(uintptr(unsafe.Pointer(name)), a1, genericAll, a3)
	return r, uintptr(err.(syscall.Errno))
}

func DefWindowProcW(hwnd uintptr, message uintptr, wParam uintptr, lParam uintptr) uintptr {
	r, _, _ := ProcDefWindowProcW.Call(hwnd, message, wParam, lParam)
	return r
}

func DeleteMenu(menu uintptr, pos uintptr, mfByPosition uintptr) {
	procDeleteMenu.Call(menu, pos, mfByPosition)
}

func DestroyAcceleratorTable(accelerators uintptr) {
	procDestroyAcceleratorTable.Call(accelerators)
}

func DestroyCursor(h uintptr) {
	procDestroyCursor.Call(h)
}

func DestroyIcon(icon uintptr) {
	procDestroyIcon.Call(icon)
}

func DestroyMenu(menu uintptr) {
	procDestroyMenu.Call(menu)
}

func DestroyWindow(hwnd uintptr) {
	procDestroyWindow.Call(hwnd)
}

func DispatchMessageW(m unsafe.Pointer) {
	procDispatchMessageW.Call(uintptr(m))
}

func DisplayConfigGetDeviceInfo(adv unsafe.Pointer) uintptr {
	r, _, _ := ProcDisplayConfigGetDeviceInfo.Call(uintptr(adv))
	return r
}

func DrawMenuBar(hwnd uintptr) {
	procDrawMenuBar.Call(hwnd)
}

func DrawTextW(dc uintptr, text *uint16, a2 uintptr, box unsafe.Pointer, a4 uintptr) {
	procDrawTextW.Call(dc, uintptr(unsafe.Pointer(text)), a2, uintptr(box), a4)
}

func EmptyClipboard() (uintptr, uintptr) {
	r, _, err := procEmptyClipboard.Call()
	return r, uintptr(err.(syscall.Errno))
}

func EndMenu() {
	procEndMenu.Call()
}

func EndPaint(hwnd uintptr, ps unsafe.Pointer) {
	procEndPaint.Call(hwnd, uintptr(ps))
}

func EnumChildWindows(hwnd uintptr, frameChildCallback uintptr, query unsafe.Pointer) {
	procEnumChildWindows.Call(hwnd, frameChildCallback, uintptr(query))
}

func EnumClipboardFormats(format uintptr) (uintptr, uintptr) {
	r, _, err := procEnumClipboardFormats.Call(format)
	return r, uintptr(err.(syscall.Errno))
}

func EnumDisplayMonitors(a0 uintptr, a1 uintptr, monitorFound uintptr, a3 uintptr) {
	procEnumDisplayMonitors.Call(a0, a1, monitorFound, a3)
}

func EnumDisplaySettingsW(device *uint16, currentSettings uintptr, mode unsafe.Pointer) uintptr {
	r, _, _ := procEnumDisplaySettingsW.Call(uintptr(unsafe.Pointer(device)), currentSettings, uintptr(mode))
	return r
}

func EnumWindows(callback uintptr, a1 uintptr) {
	procEnumWindows.Call(callback, a1)
}

func FindWindowExW(parent uintptr, child uintptr, a2 *uint16, a3 uintptr) uintptr {
	r, _, _ := procFindWindowExW.Call(parent, child, uintptr(unsafe.Pointer(a2)), a3)
	return r
}

func FindWindowW(a0 *uint16, a1 *uint16) uintptr {
	r, _, _ := procFindWindowW.Call(uintptr(unsafe.Pointer(a0)), uintptr(unsafe.Pointer(a1)))
	return r
}

func GetAncestor(hwnd uintptr, gaRoot uintptr) uintptr {
	r, _, _ := procGetAncestor.Call(hwnd, gaRoot)
	return r
}

func GetAsyncKeyState(vk uintptr) uintptr {
	r, _, _ := procGetAsyncKeyState.Call(vk)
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

func GetClassNameW(hwnd uintptr, class *uint16, a2 uintptr) uintptr {
	r, _, _ := procGetClassNameW.Call(hwnd, uintptr(unsafe.Pointer(class)), a2)
	return r
}

func GetClientRect(hwnd uintptr, client unsafe.Pointer) uintptr {
	r, _, _ := procGetClientRect.Call(hwnd, uintptr(client))
	return r
}

func GetClipCursor(prior unsafe.Pointer) uintptr {
	r, _, _ := procGetClipCursor.Call(uintptr(prior))
	return r
}

func GetClipboardData(cfHDrop uintptr) uintptr {
	r, _, _ := procGetClipboardData.Call(cfHDrop)
	return r
}

func GetClipboardFormatNameW(format uintptr, name *uint16, a2 uintptr) uintptr {
	r, _, _ := procGetClipboardFormatNameW.Call(format, uintptr(unsafe.Pointer(name)), a2)
	return r
}

func GetClipboardSequenceNumber() uintptr {
	r, _, _ := procGetClipboardSequenceNumber.Call()
	return r
}

func GetCursorPos(at unsafe.Pointer) uintptr {
	r, _, _ := procGetCursorPos.Call(uintptr(at))
	return r
}

func GetDC(hwnd uintptr) uintptr {
	r, _, _ := ProcGetDC.Call(hwnd)
	return r
}

func GetDisplayConfigBufferSizes(qdcOnlyActivePaths uintptr, numPaths *uint32, numModes *uint32) uintptr {
	r, _, _ := ProcGetDisplayConfigBufferSizes.Call(qdcOnlyActivePaths, uintptr(unsafe.Pointer(numPaths)), uintptr(unsafe.Pointer(numModes)))
	return r
}

func GetDlgItem(dlg uintptr, fileName uintptr) uintptr {
	r, _, _ := procGetDlgItem.Call(dlg, fileName)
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

func GetGUIThreadInfo(thread uintptr, info unsafe.Pointer) {
	procGetGUIThreadInfo.Call(thread, uintptr(info))
}

func GetGestureInfo(lParam uintptr, gi unsafe.Pointer) uintptr {
	r, _, _ := procGetGestureInfo.Call(lParam, uintptr(gi))
	return r
}

func GetIconInfo(icon uintptr, info unsafe.Pointer) uintptr {
	r, _, _ := procGetIconInfo.Call(icon, uintptr(info))
	return r
}

func GetKeyState(vk uintptr) uintptr {
	r, _, _ := procGetKeyState.Call(vk)
	return r
}

func GetKeyboardLayout(a0 uintptr) uintptr {
	r, _, _ := procGetKeyboardLayout.Call(a0)
	return r
}

func GetKeyboardLayoutList(n uintptr, enabled *uintptr) uintptr {
	r, _, _ := procGetKeyboardLayoutList.Call(n, uintptr(unsafe.Pointer(enabled)))
	return r
}

func GetKeyboardLayoutNameW(name *uint16) uintptr {
	r, _, _ := procGetKeyboardLayoutNameW.Call(uintptr(unsafe.Pointer(name)))
	return r
}

func GetKeyboardState(saved unsafe.Pointer) uintptr {
	r, _, _ := procGetKeyboardState.Call(uintptr(saved))
	return r
}

func GetLastInputInfo(info unsafe.Pointer) uintptr {
	r, _, _ := procGetLastInputInfo.Call(uintptr(info))
	return r
}

func GetMenu(hwnd uintptr) uintptr {
	r, _, _ := procGetMenu.Call(hwnd)
	return r
}

func GetMenuItemCount(bar2 uintptr) uintptr {
	r, _, _ := procGetMenuItemCount.Call(bar2)
	return r
}

func GetMenuItemInfoW(m uintptr, i uintptr, a2 uintptr, mi unsafe.Pointer) {
	procGetMenuItemInfoW.Call(m, i, a2, uintptr(mi))
}

func GetMenuStringW(menu uintptr, i uintptr, buf *uint16, a3 uintptr, mfByPosition uintptr) {
	procGetMenuStringW.Call(menu, i, uintptr(unsafe.Pointer(buf)), a3, mfByPosition)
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

func GetMessageW(m unsafe.Pointer, a1 uintptr, a2 uintptr, a3 uintptr) uintptr {
	r, _, _ := procGetMessageW.Call(uintptr(m), a1, a2, a3)
	return r
}

func GetMonitorInfoW(monitor uintptr, mi unsafe.Pointer) uintptr {
	r, _, _ := procGetMonitorInfoW.Call(monitor, uintptr(mi))
	return r
}

func GetParent(child uintptr) uintptr {
	r, _, _ := procGetParent.Call(child)
	return r
}

func GetPointerDeviceRects(sourceDevice uintptr, device unsafe.Pointer, display unsafe.Pointer) {
	procGetPointerDeviceRects.Call(sourceDevice, uintptr(device), uintptr(display))
}

func GetPointerInfo(id uintptr, pointerInfo unsafe.Pointer) uintptr {
	r, _, _ := procGetPointerInfo.Call(id, uintptr(pointerInfo))
	return r
}

func GetPointerPenInfo(id uintptr, pen unsafe.Pointer) uintptr {
	r, _, _ := procGetPointerPenInfo.Call(id, uintptr(pen))
	return r
}

func GetPointerPenInfoHistory(id uintptr, count *uint32, history unsafe.Pointer) uintptr {
	r, _, _ := procGetPointerPenInfoHistory.Call(id, uintptr(unsafe.Pointer(count)), uintptr(history))
	return r
}

func GetPointerTouchInfo(id uintptr, info unsafe.Pointer) uintptr {
	r, _, _ := procGetPointerTouchInfo.Call(id, uintptr(info))
	return r
}

func GetPointerType(id uintptr, kind *uint32) uintptr {
	r, _, _ := procGetPointerType.Call(id, uintptr(unsafe.Pointer(kind)))
	return r
}

func GetRawInputData(handle uintptr, input uintptr, raw unsafe.Pointer, size *uint32, a4 uintptr) uintptr {
	r, _, _ := procGetRawInputData.Call(handle, input, uintptr(raw), uintptr(unsafe.Pointer(size)), a4)
	return r
}

func GetRegisteredRawInputDevices(devices unsafe.Pointer, count *uint32, size uintptr) (uintptr, uintptr) {
	r, _, err := procGetRegisteredRawInputDevices.Call(uintptr(devices), uintptr(unsafe.Pointer(count)), size)
	return r, uintptr(err.(syscall.Errno))
}

func GetSysColor(nIndex uintptr) uintptr {
	r, _, _ := procGetSysColor.Call(nIndex)
	return r
}

func GetSystemMetrics(smCXDoubleClk uintptr) uintptr {
	r, _, _ := procGetSystemMetrics.Call(smCXDoubleClk)
	return r
}

func GetSystemMetricsForDpi(smCxPaddedBorder uintptr, dpi uintptr) uintptr {
	r, _, _ := ProcGetSystemMetricsForDpi.Call(smCxPaddedBorder, dpi)
	return r
}

func GetWindow(at uintptr, gwOwner uintptr) uintptr {
	r, _, _ := procGetWindow.Call(at, gwOwner)
	return r
}

func GetWindowDisplayAffinity(hwnd uintptr, got *uint32) uintptr {
	r, _, _ := procGetWindowDisplayAffinity.Call(hwnd, uintptr(unsafe.Pointer(got)))
	return r
}

func GetWindowLongPtrW(hwnd uintptr, gwlStyle uintptr) uintptr {
	r, _, _ := procGetWindowLongW.Call(hwnd, gwlStyle)
	return r
}

func GetWindowPlacement(hwnd uintptr, savedPlace unsafe.Pointer) uintptr {
	r, _, _ := procGetWindowPlacement.Call(hwnd, uintptr(savedPlace))
	return r
}

func GetWindowRect(hwnd uintptr, outer unsafe.Pointer) (uintptr, uintptr) {
	r, _, err := procGetWindowRect.Call(hwnd, uintptr(outer))
	return r, uintptr(err.(syscall.Errno))
}

func GetWindowRgnBox(child uintptr, region unsafe.Pointer) {
	procGetWindowRgnBox.Call(child, uintptr(region))
}

func GetWindowTextLengthW(hwnd uintptr) uintptr {
	r, _, _ := procGetWindowTextLengthW.Call(hwnd)
	return r
}

func GetWindowTextW(hwnd uintptr, buf *uint16, a2 uintptr) uintptr {
	r, _, _ := procGetWindowTextW.Call(hwnd, uintptr(unsafe.Pointer(buf)), a2)
	return r
}

func GetWindowThreadProcessId(fg uintptr, pid *uint32) uintptr {
	r, _, _ := procGetWindowThreadProcessId.Call(fg, uintptr(unsafe.Pointer(pid)))
	return r
}

func InsertMenuItemW(menu uintptr, pos uintptr, a2 uintptr, mi unsafe.Pointer) {
	procInsertMenuItemW.Call(menu, pos, a2, uintptr(mi))
}

func InvalidateRect(hwnd uintptr, a1 uintptr, a2 uintptr) {
	procInvalidateRect.Call(hwnd, a1, a2)
}

func IsChild(hwnd uintptr, hwnd2 uintptr) uintptr {
	r, _, _ := procIsChild.Call(hwnd, hwnd2)
	return r
}

func IsClipboardFormatAvailable(cf uintptr) uintptr {
	r, _, _ := procIsClipboardFormatAvailable.Call(cf)
	return r
}

func IsIconic(hwnd uintptr) uintptr {
	r, _, _ := procIsIconic.Call(hwnd)
	return r
}

func IsWindow(hwnd uintptr) uintptr {
	r, _, _ := procIsWindow.Call(hwnd)
	return r
}

func IsWindowVisible(hwnd uintptr) uintptr {
	r, _, _ := procIsWindowVisible.Call(hwnd)
	return r
}

func IsZoomed(hwnd uintptr) uintptr {
	r, _, _ := procIsZoomed.Call(hwnd)
	return r
}

func KillTimer(hwnd uintptr, longPressTimer uintptr) {
	procKillTimer.Call(hwnd, longPressTimer)
}

func LoadCursorW(a0 uintptr, idcArrow uintptr) uintptr {
	r, _, _ := procLoadCursorW.Call(a0, idcArrow)
	return r
}

func LoadIconW(instance uintptr, appIcon uintptr) uintptr {
	r, _, _ := procLoadIconW.Call(instance, appIcon)
	return r
}

func LoadImageW(instance uintptr, appIcon uintptr, imageIcon uintptr, a3 uintptr, a4 uintptr, a5 uintptr) uintptr {
	r, _, _ := procLoadImageW.Call(instance, appIcon, imageIcon, a3, a4, a5)
	return r
}

func LoadKeyboardLayoutW(klid *uint16, klfNoTellShell uintptr) uintptr {
	r, _, _ := procLoadKeyboardLayoutW.Call(uintptr(unsafe.Pointer(klid)), klfNoTellShell)
	return r
}

func MBGetString(a0 uintptr) uintptr {
	r, _, _ := ProcMBGetString.Call(a0)
	return r
}

func MapVirtualKeyExW(scan uintptr, scanToVirtualKey uintptr, layout uintptr) uintptr {
	r, _, _ := procMapVirtualKeyExW.Call(scan, scanToVirtualKey, layout)
	return r
}

func MapVirtualKeyW(k uintptr, mapvkVKToChar uintptr) uintptr {
	r, _, _ := procMapVirtualKeyW.Call(k, mapvkVKToChar)
	return r
}

func MapWindowPoints(hwnd uintptr, hwnd2 uintptr, at unsafe.Pointer, a3 uintptr) {
	procMapWindowPoints.Call(hwnd, hwnd2, uintptr(at), a3)
}

func MonitorFromRect(bounds unsafe.Pointer, monitorDefaultNear uintptr) uintptr {
	r, _, _ := procMonitorFromRect.Call(uintptr(bounds), monitorDefaultNear)
	return r
}

func MonitorFromWindow(hwnd uintptr, monitorDefaultNear uintptr) uintptr {
	r, _, _ := procMonitorFromWindow.Call(hwnd, monitorDefaultNear)
	return r
}

func OpenClipboard(hwnd uintptr) (uintptr, uintptr) {
	r, _, err := procOpenClipboard.Call(hwnd)
	return r, uintptr(err.(syscall.Errno))
}

func PeekMessageW(m unsafe.Pointer, a1 uintptr, a2 uintptr, a3 uintptr, pmNoRemove uintptr) uintptr {
	r, _, _ := procPeekMessageW.Call(uintptr(m), a1, a2, a3, pmNoRemove)
	return r
}

func PostMessageW(hwnd uintptr, wmClose uintptr, mkLButton uintptr, at uintptr) (uintptr, uintptr) {
	r, _, err := procPostMessageW.Call(hwnd, wmClose, mkLButton, at)
	return r, uintptr(err.(syscall.Errno))
}

func PostQuitMessage(code uintptr) {
	procPostQuitMessage.Call(code)
}

func PostThreadMessageW(threadID uintptr, wmQuit uintptr, a2 uintptr, a3 uintptr) {
	procPostThreadMessageW.Call(threadID, wmQuit, a2, a3)
}

func PrintWindow(hwnd uintptr, mem uintptr, clientOnly uintptr) uintptr {
	r, _, _ := procPrintWindow.Call(hwnd, mem, clientOnly)
	return r
}

func QueryDisplayConfig(qdcOnlyActivePaths uintptr, numPaths *uint32, paths unsafe.Pointer, numModes *uint32, modes unsafe.Pointer, a5 uintptr) uintptr {
	r, _, _ := ProcQueryDisplayConfig.Call(qdcOnlyActivePaths, uintptr(unsafe.Pointer(numPaths)), uintptr(paths), uintptr(unsafe.Pointer(numModes)), uintptr(modes), a5)
	return r
}

func RegisterClassExW(wc unsafe.Pointer) (uintptr, uintptr) {
	r, _, err := procRegisterClassExW.Call(uintptr(wc))
	return r, uintptr(err.(syscall.Errno))
}

func RegisterClipboardFormatW(name *uint16) (uintptr, uintptr) {
	r, _, err := procRegisterClipboardFormatW.Call(uintptr(unsafe.Pointer(name)))
	return r, uintptr(err.(syscall.Errno))
}

func RegisterHotKey(hwnd uintptr, probe uintptr, a2 uintptr, vk uintptr) (uintptr, uintptr) {
	r, _, err := procRegisterHotKey.Call(hwnd, probe, a2, vk)
	return r, uintptr(err.(syscall.Errno))
}

func RegisterPowerSettingNotification(hwnd uintptr, guidBatteryPercentage unsafe.Pointer, deviceNotifyWindowHandle uintptr) uintptr {
	r, _, _ := procRegisterPowerSettingNotification.Call(hwnd, uintptr(guidBatteryPercentage), deviceNotifyWindowHandle)
	return r
}

func RegisterRawInputDevices(registration unsafe.Pointer, a1 uintptr, a2 uintptr) uintptr {
	r, _, _ := procRegisterRawInputDevices.Call(uintptr(registration), a1, a2)
	return r
}

func RegisterSuspendResumeNotification(hwnd uintptr, deviceNotifyWindowHandle uintptr) uintptr {
	r, _, _ := ProcRegisterSuspendResumeNotification.Call(hwnd, deviceNotifyWindowHandle)
	return r
}

func RegisterWindowMessageW(a0 *uint16) uintptr {
	r, _, _ := procRegisterWindowMessageW.Call(uintptr(unsafe.Pointer(a0)))
	return r
}

func ReleaseCapture() {
	procReleaseCapture.Call()
}

func ReleaseDC(hwnd uintptr, dc uintptr) uintptr {
	r, _, _ := procReleaseDC.Call(hwnd, dc)
	return r
}

func ScreenToClient(hwnd uintptr, at unsafe.Pointer) uintptr {
	r, _, _ := procScreenToClient.Call(hwnd, uintptr(at))
	return r
}

func SendMessageTimeoutW(hwnd uintptr, a1 uintptr, a2 uintptr, buf *uint16, smtoAbortIfHung uintptr, a5 uintptr, result *uintptr) (uintptr, uintptr) {
	r, _, err := procSendMessageTimeoutW.Call(hwnd, a1, a2, uintptr(unsafe.Pointer(buf)), smtoAbortIfHung, a5, uintptr(unsafe.Pointer(result)))
	return r, uintptr(err.(syscall.Errno))
}

func SendMessageW(hwnd uintptr, msg uintptr, wParam uintptr, lParam uintptr) uintptr {
	r, _, _ := procSendMessageW.Call(hwnd, msg, wParam, lParam)
	return r
}

func SetCapture(hwnd uintptr) {
	procSetCapture.Call(hwnd)
}

func SetClipboardData(format uintptr, h uintptr) (uintptr, uintptr) {
	r, _, err := procSetClipboardData.Call(format, h)
	return r, uintptr(err.(syscall.Errno))
}

func SetCursor(cursor uintptr) uintptr {
	r, _, _ := procSetCursor.Call(cursor)
	return r
}

func SetCursorPos(x uintptr, y uintptr) {
	procSetCursorPos.Call(x, y)
}

func SetFocus(hwnd uintptr) {
	procSetFocus.Call(hwnd)
}

func SetForegroundWindow(hwnd uintptr) {
	procSetForegroundWindow.Call(hwnd)
}

func SetGestureConfig(hwnd uintptr, a1 uintptr, a2 uintptr, configs unsafe.Pointer, a4 uintptr) {
	procSetGestureConfig.Call(hwnd, a1, a2, uintptr(configs), a4)
}

func SetKeyboardState(saved unsafe.Pointer) {
	procSetKeyboardState.Call(uintptr(saved))
}

func SetLayeredWindowAttributes(hwnd uintptr, a1 uintptr, a2 uintptr, lwaAlpha uintptr) {
	procSetLayeredWindowAttributes.Call(hwnd, a1, a2, lwaAlpha)
}

func SetMenu(hwnd uintptr, bar uintptr) {
	procSetMenu.Call(hwnd, bar)
}

func SetMenuItemInfoW(menu uintptr, pos uintptr, a2 uintptr, mi unsafe.Pointer) {
	procSetMenuItemInfoW.Call(menu, pos, a2, uintptr(mi))
}

func SetParent(hwnd uintptr, hwnd2 uintptr) (uintptr, uintptr) {
	r, _, err := procSetParent.Call(hwnd, hwnd2)
	return r, uintptr(err.(syscall.Errno))
}

func SetProcessDpiAwarenessContext(perMonitorAwareV2 uintptr) {
	procSetProcessDpiAwarenessContext.Call(perMonitorAwareV2)
}

func SetProcessWindowStation(station uintptr) (uintptr, uintptr) {
	r, _, err := procSetProcessWindowStation.Call(station)
	return r, uintptr(err.(syscall.Errno))
}

func SetThreadDesktop(desktop uintptr) (uintptr, uintptr) {
	r, _, err := procSetThreadDesktop.Call(desktop)
	return r, uintptr(err.(syscall.Errno))
}

func SetTimer(hwnd uintptr, caretTimer uintptr, passMillis uintptr, a3 uintptr) uintptr {
	r, _, _ := procSetTimer.Call(hwnd, caretTimer, passMillis, a3)
	return r
}

func SetWinEventHook(eventObjectLocationChange uintptr, eventObjectLocationChange2 uintptr, a2 uintptr, frontmostEvent uintptr, pid uintptr, a5 uintptr, winEventOutOfContext uintptr) uintptr {
	r, _, _ := procSetWinEventHook.Call(eventObjectLocationChange, eventObjectLocationChange2, a2, frontmostEvent, pid, a5, winEventOutOfContext)
	return r
}

func SetWindowDisplayAffinity(hwnd uintptr, affinity uintptr) uintptr {
	r, _, _ := ProcSetWindowDisplayAffinity.Call(hwnd, affinity)
	return r
}

func SetWindowLongPtrW(hwnd uintptr, gwlStyle uintptr, next uintptr) {
	procSetWindowLongW.Call(hwnd, gwlStyle, next)
}

func SetWindowPlacement(hwnd uintptr, savedPlace unsafe.Pointer) {
	procSetWindowPlacement.Call(hwnd, uintptr(savedPlace))
}

func SetWindowPos(hwnd uintptr, hwndTopmost uintptr, left uintptr, top uintptr, cx uintptr, cy uintptr, flags uintptr) {
	procSetWindowPos.Call(hwnd, hwndTopmost, left, top, cx, cy, flags)
}

func SetWindowRgn(hwnd uintptr, region uintptr, a2 uintptr) uintptr {
	r, _, _ := procSetWindowRgn.Call(hwnd, region, a2)
	return r
}

func SetWindowTextW(hwnd uintptr, a1 *uint16) {
	procSetWindowTextW.Call(hwnd, uintptr(unsafe.Pointer(a1)))
}

func SetWindowsHookExW(whMouseLL uintptr, a1 uintptr, inst uintptr, a3 uintptr) uintptr {
	r, _, _ := procSetWindowsHookExW.Call(whMouseLL, a1, inst, a3)
	return r
}

func ShowCursor(a0 uintptr) uintptr {
	r, _, _ := procShowCursor.Call(a0)
	return r
}

func ShowWindow(hwnd uintptr, swHide uintptr) {
	procShowWindow.Call(hwnd, swHide)
}

func SystemParametersInfoW(action uintptr, size uintptr, animation unsafe.Pointer, a3 uintptr) uintptr {
	r, _, _ := procSystemParametersInfoW.Call(action, size, uintptr(animation), a3)
	return r
}

func ToUnicodeEx(vk uintptr, scan uintptr, state *byte, chars *uint16, a4 uintptr, keepKeyboardState uintptr, layout uintptr) uintptr {
	r, _, _ := procToUnicodeEx.Call(vk, scan, uintptr(unsafe.Pointer(state)), uintptr(unsafe.Pointer(chars)), a4, keepKeyboardState, layout)
	return r
}

func TrackMouseEvent(t unsafe.Pointer) {
	procTrackMouseEvent.Call(uintptr(t))
}

func TrackPopupMenuEx(menu uintptr, flags uintptr, x uintptr, y uintptr, hwnd uintptr, params uintptr) uintptr {
	r, _, _ := procTrackPopupMenuEx.Call(menu, flags, x, y, hwnd, params)
	return r
}

func TranslateMessage(m unsafe.Pointer) {
	procTranslateMessage.Call(uintptr(m))
}

func UnhookWinEvent(frontmostFront uintptr) {
	procUnhookWinEvent.Call(frontmostFront)
}

func UnhookWindowsHookEx(hook uintptr) {
	procUnhookWindowsHookEx.Call(hook)
}

func UnloadKeyboardLayout(hkl uintptr) {
	procUnloadKeyboardLayout.Call(hkl)
}

func UnregisterClassW(name *uint16, instance uintptr) {
	procUnregisterClassW.Call(uintptr(unsafe.Pointer(name)), instance)
}

func UnregisterHotKey(hwnd uintptr, probe uintptr) {
	procUnregisterHotKey.Call(hwnd, probe)
}

func UnregisterPowerSettingNotification(batteryNotification uintptr) {
	procUnregisterPowerSettingNotification.Call(batteryNotification)
}

func UnregisterSuspendResumeNotification(suspendResumeNotification uintptr) {
	ProcUnregisterSuspendResumeNotification.Call(suspendResumeNotification)
}

func WindowFromPoint(pt Point) uintptr {
	r, _, _ := procWindowFromPoint.Call(uintptr(pt.X), uintptr(pt.Y))
	return r
}

func KeybdEvent(vkEscape uintptr, scan uintptr, keyUp uintptr, a3 uintptr) {
	procKeybdEvent.Call(vkEscape, scan, keyUp, a3)
}

func MouseEvent(leftUp uintptr, a1 uintptr, a2 uintptr, data uintptr, a4 uintptr) {
	procMouseEvent.Call(leftUp, a1, a2, data, a4)
}

// 32-bit user32 has no GetWindowLongPtrW or SetWindowLongPtrW, which its
// headers define as GetWindowLongW and SetWindowLongW.
var (
	procGetWindowLongW = ModUser32.NewProc("GetWindowLongW")
	procSetWindowLongW = ModUser32.NewProc("SetWindowLongW")
)

func EnumDisplayDevicesW(device *uint16, index uintptr, dd unsafe.Pointer, flags uintptr) uintptr {
	r, _, _ := procEnumDisplayDevicesW.Call(uintptr(unsafe.Pointer(device)), index, uintptr(dd), flags)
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

func GetRawInputDeviceList(list unsafe.Pointer, count *uint32, size uintptr) uintptr {
	r, _, _ := procGetRawInputDeviceList.Call(uintptr(list), uintptr(unsafe.Pointer(count)), size)
	return r
}

func GetRawInputDeviceInfoW(device uintptr, command uintptr, data unsafe.Pointer, size *uint32) uintptr {
	r, _, _ := procGetRawInputDeviceInfoW.Call(device, command, uintptr(data), uintptr(unsafe.Pointer(size)))
	return r
}
