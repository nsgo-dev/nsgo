//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// Leaves: kernel32's synchronization, memory, time, file, pipe and process functions run no application code on the calling thread; a wait blocks it, which a frame on the stack survives.
//
//c0:c noreenter
type kernel32Kernel interface {
	//c0:fn procCloseHandle.Addr()
	CloseHandle(hObject uintptr)
	//c0:fn procCreateMemoryResourceNotification.Addr()
	CreateMemoryResourceNotification(notificationType uintptr) uintptr
	//c0:fn procDisconnectNamedPipe.Addr()
	DisconnectNamedPipe(hNamedPipe uintptr)
	//c0:fn ProcGetApplicationUserModelId.Addr()
	GetApplicationUserModelId(hProcess uintptr, applicationUserModelIdLength *uint32, applicationUserModelId *uint16) uintptr
	//c0:fn ProcGetCurrentPackageFamilyName.Addr()
	GetCurrentPackageFamilyName(packageFamilyNameLength *uint32, packageFamilyName *uint16) uintptr
	//c0:fn procGetCurrentPackageFullName.Addr()
	GetCurrentPackageFullName(packageFullNameLength *uint32, packageFullName uintptr) uintptr
	//c0:fn procGetCurrentThreadId.Addr()
	GetCurrentThreadId() uintptr
	//c0:fn procGetDynamicTimeZoneInformation.Addr()
	GetDynamicTimeZoneInformation(pTimeZoneInformation unsafe.Pointer) uintptr
	//c0:fn procGetFinalPathNameByHandleW.Addr()
	GetFinalPathNameByHandleW(hFile uintptr, lpszFilePath *uint16, cchFilePath uintptr, dwFlags uintptr) uintptr
	//c0:fn procGetLocaleInfoEx.Addr()
	GetLocaleInfoEx(lpLocaleName *uint16, lCType uintptr, lpLCData unsafe.Pointer, cchData uintptr) uintptr
	//c0:fn procGetModuleHandleW.Addr()
	GetModuleHandleW(lpModuleName uintptr) uintptr
	//c0:fn procGetSystemPowerStatus.Addr()
	GetSystemPowerStatus(lpSystemPowerStatus unsafe.Pointer) uintptr
	//c0:fn procGetThreadPreferredUILanguages.Addr()
	GetThreadPreferredUILanguages(dwFlags uintptr, pulNumLanguages *uint32, pwszLanguagesBuffer *uint16, pcchLanguagesBuffer *uint32) uintptr
	//c0:fn procGetTickCount.Addr()
	GetTickCount() uintptr
	//c0:fn procGetUserDefaultLocaleName.Addr()
	GetUserDefaultLocaleName(lpLocaleName *uint16, cchLocaleName uintptr) uintptr
	//c0:fn procGlobalFlags.Addr()
	GlobalFlags(hMem uintptr) uintptr
	//c0:fn procGlobalFree.Addr()
	GlobalFree(hMem uintptr)
	//c0:fn procGlobalMemoryStatusEx.Addr()
	GlobalMemoryStatusEx(lpBuffer unsafe.Pointer) uintptr
	//c0:fn procGlobalSize.Addr()
	GlobalSize(hMem uintptr) uintptr
	//c0:fn procGlobalUnlock.Addr()
	GlobalUnlock(hMem uintptr)
	//c0:fn procPowerClearRequest.Addr()
	PowerClearRequest(powerRequest uintptr, requestType uintptr)
	//c0:fn procQueryFullProcessImageNameW.Addr()
	QueryFullProcessImageNameW(hProcess uintptr, dwFlags uintptr, lpExeName *uint16, lpdwSize *uint32) uintptr
	//c0:fn procQueryMemoryResourceNotification.Addr()
	QueryMemoryResourceNotification(resourceNotificationHandle uintptr, resourceState *int32) uintptr
	//c0:fn procQueryPerformanceCounter.Addr()
	QueryPerformanceCounter(lpPerformanceCount unsafe.Pointer)
	//c0:fn procQueryPerformanceFrequency.Addr()
	QueryPerformanceFrequency(lpFrequency unsafe.Pointer)
	//c0:fn procResetEvent.Addr()
	ResetEvent(hEvent uintptr)
	//c0:fn procRtlMoveMemory.Addr()
	RtlMoveMemory(destination unsafe.Pointer, source unsafe.Pointer, length uintptr)
	//c0:fn procSetEvent.Addr()
	SetEvent(hEvent uintptr)
	//c0:fn procSetLastError.Addr()
	SetLastError(dwErrCode uintptr)
	//c0:fn procSetProcessPreferredUILanguages.Addr()
	SetProcessPreferredUILanguages(dwFlags uintptr, pwszLanguagesBuffer *uint16, pulNumLanguages *uint32)
	//c0:fn procSetThreadPreferredUILanguages.Addr()
	SetThreadPreferredUILanguages(dwFlags uintptr, pwszLanguagesBuffer *uint16, pulNumLanguages *uint32) uintptr
	//c0:fn procSetUnhandledExceptionFilter.Addr()
	SetUnhandledExceptionFilter(lpTopLevelExceptionFilter uintptr) uintptr
	//c0:fn procSleep.Addr()
	Sleep(dwMilliseconds uintptr)
	//c0:fn procWaitForMultipleObjects.Addr()
	WaitForMultipleObjects(nCount uintptr, lpHandles *uintptr, bWaitAll uintptr, dwMilliseconds uintptr) uintptr
	//c0:fn procWaitForSingleObject.Addr()
	WaitForSingleObject(hHandle uintptr, dwMilliseconds uintptr) uintptr
	//c0:fn procLstrlenW.Addr()
	LstrlenW(lpString uintptr) uintptr
	//c0:fn procGetVolumePathNameW.Addr()
	GetVolumePathNameW(lpszFileName *uint16, lpszVolumePathName *uint16, cchBufferLength uintptr) uintptr
	//c0:fn procGetDriveTypeW.Addr()
	GetDriveTypeW(lpRootPathName *uint16) uintptr
	//c0:fn procK32GetProcessMemoryInfo.Addr()
	K32GetProcessMemoryInfo(process uintptr, ppsmemCounters unsafe.Pointer, cb uintptr) uintptr
	//c0:fn ProcCreatePseudoConsole.Addr()
	CreatePseudoConsole(size uintptr, hInput uintptr, hOutput uintptr, dwFlags uintptr, phPC *uintptr) uintptr
	//c0:fn procResizePseudoConsole.Addr()
	ResizePseudoConsole(hPC uintptr, size uintptr) uintptr
	//c0:fn procClosePseudoConsole.Addr()
	ClosePseudoConsole(hPC uintptr)
	//c0:fn procDeleteProcThreadAttributeList.Addr()
	DeleteProcThreadAttributeList(lpAttributeList *byte)
}

// Leaves: kernel32's synchronization, memory, time, file, pipe and process functions run no application code on the calling thread; a wait blocks it, which a frame on the stack survives. Their last error is returned after their result.
//
//c0:c noreenter errno
type kernel32KernelErrno interface {
	//c0:fn procConnectNamedPipe.Addr()
	ConnectNamedPipe(hNamedPipe uintptr, lpOverlapped uintptr) uintptr
	//c0:fn procCreateEventW.Addr()
	CreateEventW(lpEventAttributes uintptr, bManualReset uintptr, bInitialState uintptr, lpName uintptr) uintptr
	//c0:fn procCreateFileW.Addr()
	CreateFileW(lpFileName *uint16, dwDesiredAccess uintptr, dwShareMode uintptr, lpSecurityAttributes uintptr, dwCreationDisposition uintptr, dwFlagsAndAttributes uintptr, hTemplateFile uintptr) uintptr
	//c0:fn procCreateMutexW.Addr()
	CreateMutexW(lpMutexAttributes uintptr, bInitialOwner uintptr, lpName *uint16) uintptr
	//c0:fn procCreateNamedPipeW.Addr()
	CreateNamedPipeW(lpName *uint16, dwOpenMode uintptr, dwPipeMode uintptr, nMaxInstances uintptr, nOutBufferSize uintptr, nInBufferSize uintptr, nDefaultTimeOut uintptr, lpSecurityAttributes unsafe.Pointer) uintptr
	//c0:fn procGetDiskFreeSpaceExW.Addr()
	GetDiskFreeSpaceExW(lpDirectoryName *uint16, lpFreeBytesAvailableToCaller *uint64, lpTotalNumberOfBytes *uint64, lpTotalNumberOfFreeBytes *uint64) uintptr
	//c0:fn procGetNamedPipeServerProcessId.Addr()
	GetNamedPipeServerProcessId(pipe uintptr, serverProcessId *uint32) uintptr
	//c0:fn procGetNamedPipeServerSessionId.Addr()
	GetNamedPipeServerSessionId(pipe uintptr, serverSessionId *uint32) uintptr
	//c0:fn procGetProcAddress.Addr()
	GetProcAddress(hModule uintptr, lpProcName uintptr) uintptr
	//c0:fn procGlobalAlloc.Addr()
	GlobalAlloc(uFlags uintptr, dwBytes uintptr) uintptr
	//c0:fn procGlobalLock.Addr()
	GlobalLock(hMem uintptr) uintptr
	//c0:fn procOpenProcess.Addr()
	OpenProcess(dwDesiredAccess uintptr, bInheritHandle uintptr, dwProcessId uintptr) uintptr
	//c0:fn procPowerCreateRequest.Addr()
	PowerCreateRequest(context unsafe.Pointer) uintptr
	//c0:fn procPowerSetRequest.Addr()
	PowerSetRequest(powerRequest uintptr, requestType uintptr) uintptr
	//c0:fn procProcessIdToSessionId.Addr()
	ProcessIdToSessionId(dwProcessId uintptr, pSessionId *uint32) uintptr
	//c0:fn procReadFile.Addr()
	ReadFile(hFile uintptr, lpBuffer *byte, nNumberOfBytesToRead uintptr, lpNumberOfBytesRead *uint32, lpOverlapped uintptr) uintptr
	//c0:fn procWriteFile.Addr()
	WriteFile(hFile uintptr, lpBuffer *byte, nNumberOfBytesToWrite uintptr, lpNumberOfBytesWritten *uint32, lpOverlapped uintptr) uintptr
	//c0:fn procInitializeProcThreadAttributeList.Addr()
	InitializeProcThreadAttributeList(lpAttributeList *byte, dwAttributeCount uintptr, dwFlags uintptr, lpSize *uintptr) uintptr
	//c0:fn procUpdateProcThreadAttribute.Addr()
	UpdateProcThreadAttribute(lpAttributeList *byte, dwFlags uintptr, attribute uintptr, lpValue uintptr, cbSize uintptr, lpPreviousValue uintptr, lpReturnSize uintptr) uintptr
}

// Loading a library reenters: it runs the library's DllMain, which may run
// any code. Its last error is returned after its result.
//
//c0:c errno
type kernel32Loads interface {
	//c0:fn procLoadLibraryExW.Addr()
	LoadLibraryExW(lpLibFileName *uint16, hFile uintptr, dwFlags uintptr) uintptr
}
