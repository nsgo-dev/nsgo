//go:build windows

package ffi

import (
	"golang.org/x/sys/windows"
	"syscall"
)

// The libraries and functions the C declarations call, which Windows
// loads when one is first called.

var (
	modAdvapi32 = syscall.NewLazyDLL("advapi32.dll")

	procConvertSecurityDescriptorToStringSecurityDescriptorW = modAdvapi32.NewProc("ConvertSecurityDescriptorToStringSecurityDescriptorW")
	procConvertStringSecurityDescriptorToSecurityDescriptorW = modAdvapi32.NewProc("ConvertStringSecurityDescriptorToSecurityDescriptorW")
	procCredDeleteW                                          = modAdvapi32.NewProc("CredDeleteW")
	procCredFree                                             = modAdvapi32.NewProc("CredFree")
	procCredReadW                                            = modAdvapi32.NewProc("CredReadW")
	procCredWriteW                                           = modAdvapi32.NewProc("CredWriteW")
	procGetSecurityInfo                                      = modAdvapi32.NewProc("GetSecurityInfo")
	procRegCreateKeyExW                                      = modAdvapi32.NewProc("RegCreateKeyExW")
	procRegDeleteTreeW                                       = modAdvapi32.NewProc("RegDeleteTreeW")
	procRegDeleteValueW                                      = modAdvapi32.NewProc("RegDeleteValueW")
	procRegSetValueExW                                       = modAdvapi32.NewProc("RegSetValueExW")
)

var (
	modAvrt = syscall.NewLazyDLL("avrt.dll")

	ProcAvRevertMmThreadCharacteristics = modAvrt.NewProc("AvRevertMmThreadCharacteristics")
	ProcAvSetMmThreadCharacteristicsW   = modAvrt.NewProc("AvSetMmThreadCharacteristicsW")
)

var (
	ModCombase = syscall.NewLazyDLL("combase.dll")

	procRoActivateInstance        = ModCombase.NewProc("RoActivateInstance")
	ProcRoGetActivationFactory    = ModCombase.NewProc("RoGetActivationFactory")
	procRoInitialize              = ModCombase.NewProc("RoInitialize")
	procRoUninitialize            = ModCombase.NewProc("RoUninitialize")
	ProcWindowsCreateString       = ModCombase.NewProc("WindowsCreateString")
	ProcWindowsDeleteString       = ModCombase.NewProc("WindowsDeleteString")
	procWindowsGetStringRawBuffer = ModCombase.NewProc("WindowsGetStringRawBuffer")
)

var (
	modComctl32 = syscall.NewLazyDLL("comctl32.dll")

	ProcDefSubclassProc      = modComctl32.NewProc("DefSubclassProc")
	ProcRemoveWindowSubclass = modComctl32.NewProc("RemoveWindowSubclass")
	ProcSetWindowSubclass    = modComctl32.NewProc("SetWindowSubclass")
)

var (
	modComdlg32 = syscall.NewLazyDLL("comdlg32.dll")

	procCommDlgExtendedError = modComdlg32.NewProc("CommDlgExtendedError")
	procGetOpenFileNameW     = modComdlg32.NewProc("GetOpenFileNameW")
)

var (
	modD2d1 = syscall.NewLazyDLL("d2d1.dll")

	procD2D1CreateFactory = modD2d1.NewProc("D2D1CreateFactory")
)

var (
	modD3d11 = syscall.NewLazyDLL("d3d11.dll")

	procCreateDirect3D11DeviceFromDXGIDevice = modD3d11.NewProc("CreateDirect3D11DeviceFromDXGIDevice")
	procD3D11CreateDevice                    = modD3d11.NewProc("D3D11CreateDevice")
)

var (
	modD3dcompiler47 = syscall.NewLazyDLL("d3dcompiler_47.dll")

	ProcD3DCompile = modD3dcompiler47.NewProc("D3DCompile")
)

var (
	modDcomp = syscall.NewLazyDLL("dcomp.dll")

	ProcDCompositionCreateDevice2 = modDcomp.NewProc("DCompositionCreateDevice2")
)

var (
	modDnsapi = windows.NewLazySystemDLL("dnsapi.dll")

	ProcDnsServiceBrowse            = modDnsapi.NewProc("DnsServiceBrowse")
	ProcDnsServiceBrowseCancel      = modDnsapi.NewProc("DnsServiceBrowseCancel")
	ProcDnsServiceConstructInstance = modDnsapi.NewProc("DnsServiceConstructInstance")
	ProcDnsServiceDeRegister        = modDnsapi.NewProc("DnsServiceDeRegister")
	ProcDnsServiceFreeInstance      = modDnsapi.NewProc("DnsServiceFreeInstance")
	ProcDnsServiceRegister          = modDnsapi.NewProc("DnsServiceRegister")
	ProcDnsServiceResolve           = modDnsapi.NewProc("DnsServiceResolve")
	ProcDnsServiceResolveCancel     = modDnsapi.NewProc("DnsServiceResolveCancel")
)

var (
	ModDwmapi = syscall.NewLazyDLL("dwmapi.dll")

	procDwmExtendFrameIntoClientArea = ModDwmapi.NewProc("DwmExtendFrameIntoClientArea")
	procDwmFlush                     = ModDwmapi.NewProc("DwmFlush")
	procDwmGetCompositionTimingInfo  = ModDwmapi.NewProc("DwmGetCompositionTimingInfo")
	ProcDwmGetWindowAttribute        = ModDwmapi.NewProc("DwmGetWindowAttribute")
	ProcDwmSetWindowAttribute        = ModDwmapi.NewProc("DwmSetWindowAttribute")
)

var (
	modDwrite = syscall.NewLazyDLL("dwrite.dll")

	procDWriteCreateFactory = modDwrite.NewProc("DWriteCreateFactory")
)

var (
	modDxgi = syscall.NewLazyDLL("dxgi.dll")

	ProcCreateDXGIFactory1 = modDxgi.NewProc("CreateDXGIFactory1")
)

var (
	ModGdi32 = syscall.NewLazyDLL("gdi32.dll")

	procBitBlt                 = ModGdi32.NewProc("BitBlt")
	procChoosePixelFormat      = ModGdi32.NewProc("ChoosePixelFormat")
	procCombineRgn             = ModGdi32.NewProc("CombineRgn")
	procCreateBitmap           = ModGdi32.NewProc("CreateBitmap")
	procCreateCompatibleBitmap = ModGdi32.NewProc("CreateCompatibleBitmap")
	procCreateCompatibleDC     = ModGdi32.NewProc("CreateCompatibleDC")
	procCreateDIBSection       = ModGdi32.NewProc("CreateDIBSection")
	procCreateFontW            = ModGdi32.NewProc("CreateFontW")
	procCreateRectRgn          = ModGdi32.NewProc("CreateRectRgn")
	procCreateRoundRectRgn     = ModGdi32.NewProc("CreateRoundRectRgn")
	procDeleteDC               = ModGdi32.NewProc("DeleteDC")
	procDeleteObject           = ModGdi32.NewProc("DeleteObject")
	procGetDIBits              = ModGdi32.NewProc("GetDIBits")
	procGetObjectW             = ModGdi32.NewProc("GetObjectW")
	procGetPixel               = ModGdi32.NewProc("GetPixel")
	procSelectObject           = ModGdi32.NewProc("SelectObject")
	procSetBkMode              = ModGdi32.NewProc("SetBkMode")
	procSetPixelFormat         = ModGdi32.NewProc("SetPixelFormat")
	procSetTextColor           = ModGdi32.NewProc("SetTextColor")
)

var (
	ModIcu = syscall.NewLazyDLL("icu.dll")

	ProcUcalGetTimeZoneIDForWindowsID = ModIcu.NewProc("ucal_getTimeZoneIDForWindowsID")
)

var (
	modIphlpapi = syscall.NewLazyDLL("iphlpapi.dll")

	procCancelMibChangeNotify2  = modIphlpapi.NewProc("CancelMibChangeNotify2")
	procNotifyIpInterfaceChange = modIphlpapi.NewProc("NotifyIpInterfaceChange")
)

var (
	modImm32 = syscall.NewLazyDLL("imm32.dll")

	procImmAssociateContextEx    = modImm32.NewProc("ImmAssociateContextEx")
	procImmGetCandidateWindow    = modImm32.NewProc("ImmGetCandidateWindow")
	procImmGetCompositionStringW = modImm32.NewProc("ImmGetCompositionStringW")
	procImmGetCompositionWindow  = modImm32.NewProc("ImmGetCompositionWindow")
	procImmGetContext            = modImm32.NewProc("ImmGetContext")
	procImmGetOpenStatus         = modImm32.NewProc("ImmGetOpenStatus")
	procImmIsIME                 = modImm32.NewProc("ImmIsIME")
	procImmNotifyIME             = modImm32.NewProc("ImmNotifyIME")
	procImmReleaseContext        = modImm32.NewProc("ImmReleaseContext")
	procImmSetCandidateWindow    = modImm32.NewProc("ImmSetCandidateWindow")
	procImmSetCompositionStringW = modImm32.NewProc("ImmSetCompositionStringW")
	procImmSetCompositionWindow  = modImm32.NewProc("ImmSetCompositionWindow")
	procImmSetOpenStatus         = modImm32.NewProc("ImmSetOpenStatus")
)

var (
	ModKernel32 = syscall.NewLazyDLL("kernel32.dll")

	procCloseHandle                      = ModKernel32.NewProc("CloseHandle")
	procConnectNamedPipe                 = ModKernel32.NewProc("ConnectNamedPipe")
	procCreateEventW                     = ModKernel32.NewProc("CreateEventW")
	procCreateFileW                      = ModKernel32.NewProc("CreateFileW")
	procCreateMemoryResourceNotification = ModKernel32.NewProc("CreateMemoryResourceNotification")
	procCreateMutexW                     = ModKernel32.NewProc("CreateMutexW")
	procCreateNamedPipeW                 = ModKernel32.NewProc("CreateNamedPipeW")
	procDisconnectNamedPipe              = ModKernel32.NewProc("DisconnectNamedPipe")
	ProcGetApplicationUserModelId        = ModKernel32.NewProc("GetApplicationUserModelId")
	ProcGetCurrentPackageFamilyName      = ModKernel32.NewProc("GetCurrentPackageFamilyName")
	procGetCurrentPackageFullName        = ModKernel32.NewProc("GetCurrentPackageFullName")
	procGetCurrentThreadId               = ModKernel32.NewProc("GetCurrentThreadId")
	procGetDiskFreeSpaceExW              = ModKernel32.NewProc("GetDiskFreeSpaceExW")
	procGetDynamicTimeZoneInformation    = ModKernel32.NewProc("GetDynamicTimeZoneInformation")
	procGetFinalPathNameByHandleW        = ModKernel32.NewProc("GetFinalPathNameByHandleW")
	procGetLocaleInfoEx                  = ModKernel32.NewProc("GetLocaleInfoEx")
	procGetModuleHandleW                 = ModKernel32.NewProc("GetModuleHandleW")
	procGetNamedPipeServerProcessId      = ModKernel32.NewProc("GetNamedPipeServerProcessId")
	procGetNamedPipeServerSessionId      = ModKernel32.NewProc("GetNamedPipeServerSessionId")
	procGetProcAddress                   = ModKernel32.NewProc("GetProcAddress")
	procGetSystemPowerStatus             = ModKernel32.NewProc("GetSystemPowerStatus")
	procGetThreadPreferredUILanguages    = ModKernel32.NewProc("GetThreadPreferredUILanguages")
	procGetTickCount                     = ModKernel32.NewProc("GetTickCount")
	procGetUserDefaultLocaleName         = ModKernel32.NewProc("GetUserDefaultLocaleName")
	procGlobalAlloc                      = ModKernel32.NewProc("GlobalAlloc")
	procGlobalFlags                      = ModKernel32.NewProc("GlobalFlags")
	procGlobalFree                       = ModKernel32.NewProc("GlobalFree")
	procGlobalLock                       = ModKernel32.NewProc("GlobalLock")
	procGlobalMemoryStatusEx             = ModKernel32.NewProc("GlobalMemoryStatusEx")
	procGlobalSize                       = ModKernel32.NewProc("GlobalSize")
	procGlobalUnlock                     = ModKernel32.NewProc("GlobalUnlock")
	procOpenProcess                      = ModKernel32.NewProc("OpenProcess")
	procPowerClearRequest                = ModKernel32.NewProc("PowerClearRequest")
	procPowerCreateRequest               = ModKernel32.NewProc("PowerCreateRequest")
	procPowerSetRequest                  = ModKernel32.NewProc("PowerSetRequest")
	procProcessIdToSessionId             = ModKernel32.NewProc("ProcessIdToSessionId")
	procQueryFullProcessImageNameW       = ModKernel32.NewProc("QueryFullProcessImageNameW")
	procQueryMemoryResourceNotification  = ModKernel32.NewProc("QueryMemoryResourceNotification")
	procQueryPerformanceCounter          = ModKernel32.NewProc("QueryPerformanceCounter")
	procQueryPerformanceFrequency        = ModKernel32.NewProc("QueryPerformanceFrequency")
	procReadFile                         = ModKernel32.NewProc("ReadFile")
	procResetEvent                       = ModKernel32.NewProc("ResetEvent")
	procRtlMoveMemory                    = ModKernel32.NewProc("RtlMoveMemory")
	procSetEvent                         = ModKernel32.NewProc("SetEvent")
	procSetLastError                     = ModKernel32.NewProc("SetLastError")
	procSetProcessPreferredUILanguages   = ModKernel32.NewProc("SetProcessPreferredUILanguages")
	procSetThreadPreferredUILanguages    = ModKernel32.NewProc("SetThreadPreferredUILanguages")
	procSetUnhandledExceptionFilter      = ModKernel32.NewProc("SetUnhandledExceptionFilter")
	procSleep                            = ModKernel32.NewProc("Sleep")
	procWaitForMultipleObjects           = ModKernel32.NewProc("WaitForMultipleObjects")
	procWaitForSingleObject              = ModKernel32.NewProc("WaitForSingleObject")
	procWriteFile                        = ModKernel32.NewProc("WriteFile")
	procLstrlenW                         = ModKernel32.NewProc("lstrlenW")
)

var (
	modMf = syscall.NewLazyDLL("mf.dll")

	ProcMFEnumDeviceSources = modMf.NewProc("MFEnumDeviceSources")
)

var (
	modMfplat = syscall.NewLazyDLL("mfplat.dll")

	ProcMFCreateAttributes           = modMfplat.NewProc("MFCreateAttributes")
	procMFCreateDXGIDeviceManager    = modMfplat.NewProc("MFCreateDXGIDeviceManager")
	ProcMFCreateMFByteStreamOnStream = modMfplat.NewProc("MFCreateMFByteStreamOnStream")
	ProcMFCreateMediaType            = modMfplat.NewProc("MFCreateMediaType")
	procMFCreateMemoryBuffer         = modMfplat.NewProc("MFCreateMemoryBuffer")
	procMFCreateSample               = modMfplat.NewProc("MFCreateSample")
	ProcMFStartup                    = modMfplat.NewProc("MFStartup")
)

var (
	modMfreadwrite = syscall.NewLazyDLL("mfreadwrite.dll")

	ProcMFCreateSourceReaderFromByteStream = modMfreadwrite.NewProc("MFCreateSourceReaderFromByteStream")
	ProcMFCreateSourceReaderFromURL        = modMfreadwrite.NewProc("MFCreateSourceReaderFromURL")
)

var (
	modMsftedit = syscall.NewLazyDLL("msftedit.dll")

	ProcCreateTextServices   = modMsftedit.NewProc("CreateTextServices")
	ProcShutdownTextServices = modMsftedit.NewProc("ShutdownTextServices")
)

var (
	modNtdll = syscall.NewLazyDLL("ntdll.dll")

	procRtlGetVersion = modNtdll.NewProc("RtlGetVersion")
)

var (
	ModOle32 = syscall.NewLazyDLL("ole32.dll")

	procCLSIDFromString       = ModOle32.NewProc("CLSIDFromString")
	procCoCreateInstance      = ModOle32.NewProc("CoCreateInstance")
	procCoGetApartmentType    = ModOle32.NewProc("CoGetApartmentType")
	procCoInitializeEx        = ModOle32.NewProc("CoInitializeEx")
	procCoRegisterClassObject = ModOle32.NewProc("CoRegisterClassObject")
	procCoRevokeClassObject   = ModOle32.NewProc("CoRevokeClassObject")
	procCoTaskMemAlloc        = ModOle32.NewProc("CoTaskMemAlloc")
	procCoTaskMemFree         = ModOle32.NewProc("CoTaskMemFree")
	procCoUninitialize        = ModOle32.NewProc("CoUninitialize")
	procDoDragDrop            = ModOle32.NewProc("DoDragDrop")
	procOleDuplicateData      = ModOle32.NewProc("OleDuplicateData")
	procOleInitialize         = ModOle32.NewProc("OleInitialize")
	procOleUninitialize       = ModOle32.NewProc("OleUninitialize")
	procPropVariantClear      = ModOle32.NewProc("PropVariantClear")
	procRegisterDragDrop      = ModOle32.NewProc("RegisterDragDrop")
	procReleaseStgMedium      = ModOle32.NewProc("ReleaseStgMedium")
	procRevokeDragDrop        = ModOle32.NewProc("RevokeDragDrop")
)

var (
	modOleaut32 = syscall.NewLazyDLL("oleaut32.dll")

	procSafeArrayAccessData   = modOleaut32.NewProc("SafeArrayAccessData")
	procSafeArrayCreateVector = modOleaut32.NewProc("SafeArrayCreateVector")
	procSafeArrayDestroy      = modOleaut32.NewProc("SafeArrayDestroy")
	procSafeArrayGetUBound    = modOleaut32.NewProc("SafeArrayGetUBound")
	procSafeArrayUnaccessData = modOleaut32.NewProc("SafeArrayUnaccessData")
	procSysAllocString        = modOleaut32.NewProc("SysAllocString")
	procSysFreeString         = modOleaut32.NewProc("SysFreeString")
	procSysStringLen          = modOleaut32.NewProc("SysStringLen")
	procVariantClear          = modOleaut32.NewProc("VariantClear")
)

var (
	ModOpengl32 = syscall.NewLazyDLL("opengl32.dll")

	procWGLCreateContext  = ModOpengl32.NewProc("wglCreateContext")
	procWGLDeleteContext  = ModOpengl32.NewProc("wglDeleteContext")
	procWGLGetProcAddress = ModOpengl32.NewProc("wglGetProcAddress")
	procWGLMakeCurrent    = ModOpengl32.NewProc("wglMakeCurrent")
)

var (
	modShcore = syscall.NewLazyDLL("shcore.dll")

	ProcCreateRandomAccessStreamOverStream = modShcore.NewProc("CreateRandomAccessStreamOverStream")
	procGetDpiForMonitor                   = modShcore.NewProc("GetDpiForMonitor")
)

var (
	modShell32 = syscall.NewLazyDLL("shell32.dll")

	procDragQueryFileW                          = modShell32.NewProc("DragQueryFileW")
	procSHAddToRecentDocs                       = modShell32.NewProc("SHAddToRecentDocs")
	procSHCreateItemFromParsingName             = modShell32.NewProc("SHCreateItemFromParsingName")
	procSHCreateShellItemArrayFromIDLists       = modShell32.NewProc("SHCreateShellItemArrayFromIDLists")
	procSHDoDragDrop                            = modShell32.NewProc("SHDoDragDrop")
	procSHGetPropertyStoreForWindow             = modShell32.NewProc("SHGetPropertyStoreForWindow")
	procSHParseDisplayName                      = modShell32.NewProc("SHParseDisplayName")
	procSetCurrentProcessExplicitAppUserModelID = modShell32.NewProc("SetCurrentProcessExplicitAppUserModelID")
	procShellExecuteExW                         = modShell32.NewProc("ShellExecuteExW")
	procShellNotifyIconGetRect                  = modShell32.NewProc("Shell_NotifyIconGetRect")
	procShellNotifyIconW                        = modShell32.NewProc("Shell_NotifyIconW")
)

var (
	modShlwapi = syscall.NewLazyDLL("shlwapi.dll")

	procAssocQueryStringW      = modShlwapi.NewProc("AssocQueryStringW")
	ProcSHCreateMemStream      = modShlwapi.NewProc("SHCreateMemStream")
	procSHCreateStreamOnFileEx = modShlwapi.NewProc("SHCreateStreamOnFileEx")
)

var (
	modUiautomationcore = syscall.NewLazyDLL("uiautomationcore.dll")

	ProcUiaClientsAreListening                 = modUiautomationcore.NewProc("UiaClientsAreListening")
	ProcUiaDisconnectProvider                  = modUiautomationcore.NewProc("UiaDisconnectProvider")
	procUiaHostProviderFromHwnd                = modUiautomationcore.NewProc("UiaHostProviderFromHwnd")
	procUiaRaiseAutomationEvent                = modUiautomationcore.NewProc("UiaRaiseAutomationEvent")
	procUiaRaiseAutomationPropertyChangedEvent = modUiautomationcore.NewProc("UiaRaiseAutomationPropertyChangedEvent")
	ProcUiaRaiseNotificationEvent              = modUiautomationcore.NewProc("UiaRaiseNotificationEvent")
	procUiaRaiseStructureChangedEvent          = modUiautomationcore.NewProc("UiaRaiseStructureChangedEvent")
	ProcUiaReturnRawElementProvider            = modUiautomationcore.NewProc("UiaReturnRawElementProvider")
)

var (
	ModUser32 = syscall.NewLazyDLL("user32.dll")

	procActivateKeyboardLayout              = ModUser32.NewProc("ActivateKeyboardLayout")
	procAdjustWindowRect                    = ModUser32.NewProc("AdjustWindowRect")
	procAdjustWindowRectEx                  = ModUser32.NewProc("AdjustWindowRectEx")
	ProcAdjustWindowRectExForDpi            = ModUser32.NewProc("AdjustWindowRectExForDpi")
	procAllowSetForegroundWindow            = ModUser32.NewProc("AllowSetForegroundWindow")
	procAttachThreadInput                   = ModUser32.NewProc("AttachThreadInput")
	procBeginPaint                          = ModUser32.NewProc("BeginPaint")
	procBringWindowToTop                    = ModUser32.NewProc("BringWindowToTop")
	procCallNextHookEx                      = ModUser32.NewProc("CallNextHookEx")
	procChangeWindowMessageFilterEx         = ModUser32.NewProc("ChangeWindowMessageFilterEx")
	procClientToScreen                      = ModUser32.NewProc("ClientToScreen")
	procClipCursor                          = ModUser32.NewProc("ClipCursor")
	procCloseClipboard                      = ModUser32.NewProc("CloseClipboard")
	procCloseGestureInfoHandle              = ModUser32.NewProc("CloseGestureInfoHandle")
	procCopyAcceleratorTableW               = ModUser32.NewProc("CopyAcceleratorTableW")
	procCreateAcceleratorTableW             = ModUser32.NewProc("CreateAcceleratorTableW")
	procCreateDesktopW                      = ModUser32.NewProc("CreateDesktopW")
	procCreateIconIndirect                  = ModUser32.NewProc("CreateIconIndirect")
	procCreateMenu                          = ModUser32.NewProc("CreateMenu")
	procCreatePopupMenu                     = ModUser32.NewProc("CreatePopupMenu")
	procCreateWindowExW                     = ModUser32.NewProc("CreateWindowExW")
	procCreateWindowStationW                = ModUser32.NewProc("CreateWindowStationW")
	ProcDefWindowProcW                      = ModUser32.NewProc("DefWindowProcW")
	procDeleteMenu                          = ModUser32.NewProc("DeleteMenu")
	procDestroyAcceleratorTable             = ModUser32.NewProc("DestroyAcceleratorTable")
	procDestroyCursor                       = ModUser32.NewProc("DestroyCursor")
	procDestroyIcon                         = ModUser32.NewProc("DestroyIcon")
	procDestroyMenu                         = ModUser32.NewProc("DestroyMenu")
	procDestroyWindow                       = ModUser32.NewProc("DestroyWindow")
	procDispatchMessageW                    = ModUser32.NewProc("DispatchMessageW")
	ProcDisplayConfigGetDeviceInfo          = ModUser32.NewProc("DisplayConfigGetDeviceInfo")
	procDrawMenuBar                         = ModUser32.NewProc("DrawMenuBar")
	procDrawTextW                           = ModUser32.NewProc("DrawTextW")
	procEmptyClipboard                      = ModUser32.NewProc("EmptyClipboard")
	procEndMenu                             = ModUser32.NewProc("EndMenu")
	procEndPaint                            = ModUser32.NewProc("EndPaint")
	procEnumChildWindows                    = ModUser32.NewProc("EnumChildWindows")
	procEnumClipboardFormats                = ModUser32.NewProc("EnumClipboardFormats")
	procEnumDisplayMonitors                 = ModUser32.NewProc("EnumDisplayMonitors")
	procEnumDisplaySettingsW                = ModUser32.NewProc("EnumDisplaySettingsW")
	procEnumWindows                         = ModUser32.NewProc("EnumWindows")
	procFindWindowExW                       = ModUser32.NewProc("FindWindowExW")
	procFindWindowW                         = ModUser32.NewProc("FindWindowW")
	procGetAncestor                         = ModUser32.NewProc("GetAncestor")
	procGetAsyncKeyState                    = ModUser32.NewProc("GetAsyncKeyState")
	procGetCapture                          = ModUser32.NewProc("GetCapture")
	procGetCaretBlinkTime                   = ModUser32.NewProc("GetCaretBlinkTime")
	procGetClassNameW                       = ModUser32.NewProc("GetClassNameW")
	procGetClientRect                       = ModUser32.NewProc("GetClientRect")
	procGetClipCursor                       = ModUser32.NewProc("GetClipCursor")
	procGetClipboardData                    = ModUser32.NewProc("GetClipboardData")
	procGetClipboardFormatNameW             = ModUser32.NewProc("GetClipboardFormatNameW")
	procGetClipboardSequenceNumber          = ModUser32.NewProc("GetClipboardSequenceNumber")
	procGetCursorPos                        = ModUser32.NewProc("GetCursorPos")
	ProcGetDC                               = ModUser32.NewProc("GetDC")
	ProcGetDisplayConfigBufferSizes         = ModUser32.NewProc("GetDisplayConfigBufferSizes")
	procGetDlgItem                          = ModUser32.NewProc("GetDlgItem")
	procGetDoubleClickTime                  = ModUser32.NewProc("GetDoubleClickTime")
	procGetDpiForSystem                     = ModUser32.NewProc("GetDpiForSystem")
	procGetDpiForWindow                     = ModUser32.NewProc("GetDpiForWindow")
	procGetFocus                            = ModUser32.NewProc("GetFocus")
	procGetForegroundWindow                 = ModUser32.NewProc("GetForegroundWindow")
	procGetGUIThreadInfo                    = ModUser32.NewProc("GetGUIThreadInfo")
	procGetGestureInfo                      = ModUser32.NewProc("GetGestureInfo")
	procGetIconInfo                         = ModUser32.NewProc("GetIconInfo")
	procGetKeyState                         = ModUser32.NewProc("GetKeyState")
	procGetKeyboardLayout                   = ModUser32.NewProc("GetKeyboardLayout")
	procGetKeyboardLayoutList               = ModUser32.NewProc("GetKeyboardLayoutList")
	procGetKeyboardLayoutNameW              = ModUser32.NewProc("GetKeyboardLayoutNameW")
	procGetKeyboardState                    = ModUser32.NewProc("GetKeyboardState")
	procGetLastInputInfo                    = ModUser32.NewProc("GetLastInputInfo")
	procGetMenu                             = ModUser32.NewProc("GetMenu")
	procGetMenuItemCount                    = ModUser32.NewProc("GetMenuItemCount")
	procGetMenuItemInfoW                    = ModUser32.NewProc("GetMenuItemInfoW")
	procGetMenuStringW                      = ModUser32.NewProc("GetMenuStringW")
	procGetMessageExtraInfo                 = ModUser32.NewProc("GetMessageExtraInfo")
	procGetMessagePos                       = ModUser32.NewProc("GetMessagePos")
	procGetMessageTime                      = ModUser32.NewProc("GetMessageTime")
	procGetMessageW                         = ModUser32.NewProc("GetMessageW")
	procGetMonitorInfoW                     = ModUser32.NewProc("GetMonitorInfoW")
	procGetParent                           = ModUser32.NewProc("GetParent")
	procGetPointerDeviceRects               = ModUser32.NewProc("GetPointerDeviceRects")
	procGetPointerInfo                      = ModUser32.NewProc("GetPointerInfo")
	procGetPointerPenInfo                   = ModUser32.NewProc("GetPointerPenInfo")
	procGetPointerPenInfoHistory            = ModUser32.NewProc("GetPointerPenInfoHistory")
	procGetPointerTouchInfo                 = ModUser32.NewProc("GetPointerTouchInfo")
	procGetPointerType                      = ModUser32.NewProc("GetPointerType")
	procGetRawInputData                     = ModUser32.NewProc("GetRawInputData")
	procGetRegisteredRawInputDevices        = ModUser32.NewProc("GetRegisteredRawInputDevices")
	procGetSysColor                         = ModUser32.NewProc("GetSysColor")
	procGetSystemMetrics                    = ModUser32.NewProc("GetSystemMetrics")
	ProcGetSystemMetricsForDpi              = ModUser32.NewProc("GetSystemMetricsForDpi")
	procGetWindow                           = ModUser32.NewProc("GetWindow")
	procGetWindowDisplayAffinity            = ModUser32.NewProc("GetWindowDisplayAffinity")
	procGetWindowLongPtrW                   = ModUser32.NewProc("GetWindowLongPtrW")
	procGetWindowPlacement                  = ModUser32.NewProc("GetWindowPlacement")
	procGetWindowRect                       = ModUser32.NewProc("GetWindowRect")
	procGetWindowRgnBox                     = ModUser32.NewProc("GetWindowRgnBox")
	procGetWindowTextLengthW                = ModUser32.NewProc("GetWindowTextLengthW")
	procGetWindowTextW                      = ModUser32.NewProc("GetWindowTextW")
	procGetWindowThreadProcessId            = ModUser32.NewProc("GetWindowThreadProcessId")
	procInsertMenuItemW                     = ModUser32.NewProc("InsertMenuItemW")
	procInvalidateRect                      = ModUser32.NewProc("InvalidateRect")
	procIsChild                             = ModUser32.NewProc("IsChild")
	procIsClipboardFormatAvailable          = ModUser32.NewProc("IsClipboardFormatAvailable")
	procIsIconic                            = ModUser32.NewProc("IsIconic")
	procIsWindow                            = ModUser32.NewProc("IsWindow")
	procIsWindowVisible                     = ModUser32.NewProc("IsWindowVisible")
	procIsZoomed                            = ModUser32.NewProc("IsZoomed")
	procKillTimer                           = ModUser32.NewProc("KillTimer")
	procLoadCursorW                         = ModUser32.NewProc("LoadCursorW")
	procLoadIconW                           = ModUser32.NewProc("LoadIconW")
	procLoadImageW                          = ModUser32.NewProc("LoadImageW")
	procLoadKeyboardLayoutW                 = ModUser32.NewProc("LoadKeyboardLayoutW")
	ProcMBGetString                         = ModUser32.NewProc("MB_GetString")
	procMapVirtualKeyExW                    = ModUser32.NewProc("MapVirtualKeyExW")
	procMapVirtualKeyW                      = ModUser32.NewProc("MapVirtualKeyW")
	procMapWindowPoints                     = ModUser32.NewProc("MapWindowPoints")
	procMonitorFromRect                     = ModUser32.NewProc("MonitorFromRect")
	procMonitorFromWindow                   = ModUser32.NewProc("MonitorFromWindow")
	procOpenClipboard                       = ModUser32.NewProc("OpenClipboard")
	procPeekMessageW                        = ModUser32.NewProc("PeekMessageW")
	procPostMessageW                        = ModUser32.NewProc("PostMessageW")
	procPostQuitMessage                     = ModUser32.NewProc("PostQuitMessage")
	procPostThreadMessageW                  = ModUser32.NewProc("PostThreadMessageW")
	procPrintWindow                         = ModUser32.NewProc("PrintWindow")
	ProcQueryDisplayConfig                  = ModUser32.NewProc("QueryDisplayConfig")
	procRegisterClassExW                    = ModUser32.NewProc("RegisterClassExW")
	procRegisterClipboardFormatW            = ModUser32.NewProc("RegisterClipboardFormatW")
	procRegisterHotKey                      = ModUser32.NewProc("RegisterHotKey")
	procRegisterPowerSettingNotification    = ModUser32.NewProc("RegisterPowerSettingNotification")
	procRegisterRawInputDevices             = ModUser32.NewProc("RegisterRawInputDevices")
	ProcRegisterSuspendResumeNotification   = ModUser32.NewProc("RegisterSuspendResumeNotification")
	procRegisterWindowMessageW              = ModUser32.NewProc("RegisterWindowMessageW")
	procReleaseCapture                      = ModUser32.NewProc("ReleaseCapture")
	procReleaseDC                           = ModUser32.NewProc("ReleaseDC")
	procScreenToClient                      = ModUser32.NewProc("ScreenToClient")
	procSendMessageTimeoutW                 = ModUser32.NewProc("SendMessageTimeoutW")
	procSendMessageW                        = ModUser32.NewProc("SendMessageW")
	procSetCapture                          = ModUser32.NewProc("SetCapture")
	procSetClipboardData                    = ModUser32.NewProc("SetClipboardData")
	procSetCursor                           = ModUser32.NewProc("SetCursor")
	procSetCursorPos                        = ModUser32.NewProc("SetCursorPos")
	procSetFocus                            = ModUser32.NewProc("SetFocus")
	procSetForegroundWindow                 = ModUser32.NewProc("SetForegroundWindow")
	procSetGestureConfig                    = ModUser32.NewProc("SetGestureConfig")
	procSetKeyboardState                    = ModUser32.NewProc("SetKeyboardState")
	procSetLayeredWindowAttributes          = ModUser32.NewProc("SetLayeredWindowAttributes")
	procSetMenu                             = ModUser32.NewProc("SetMenu")
	procSetMenuItemInfoW                    = ModUser32.NewProc("SetMenuItemInfoW")
	procSetParent                           = ModUser32.NewProc("SetParent")
	procSetProcessDpiAwarenessContext       = ModUser32.NewProc("SetProcessDpiAwarenessContext")
	procSetProcessWindowStation             = ModUser32.NewProc("SetProcessWindowStation")
	procSetThreadDesktop                    = ModUser32.NewProc("SetThreadDesktop")
	procSetTimer                            = ModUser32.NewProc("SetTimer")
	procSetWinEventHook                     = ModUser32.NewProc("SetWinEventHook")
	ProcSetWindowDisplayAffinity            = ModUser32.NewProc("SetWindowDisplayAffinity")
	procSetWindowLongPtrW                   = ModUser32.NewProc("SetWindowLongPtrW")
	procSetWindowPlacement                  = ModUser32.NewProc("SetWindowPlacement")
	procSetWindowPos                        = ModUser32.NewProc("SetWindowPos")
	procSetWindowRgn                        = ModUser32.NewProc("SetWindowRgn")
	procSetWindowTextW                      = ModUser32.NewProc("SetWindowTextW")
	procSetWindowsHookExW                   = ModUser32.NewProc("SetWindowsHookExW")
	procShowCursor                          = ModUser32.NewProc("ShowCursor")
	procShowWindow                          = ModUser32.NewProc("ShowWindow")
	procSystemParametersInfoW               = ModUser32.NewProc("SystemParametersInfoW")
	procToUnicodeEx                         = ModUser32.NewProc("ToUnicodeEx")
	procTrackMouseEvent                     = ModUser32.NewProc("TrackMouseEvent")
	procTrackPopupMenuEx                    = ModUser32.NewProc("TrackPopupMenuEx")
	procTranslateMessage                    = ModUser32.NewProc("TranslateMessage")
	procUnhookWinEvent                      = ModUser32.NewProc("UnhookWinEvent")
	procUnhookWindowsHookEx                 = ModUser32.NewProc("UnhookWindowsHookEx")
	procUnloadKeyboardLayout                = ModUser32.NewProc("UnloadKeyboardLayout")
	procUnregisterClassW                    = ModUser32.NewProc("UnregisterClassW")
	procUnregisterHotKey                    = ModUser32.NewProc("UnregisterHotKey")
	procUnregisterPowerSettingNotification  = ModUser32.NewProc("UnregisterPowerSettingNotification")
	ProcUnregisterSuspendResumeNotification = ModUser32.NewProc("UnregisterSuspendResumeNotification")
	procWindowFromPoint                     = ModUser32.NewProc("WindowFromPoint")
	procKeybdEvent                          = ModUser32.NewProc("keybd_event")
	procMouseEvent                          = ModUser32.NewProc("mouse_event")
)

var (
	ModUxtheme = syscall.NewLazyDLL("uxtheme.dll")
)

var (
	modVersion = syscall.NewLazyDLL("version.dll")

	procGetFileVersionInfoSizeW = modVersion.NewProc("GetFileVersionInfoSizeW")
	procGetFileVersionInfoW     = modVersion.NewProc("GetFileVersionInfoW")
	procVerQueryValueW          = modVersion.NewProc("VerQueryValueW")
)

var (
	modWindowscodecs = syscall.NewLazyDLL("windowscodecs.dll")

	procWICConvertBitmapSource = modWindowscodecs.NewProc("WICConvertBitmapSource")
)

var (
	modWinhttp = syscall.NewLazyDLL("winhttp.dll")

	procWinHttpCloseHandle     = modWinhttp.NewProc("WinHttpCloseHandle")
	procWinHttpConnect         = modWinhttp.NewProc("WinHttpConnect")
	procWinHttpOpen            = modWinhttp.NewProc("WinHttpOpen")
	procWinHttpOpenRequest     = modWinhttp.NewProc("WinHttpOpenRequest")
	procWinHttpQueryHeaders    = modWinhttp.NewProc("WinHttpQueryHeaders")
	procWinHttpReadData        = modWinhttp.NewProc("WinHttpReadData")
	procWinHttpReceiveResponse = modWinhttp.NewProc("WinHttpReceiveResponse")
	procWinHttpSendRequest     = modWinhttp.NewProc("WinHttpSendRequest")
	procWinHttpSetOption       = modWinhttp.NewProc("WinHttpSetOption")
	procWinHttpSetTimeouts     = modWinhttp.NewProc("WinHttpSetTimeouts")
)

var (
	modWtsapi32 = syscall.NewLazyDLL("wtsapi32.dll")

	procWTSFreeMemory               = modWtsapi32.NewProc("WTSFreeMemory")
	procWTSQuerySessionInformationW = modWtsapi32.NewProc("WTSQuerySessionInformationW")
)

var (
	modXaudio29 = syscall.NewLazyDLL("xaudio2_9.dll")

	ProcXAudio2Create                = modXaudio29.NewProc("XAudio2Create")
	ProcXAudio2CreateWithVersionInfo = modXaudio29.NewProc("XAudio2CreateWithVersionInfo")
)
