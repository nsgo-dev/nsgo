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
	CloseHandle(h uintptr)
	//c0:fn procCreateMemoryResourceNotification.Addr()
	CreateMemoryResourceNotification(lowMemoryResourceNotification uintptr) uintptr
	//c0:fn procDisconnectNamedPipe.Addr()
	DisconnectNamedPipe(pipe uintptr)
	//c0:fn ProcGetApplicationUserModelId.Addr()
	GetApplicationUserModelId(process uintptr, size *uint32, buf *uint16) uintptr
	//c0:fn ProcGetCurrentPackageFamilyName.Addr()
	GetCurrentPackageFamilyName(n *uint32, buf *uint16) uintptr
	//c0:fn procGetCurrentPackageFullName.Addr()
	GetCurrentPackageFullName(n *uint32, a1 uintptr) uintptr
	//c0:fn procGetCurrentThreadId.Addr()
	GetCurrentThreadId() uintptr
	//c0:fn procGetDynamicTimeZoneInformation.Addr()
	GetDynamicTimeZoneInformation(info unsafe.Pointer) uintptr
	//c0:fn procGetFinalPathNameByHandleW.Addr()
	GetFinalPathNameByHandleW(h uintptr, name *uint16, a2 uintptr, volumeNameGUID uintptr) uintptr
	//c0:fn procGetLocaleInfoEx.Addr()
	GetLocaleInfoEx(a0 *uint16, localeSShortDate uintptr, buf unsafe.Pointer, a3 uintptr) uintptr
	//c0:fn procGetModuleHandleW.Addr()
	GetModuleHandleW(a0 uintptr) uintptr
	//c0:fn procGetSystemPowerStatus.Addr()
	GetSystemPowerStatus(status unsafe.Pointer) uintptr
	//c0:fn procGetThreadPreferredUILanguages.Addr()
	GetThreadPreferredUILanguages(a0 uintptr, count *uint32, buf *uint16, size *uint32) uintptr
	//c0:fn procGetTickCount.Addr()
	GetTickCount() uintptr
	//c0:fn procGetUserDefaultLocaleName.Addr()
	GetUserDefaultLocaleName(buf *uint16, a1 uintptr) uintptr
	//c0:fn procGlobalFlags.Addr()
	GlobalFlags(h uintptr) uintptr
	//c0:fn procGlobalFree.Addr()
	GlobalFree(h uintptr)
	//c0:fn procGlobalMemoryStatusEx.Addr()
	GlobalMemoryStatusEx(st unsafe.Pointer) uintptr
	//c0:fn procGlobalSize.Addr()
	GlobalSize(h uintptr) uintptr
	//c0:fn procGlobalUnlock.Addr()
	GlobalUnlock(h uintptr)
	//c0:fn procPowerClearRequest.Addr()
	PowerClearRequest(request uintptr, kind uintptr)
	//c0:fn procQueryFullProcessImageNameW.Addr()
	QueryFullProcessImageNameW(h uintptr, a1 uintptr, buf *uint16, size *uint32) uintptr
	//c0:fn procQueryMemoryResourceNotification.Addr()
	QueryMemoryResourceNotification(lowMem uintptr, low *int32) uintptr
	//c0:fn procQueryPerformanceCounter.Addr()
	QueryPerformanceCounter(counter unsafe.Pointer)
	//c0:fn procQueryPerformanceFrequency.Addr()
	QueryPerformanceFrequency(freq unsafe.Pointer)
	//c0:fn procResetEvent.Addr()
	ResetEvent(bufferEvent uintptr)
	//c0:fn procRtlMoveMemory.Addr()
	RtlMoveMemory(p unsafe.Pointer, p2 unsafe.Pointer, n uintptr)
	//c0:fn procSetEvent.Addr()
	SetEvent(wakeEvent uintptr)
	//c0:fn procSetLastError.Addr()
	SetLastError(a0 uintptr)
	//c0:fn procSetProcessPreferredUILanguages.Addr()
	SetProcessPreferredUILanguages(muiLanguageName uintptr, buf *uint16, count *uint32)
	//c0:fn procSetThreadPreferredUILanguages.Addr()
	SetThreadPreferredUILanguages(muiLanguageName uintptr, buf *uint16, count *uint32) uintptr
	//c0:fn procSetUnhandledExceptionFilter.Addr()
	SetUnhandledExceptionFilter(current uintptr) uintptr
	//c0:fn procSleep.Addr()
	Sleep(a0 uintptr)
	//c0:fn procWaitForMultipleObjects.Addr()
	WaitForMultipleObjects(count uintptr, handles *uintptr, a2 uintptr, timeout uintptr) uintptr
	//c0:fn procWaitForSingleObject.Addr()
	WaitForSingleObject(stopEvt uintptr, pollMs uintptr) uintptr
	//c0:fn procLstrlenW.Addr()
	LstrlenW(lParam uintptr) uintptr
	//c0:fn procGetVolumePathNameW.Addr()
	GetVolumePathNameW(path *uint16, root *uint16, size uintptr) uintptr
	//c0:fn procGetDriveTypeW.Addr()
	GetDriveTypeW(root *uint16) uintptr
	//c0:fn procK32GetProcessMemoryInfo.Addr()
	K32GetProcessMemoryInfo(process uintptr, counters unsafe.Pointer, size uintptr) uintptr
	//c0:fn ProcCreatePseudoConsole.Addr()
	CreatePseudoConsole(size uintptr, in uintptr, out uintptr, flags uintptr, console *uintptr) uintptr
	//c0:fn procResizePseudoConsole.Addr()
	ResizePseudoConsole(console uintptr, size uintptr) uintptr
	//c0:fn procClosePseudoConsole.Addr()
	ClosePseudoConsole(console uintptr)
	//c0:fn procDeleteProcThreadAttributeList.Addr()
	DeleteProcThreadAttributeList(list *byte)
}

// Leaves: kernel32's synchronization, memory, time, file, pipe and process functions run no application code on the calling thread; a wait blocks it, which a frame on the stack survives. Their last error is returned after their result.
//
//c0:c noreenter errno
type kernel32KernelErrno interface {
	//c0:fn procConnectNamedPipe.Addr()
	ConnectNamedPipe(pipe uintptr, a1 uintptr) uintptr
	//c0:fn procCreateEventW.Addr()
	CreateEventW(a0 uintptr, a1 uintptr, a2 uintptr, a3 uintptr) uintptr
	//c0:fn procCreateFileW.Addr()
	CreateFileW(name *uint16, instanceGenericWrite uintptr, a2 uintptr, a3 uintptr, instanceOpenExisting uintptr, a5 uintptr, a6 uintptr) uintptr
	//c0:fn procCreateMutexW.Addr()
	CreateMutexW(a0 uintptr, a1 uintptr, mutexName *uint16) uintptr
	//c0:fn procCreateNamedPipeW.Addr()
	CreateNamedPipeW(name *uint16, a1 uintptr, a2 uintptr, a3 uintptr, a4 uintptr, a5 uintptr, a6 uintptr, sa unsafe.Pointer) uintptr
	//c0:fn procGetDiskFreeSpaceExW.Addr()
	GetDiskFreeSpaceExW(dir *uint16, available *uint64, total *uint64, totalFree *uint64) uintptr
	//c0:fn procGetNamedPipeServerProcessId.Addr()
	GetNamedPipeServerProcessId(h uintptr, serverPID *uint32) uintptr
	//c0:fn procGetNamedPipeServerSessionId.Addr()
	GetNamedPipeServerSessionId(h uintptr, serverSession *uint32) uintptr
	//c0:fn procGetProcAddress.Addr()
	GetProcAddress(module uintptr, ordinal uintptr) uintptr
	//c0:fn procGlobalAlloc.Addr()
	GlobalAlloc(gmemMoveable uintptr, size uintptr) uintptr
	//c0:fn procGlobalLock.Addr()
	GlobalLock(h uintptr) uintptr
	//c0:fn procOpenProcess.Addr()
	OpenProcess(processQueryLimitedInformation uintptr, a1 uintptr, pid uintptr) uintptr
	//c0:fn procPowerCreateRequest.Addr()
	PowerCreateRequest(ctx unsafe.Pointer) uintptr
	//c0:fn procPowerSetRequest.Addr()
	PowerSetRequest(h uintptr, kind uintptr) uintptr
	//c0:fn procProcessIdToSessionId.Addr()
	ProcessIdToSessionId(a0 uintptr, session *uint32) uintptr
	//c0:fn procReadFile.Addr()
	ReadFile(pipe uintptr, dst *byte, a2 uintptr, read *uint32, a4 uintptr) uintptr
	//c0:fn procWriteFile.Addr()
	WriteFile(h uintptr, data *byte, a2 uintptr, written *uint32, a4 uintptr) uintptr
	//c0:fn procInitializeProcThreadAttributeList.Addr()
	InitializeProcThreadAttributeList(list *byte, count uintptr, flags uintptr, size *uintptr) uintptr
	//c0:fn procUpdateProcThreadAttribute.Addr()
	UpdateProcThreadAttribute(list *byte, flags uintptr, attribute uintptr, value uintptr, size uintptr, previous uintptr, returnSize uintptr) uintptr
}

// Loading a library reenters: it runs the library's DllMain, which may run
// any code. Its last error is returned after its result.
//
//c0:c errno
type kernel32Loads interface {
	//c0:fn procLoadLibraryExW.Addr()
	LoadLibraryExW(name *uint16, file uintptr, flags uintptr) uintptr
}
