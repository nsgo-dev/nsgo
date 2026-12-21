//go:build windows

package ffi

import (
	"syscall"
	"unsafe"
)

func CloseHandle(hObject uintptr) {
	procCloseHandle.Call(hObject)
}

func ConnectNamedPipe(hNamedPipe uintptr, lpOverlapped uintptr) (uintptr, uintptr) {
	r, _, err := procConnectNamedPipe.Call(hNamedPipe, lpOverlapped)
	return r, uintptr(err.(syscall.Errno))
}

func CreateEventW(lpEventAttributes uintptr, bManualReset uintptr, bInitialState uintptr, lpName uintptr) (uintptr, uintptr) {
	r, _, err := procCreateEventW.Call(lpEventAttributes, bManualReset, bInitialState, lpName)
	return r, uintptr(err.(syscall.Errno))
}

func CreateFileW(lpFileName *uint16, dwDesiredAccess uintptr, dwShareMode uintptr, lpSecurityAttributes uintptr, dwCreationDisposition uintptr, dwFlagsAndAttributes uintptr, hTemplateFile uintptr) (uintptr, uintptr) {
	r, _, err := procCreateFileW.Call(uintptr(unsafe.Pointer(lpFileName)), dwDesiredAccess, dwShareMode, lpSecurityAttributes, dwCreationDisposition, dwFlagsAndAttributes, hTemplateFile)
	return r, uintptr(err.(syscall.Errno))
}

func CreateMemoryResourceNotification(notificationType uintptr) uintptr {
	r, _, _ := procCreateMemoryResourceNotification.Call(notificationType)
	return r
}

func CreateMutexW(lpMutexAttributes uintptr, bInitialOwner uintptr, lpName *uint16) (uintptr, uintptr) {
	r, _, err := procCreateMutexW.Call(lpMutexAttributes, bInitialOwner, uintptr(unsafe.Pointer(lpName)))
	return r, uintptr(err.(syscall.Errno))
}

func CreateNamedPipeW(lpName *uint16, dwOpenMode uintptr, dwPipeMode uintptr, nMaxInstances uintptr, nOutBufferSize uintptr, nInBufferSize uintptr, nDefaultTimeOut uintptr, lpSecurityAttributes unsafe.Pointer) (uintptr, uintptr) {
	r, _, err := procCreateNamedPipeW.Call(uintptr(unsafe.Pointer(lpName)), dwOpenMode, dwPipeMode, nMaxInstances, nOutBufferSize, nInBufferSize, nDefaultTimeOut, uintptr(lpSecurityAttributes))
	return r, uintptr(err.(syscall.Errno))
}

func DisconnectNamedPipe(hNamedPipe uintptr) {
	procDisconnectNamedPipe.Call(hNamedPipe)
}

func GetApplicationUserModelId(hProcess uintptr, applicationUserModelIdLength *uint32, applicationUserModelId *uint16) uintptr {
	r, _, _ := ProcGetApplicationUserModelId.Call(hProcess, uintptr(unsafe.Pointer(applicationUserModelIdLength)), uintptr(unsafe.Pointer(applicationUserModelId)))
	return r
}

func GetCurrentPackageFamilyName(packageFamilyNameLength *uint32, packageFamilyName *uint16) uintptr {
	r, _, _ := ProcGetCurrentPackageFamilyName.Call(uintptr(unsafe.Pointer(packageFamilyNameLength)), uintptr(unsafe.Pointer(packageFamilyName)))
	return r
}

func GetCurrentPackageFullName(packageFullNameLength *uint32, packageFullName uintptr) uintptr {
	r, _, _ := procGetCurrentPackageFullName.Call(uintptr(unsafe.Pointer(packageFullNameLength)), packageFullName)
	return r
}

func GetCurrentThreadId() uintptr {
	r, _, _ := procGetCurrentThreadId.Call()
	return r
}

func GetDiskFreeSpaceExW(lpDirectoryName *uint16, lpFreeBytesAvailableToCaller *uint64, lpTotalNumberOfBytes *uint64, lpTotalNumberOfFreeBytes *uint64) (uintptr, uintptr) {
	r, _, err := procGetDiskFreeSpaceExW.Call(uintptr(unsafe.Pointer(lpDirectoryName)), uintptr(unsafe.Pointer(lpFreeBytesAvailableToCaller)), uintptr(unsafe.Pointer(lpTotalNumberOfBytes)), uintptr(unsafe.Pointer(lpTotalNumberOfFreeBytes)))
	return r, uintptr(err.(syscall.Errno))
}

func GetDynamicTimeZoneInformation(pTimeZoneInformation unsafe.Pointer) uintptr {
	r, _, _ := procGetDynamicTimeZoneInformation.Call(uintptr(pTimeZoneInformation))
	return r
}

func GetFinalPathNameByHandleW(hFile uintptr, lpszFilePath *uint16, cchFilePath uintptr, dwFlags uintptr) uintptr {
	r, _, _ := procGetFinalPathNameByHandleW.Call(hFile, uintptr(unsafe.Pointer(lpszFilePath)), cchFilePath, dwFlags)
	return r
}

func GetLocaleInfoEx(lpLocaleName *uint16, lCType uintptr, lpLCData unsafe.Pointer, cchData uintptr) uintptr {
	r, _, _ := procGetLocaleInfoEx.Call(uintptr(unsafe.Pointer(lpLocaleName)), lCType, uintptr(lpLCData), cchData)
	return r
}

func GetModuleHandleW(lpModuleName uintptr) uintptr {
	r, _, _ := procGetModuleHandleW.Call(lpModuleName)
	return r
}

func GetNamedPipeServerProcessId(pipe uintptr, serverProcessId *uint32) (uintptr, uintptr) {
	r, _, err := procGetNamedPipeServerProcessId.Call(pipe, uintptr(unsafe.Pointer(serverProcessId)))
	return r, uintptr(err.(syscall.Errno))
}

func GetNamedPipeServerSessionId(pipe uintptr, serverSessionId *uint32) (uintptr, uintptr) {
	r, _, err := procGetNamedPipeServerSessionId.Call(pipe, uintptr(unsafe.Pointer(serverSessionId)))
	return r, uintptr(err.(syscall.Errno))
}

func GetProcAddress(hModule uintptr, lpProcName uintptr) (uintptr, uintptr) {
	r, _, err := procGetProcAddress.Call(hModule, lpProcName)
	return r, uintptr(err.(syscall.Errno))
}

func GetSystemPowerStatus(lpSystemPowerStatus unsafe.Pointer) uintptr {
	r, _, _ := procGetSystemPowerStatus.Call(uintptr(lpSystemPowerStatus))
	return r
}

func GetThreadPreferredUILanguages(dwFlags uintptr, pulNumLanguages *uint32, pwszLanguagesBuffer *uint16, pcchLanguagesBuffer *uint32) uintptr {
	r, _, _ := procGetThreadPreferredUILanguages.Call(dwFlags, uintptr(unsafe.Pointer(pulNumLanguages)), uintptr(unsafe.Pointer(pwszLanguagesBuffer)), uintptr(unsafe.Pointer(pcchLanguagesBuffer)))
	return r
}

func GetTickCount() uintptr {
	r, _, _ := procGetTickCount.Call()
	return r
}

func GetUserDefaultLocaleName(lpLocaleName *uint16, cchLocaleName uintptr) uintptr {
	r, _, _ := procGetUserDefaultLocaleName.Call(uintptr(unsafe.Pointer(lpLocaleName)), cchLocaleName)
	return r
}

func GlobalAlloc(uFlags uintptr, dwBytes uintptr) (uintptr, uintptr) {
	r, _, err := procGlobalAlloc.Call(uFlags, dwBytes)
	return r, uintptr(err.(syscall.Errno))
}

func GlobalFlags(hMem uintptr) uintptr {
	r, _, _ := procGlobalFlags.Call(hMem)
	return r
}

func GlobalFree(hMem uintptr) {
	procGlobalFree.Call(hMem)
}

func GlobalLock(hMem uintptr) (uintptr, uintptr) {
	r, _, err := procGlobalLock.Call(hMem)
	return r, uintptr(err.(syscall.Errno))
}

func GlobalMemoryStatusEx(lpBuffer unsafe.Pointer) uintptr {
	r, _, _ := procGlobalMemoryStatusEx.Call(uintptr(lpBuffer))
	return r
}

func GlobalSize(hMem uintptr) uintptr {
	r, _, _ := procGlobalSize.Call(hMem)
	return r
}

func GlobalUnlock(hMem uintptr) {
	procGlobalUnlock.Call(hMem)
}

func OpenProcess(dwDesiredAccess uintptr, bInheritHandle uintptr, dwProcessId uintptr) (uintptr, uintptr) {
	r, _, err := procOpenProcess.Call(dwDesiredAccess, bInheritHandle, dwProcessId)
	return r, uintptr(err.(syscall.Errno))
}

func PowerClearRequest(powerRequest uintptr, requestType uintptr) {
	procPowerClearRequest.Call(powerRequest, requestType)
}

func PowerCreateRequest(context unsafe.Pointer) (uintptr, uintptr) {
	r, _, err := procPowerCreateRequest.Call(uintptr(context))
	return r, uintptr(err.(syscall.Errno))
}

func PowerSetRequest(powerRequest uintptr, requestType uintptr) (uintptr, uintptr) {
	r, _, err := procPowerSetRequest.Call(powerRequest, requestType)
	return r, uintptr(err.(syscall.Errno))
}

func ProcessIdToSessionId(dwProcessId uintptr, pSessionId *uint32) (uintptr, uintptr) {
	r, _, err := procProcessIdToSessionId.Call(dwProcessId, uintptr(unsafe.Pointer(pSessionId)))
	return r, uintptr(err.(syscall.Errno))
}

func QueryFullProcessImageNameW(hProcess uintptr, dwFlags uintptr, lpExeName *uint16, lpdwSize *uint32) uintptr {
	r, _, _ := procQueryFullProcessImageNameW.Call(hProcess, dwFlags, uintptr(unsafe.Pointer(lpExeName)), uintptr(unsafe.Pointer(lpdwSize)))
	return r
}

func QueryMemoryResourceNotification(resourceNotificationHandle uintptr, resourceState *int32) uintptr {
	r, _, _ := procQueryMemoryResourceNotification.Call(resourceNotificationHandle, uintptr(unsafe.Pointer(resourceState)))
	return r
}

func QueryPerformanceCounter(lpPerformanceCount unsafe.Pointer) {
	procQueryPerformanceCounter.Call(uintptr(lpPerformanceCount))
}

func QueryPerformanceFrequency(lpFrequency unsafe.Pointer) {
	procQueryPerformanceFrequency.Call(uintptr(lpFrequency))
}

func ReadFile(hFile uintptr, lpBuffer *byte, nNumberOfBytesToRead uintptr, lpNumberOfBytesRead *uint32, lpOverlapped uintptr) (uintptr, uintptr) {
	r, _, err := procReadFile.Call(hFile, uintptr(unsafe.Pointer(lpBuffer)), nNumberOfBytesToRead, uintptr(unsafe.Pointer(lpNumberOfBytesRead)), lpOverlapped)
	return r, uintptr(err.(syscall.Errno))
}

func ResetEvent(hEvent uintptr) {
	procResetEvent.Call(hEvent)
}

func RtlMoveMemory(destination unsafe.Pointer, source unsafe.Pointer, length uintptr) {
	procRtlMoveMemory.Call(uintptr(destination), uintptr(source), length)
}

func SetEvent(hEvent uintptr) {
	procSetEvent.Call(hEvent)
}

func SetLastError(dwErrCode uintptr) {
	procSetLastError.Call(dwErrCode)
}

func SetProcessPreferredUILanguages(dwFlags uintptr, pwszLanguagesBuffer *uint16, pulNumLanguages *uint32) {
	procSetProcessPreferredUILanguages.Call(dwFlags, uintptr(unsafe.Pointer(pwszLanguagesBuffer)), uintptr(unsafe.Pointer(pulNumLanguages)))
}

func SetThreadPreferredUILanguages(dwFlags uintptr, pwszLanguagesBuffer *uint16, pulNumLanguages *uint32) uintptr {
	r, _, _ := procSetThreadPreferredUILanguages.Call(dwFlags, uintptr(unsafe.Pointer(pwszLanguagesBuffer)), uintptr(unsafe.Pointer(pulNumLanguages)))
	return r
}

func SetUnhandledExceptionFilter(lpTopLevelExceptionFilter uintptr) uintptr {
	r, _, _ := procSetUnhandledExceptionFilter.Call(lpTopLevelExceptionFilter)
	return r
}

func Sleep(dwMilliseconds uintptr) {
	procSleep.Call(dwMilliseconds)
}

func WaitForMultipleObjects(nCount uintptr, lpHandles *uintptr, bWaitAll uintptr, dwMilliseconds uintptr) uintptr {
	r, _, _ := procWaitForMultipleObjects.Call(nCount, uintptr(unsafe.Pointer(lpHandles)), bWaitAll, dwMilliseconds)
	return r
}

func WaitForSingleObject(hHandle uintptr, dwMilliseconds uintptr) uintptr {
	r, _, _ := procWaitForSingleObject.Call(hHandle, dwMilliseconds)
	return r
}

func WriteFile(hFile uintptr, lpBuffer *byte, nNumberOfBytesToWrite uintptr, lpNumberOfBytesWritten *uint32, lpOverlapped uintptr) (uintptr, uintptr) {
	r, _, err := procWriteFile.Call(hFile, uintptr(unsafe.Pointer(lpBuffer)), nNumberOfBytesToWrite, uintptr(unsafe.Pointer(lpNumberOfBytesWritten)), lpOverlapped)
	return r, uintptr(err.(syscall.Errno))
}

func LstrlenW(lpString uintptr) uintptr {
	r, _, _ := procLstrlenW.Call(lpString)
	return r
}

func GetVolumePathNameW(lpszFileName *uint16, lpszVolumePathName *uint16, cchBufferLength uintptr) uintptr {
	r, _, _ := procGetVolumePathNameW.Call(uintptr(unsafe.Pointer(lpszFileName)), uintptr(unsafe.Pointer(lpszVolumePathName)), cchBufferLength)
	return r
}

func GetDriveTypeW(lpRootPathName *uint16) uintptr {
	r, _, _ := procGetDriveTypeW.Call(uintptr(unsafe.Pointer(lpRootPathName)))
	return r
}

func K32GetProcessMemoryInfo(process uintptr, ppsmemCounters unsafe.Pointer, cb uintptr) uintptr {
	r, _, _ := procK32GetProcessMemoryInfo.Call(process, uintptr(ppsmemCounters), cb)
	return r
}

func CreatePseudoConsole(size uintptr, hInput uintptr, hOutput uintptr, dwFlags uintptr, phPC *uintptr) uintptr {
	r, _, _ := ProcCreatePseudoConsole.Call(size, hInput, hOutput, dwFlags, uintptr(unsafe.Pointer(phPC)))
	return r
}

func ResizePseudoConsole(hPC uintptr, size uintptr) uintptr {
	r, _, _ := procResizePseudoConsole.Call(hPC, size)
	return r
}

func ClosePseudoConsole(hPC uintptr) {
	procClosePseudoConsole.Call(hPC)
}

func InitializeProcThreadAttributeList(lpAttributeList *byte, dwAttributeCount uintptr, dwFlags uintptr, lpSize *uintptr) (uintptr, uintptr) {
	r, _, err := procInitializeProcThreadAttributeList.Call(uintptr(unsafe.Pointer(lpAttributeList)), dwAttributeCount, dwFlags, uintptr(unsafe.Pointer(lpSize)))
	return r, uintptr(err.(syscall.Errno))
}

func UpdateProcThreadAttribute(lpAttributeList *byte, dwFlags uintptr, attribute uintptr, lpValue uintptr, cbSize uintptr, lpPreviousValue uintptr, lpReturnSize uintptr) (uintptr, uintptr) {
	r, _, err := procUpdateProcThreadAttribute.Call(uintptr(unsafe.Pointer(lpAttributeList)), dwFlags, attribute, lpValue, cbSize, lpPreviousValue, lpReturnSize)
	return r, uintptr(err.(syscall.Errno))
}

func DeleteProcThreadAttributeList(lpAttributeList *byte) {
	procDeleteProcThreadAttributeList.Call(uintptr(unsafe.Pointer(lpAttributeList)))
}

func LoadLibraryExW(lpLibFileName *uint16, hFile uintptr, dwFlags uintptr) (uintptr, uintptr) {
	r, _, err := procLoadLibraryExW.Call(uintptr(unsafe.Pointer(lpLibFileName)), hFile, dwFlags)
	return r, uintptr(err.(syscall.Errno))
}
