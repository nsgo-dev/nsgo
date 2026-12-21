//go:build windows

package ffi

import (
	"syscall"
	"unsafe"
)

func CloseHandle(h uintptr) {
	procCloseHandle.Call(h)
}

func ConnectNamedPipe(pipe uintptr, a1 uintptr) (uintptr, uintptr) {
	r, _, err := procConnectNamedPipe.Call(pipe, a1)
	return r, uintptr(err.(syscall.Errno))
}

func CreateEventW(a0 uintptr, a1 uintptr, a2 uintptr, a3 uintptr) (uintptr, uintptr) {
	r, _, err := procCreateEventW.Call(a0, a1, a2, a3)
	return r, uintptr(err.(syscall.Errno))
}

func CreateFileW(name *uint16, instanceGenericWrite uintptr, a2 uintptr, a3 uintptr, instanceOpenExisting uintptr, a5 uintptr, a6 uintptr) (uintptr, uintptr) {
	r, _, err := procCreateFileW.Call(uintptr(unsafe.Pointer(name)), instanceGenericWrite, a2, a3, instanceOpenExisting, a5, a6)
	return r, uintptr(err.(syscall.Errno))
}

func CreateMemoryResourceNotification(lowMemoryResourceNotification uintptr) uintptr {
	r, _, _ := procCreateMemoryResourceNotification.Call(lowMemoryResourceNotification)
	return r
}

func CreateMutexW(a0 uintptr, a1 uintptr, mutexName *uint16) (uintptr, uintptr) {
	r, _, err := procCreateMutexW.Call(a0, a1, uintptr(unsafe.Pointer(mutexName)))
	return r, uintptr(err.(syscall.Errno))
}

func CreateNamedPipeW(name *uint16, a1 uintptr, a2 uintptr, a3 uintptr, a4 uintptr, a5 uintptr, a6 uintptr, sa unsafe.Pointer) (uintptr, uintptr) {
	r, _, err := procCreateNamedPipeW.Call(uintptr(unsafe.Pointer(name)), a1, a2, a3, a4, a5, a6, uintptr(sa))
	return r, uintptr(err.(syscall.Errno))
}

func DisconnectNamedPipe(pipe uintptr) {
	procDisconnectNamedPipe.Call(pipe)
}

func GetApplicationUserModelId(process uintptr, size *uint32, buf *uint16) uintptr {
	r, _, _ := ProcGetApplicationUserModelId.Call(process, uintptr(unsafe.Pointer(size)), uintptr(unsafe.Pointer(buf)))
	return r
}

func GetCurrentPackageFamilyName(n *uint32, buf *uint16) uintptr {
	r, _, _ := ProcGetCurrentPackageFamilyName.Call(uintptr(unsafe.Pointer(n)), uintptr(unsafe.Pointer(buf)))
	return r
}

func GetCurrentPackageFullName(n *uint32, a1 uintptr) uintptr {
	r, _, _ := procGetCurrentPackageFullName.Call(uintptr(unsafe.Pointer(n)), a1)
	return r
}

func GetCurrentThreadId() uintptr {
	r, _, _ := procGetCurrentThreadId.Call()
	return r
}

func GetDiskFreeSpaceExW(dir *uint16, available *uint64, total *uint64, totalFree *uint64) (uintptr, uintptr) {
	r, _, err := procGetDiskFreeSpaceExW.Call(uintptr(unsafe.Pointer(dir)), uintptr(unsafe.Pointer(available)), uintptr(unsafe.Pointer(total)), uintptr(unsafe.Pointer(totalFree)))
	return r, uintptr(err.(syscall.Errno))
}

func GetDynamicTimeZoneInformation(info unsafe.Pointer) uintptr {
	r, _, _ := procGetDynamicTimeZoneInformation.Call(uintptr(info))
	return r
}

func GetFinalPathNameByHandleW(h uintptr, name *uint16, a2 uintptr, volumeNameGUID uintptr) uintptr {
	r, _, _ := procGetFinalPathNameByHandleW.Call(h, uintptr(unsafe.Pointer(name)), a2, volumeNameGUID)
	return r
}

func GetLocaleInfoEx(a0 *uint16, localeSShortDate uintptr, buf unsafe.Pointer, a3 uintptr) uintptr {
	r, _, _ := procGetLocaleInfoEx.Call(uintptr(unsafe.Pointer(a0)), localeSShortDate, uintptr(buf), a3)
	return r
}

func GetModuleHandleW(a0 uintptr) uintptr {
	r, _, _ := procGetModuleHandleW.Call(a0)
	return r
}

func GetNamedPipeServerProcessId(h uintptr, serverPID *uint32) (uintptr, uintptr) {
	r, _, err := procGetNamedPipeServerProcessId.Call(h, uintptr(unsafe.Pointer(serverPID)))
	return r, uintptr(err.(syscall.Errno))
}

func GetNamedPipeServerSessionId(h uintptr, serverSession *uint32) (uintptr, uintptr) {
	r, _, err := procGetNamedPipeServerSessionId.Call(h, uintptr(unsafe.Pointer(serverSession)))
	return r, uintptr(err.(syscall.Errno))
}

func GetProcAddress(module uintptr, ordinal uintptr) (uintptr, uintptr) {
	r, _, err := procGetProcAddress.Call(module, ordinal)
	return r, uintptr(err.(syscall.Errno))
}

func GetSystemPowerStatus(status unsafe.Pointer) uintptr {
	r, _, _ := procGetSystemPowerStatus.Call(uintptr(status))
	return r
}

func GetThreadPreferredUILanguages(a0 uintptr, count *uint32, buf *uint16, size *uint32) uintptr {
	r, _, _ := procGetThreadPreferredUILanguages.Call(a0, uintptr(unsafe.Pointer(count)), uintptr(unsafe.Pointer(buf)), uintptr(unsafe.Pointer(size)))
	return r
}

func GetTickCount() uintptr {
	r, _, _ := procGetTickCount.Call()
	return r
}

func GetUserDefaultLocaleName(buf *uint16, a1 uintptr) uintptr {
	r, _, _ := procGetUserDefaultLocaleName.Call(uintptr(unsafe.Pointer(buf)), a1)
	return r
}

func GlobalAlloc(gmemMoveable uintptr, size uintptr) (uintptr, uintptr) {
	r, _, err := procGlobalAlloc.Call(gmemMoveable, size)
	return r, uintptr(err.(syscall.Errno))
}

func GlobalFlags(h uintptr) uintptr {
	r, _, _ := procGlobalFlags.Call(h)
	return r
}

func GlobalFree(h uintptr) {
	procGlobalFree.Call(h)
}

func GlobalLock(h uintptr) (uintptr, uintptr) {
	r, _, err := procGlobalLock.Call(h)
	return r, uintptr(err.(syscall.Errno))
}

func GlobalMemoryStatusEx(st unsafe.Pointer) uintptr {
	r, _, _ := procGlobalMemoryStatusEx.Call(uintptr(st))
	return r
}

func GlobalSize(h uintptr) uintptr {
	r, _, _ := procGlobalSize.Call(h)
	return r
}

func GlobalUnlock(h uintptr) {
	procGlobalUnlock.Call(h)
}

func OpenProcess(processQueryLimitedInformation uintptr, a1 uintptr, pid uintptr) (uintptr, uintptr) {
	r, _, err := procOpenProcess.Call(processQueryLimitedInformation, a1, pid)
	return r, uintptr(err.(syscall.Errno))
}

func PowerClearRequest(request uintptr, kind uintptr) {
	procPowerClearRequest.Call(request, kind)
}

func PowerCreateRequest(ctx unsafe.Pointer) (uintptr, uintptr) {
	r, _, err := procPowerCreateRequest.Call(uintptr(ctx))
	return r, uintptr(err.(syscall.Errno))
}

func PowerSetRequest(h uintptr, kind uintptr) (uintptr, uintptr) {
	r, _, err := procPowerSetRequest.Call(h, kind)
	return r, uintptr(err.(syscall.Errno))
}

func ProcessIdToSessionId(a0 uintptr, session *uint32) (uintptr, uintptr) {
	r, _, err := procProcessIdToSessionId.Call(a0, uintptr(unsafe.Pointer(session)))
	return r, uintptr(err.(syscall.Errno))
}

func QueryFullProcessImageNameW(h uintptr, a1 uintptr, buf *uint16, size *uint32) uintptr {
	r, _, _ := procQueryFullProcessImageNameW.Call(h, a1, uintptr(unsafe.Pointer(buf)), uintptr(unsafe.Pointer(size)))
	return r
}

func QueryMemoryResourceNotification(lowMem uintptr, low *int32) uintptr {
	r, _, _ := procQueryMemoryResourceNotification.Call(lowMem, uintptr(unsafe.Pointer(low)))
	return r
}

func QueryPerformanceCounter(counter unsafe.Pointer) {
	procQueryPerformanceCounter.Call(uintptr(counter))
}

func QueryPerformanceFrequency(freq unsafe.Pointer) {
	procQueryPerformanceFrequency.Call(uintptr(freq))
}

func ReadFile(pipe uintptr, dst *byte, a2 uintptr, read *uint32, a4 uintptr) (uintptr, uintptr) {
	r, _, err := procReadFile.Call(pipe, uintptr(unsafe.Pointer(dst)), a2, uintptr(unsafe.Pointer(read)), a4)
	return r, uintptr(err.(syscall.Errno))
}

func ResetEvent(bufferEvent uintptr) {
	procResetEvent.Call(bufferEvent)
}

func RtlMoveMemory(p unsafe.Pointer, p2 unsafe.Pointer, n uintptr) {
	procRtlMoveMemory.Call(uintptr(p), uintptr(p2), n)
}

func SetEvent(wakeEvent uintptr) {
	procSetEvent.Call(wakeEvent)
}

func SetLastError(a0 uintptr) {
	procSetLastError.Call(a0)
}

func SetProcessPreferredUILanguages(muiLanguageName uintptr, buf *uint16, count *uint32) {
	procSetProcessPreferredUILanguages.Call(muiLanguageName, uintptr(unsafe.Pointer(buf)), uintptr(unsafe.Pointer(count)))
}

func SetThreadPreferredUILanguages(muiLanguageName uintptr, buf *uint16, count *uint32) uintptr {
	r, _, _ := procSetThreadPreferredUILanguages.Call(muiLanguageName, uintptr(unsafe.Pointer(buf)), uintptr(unsafe.Pointer(count)))
	return r
}

func SetUnhandledExceptionFilter(current uintptr) uintptr {
	r, _, _ := procSetUnhandledExceptionFilter.Call(current)
	return r
}

func Sleep(a0 uintptr) {
	procSleep.Call(a0)
}

func WaitForMultipleObjects(count uintptr, handles *uintptr, a2 uintptr, timeout uintptr) uintptr {
	r, _, _ := procWaitForMultipleObjects.Call(count, uintptr(unsafe.Pointer(handles)), a2, timeout)
	return r
}

func WaitForSingleObject(stopEvt uintptr, pollMs uintptr) uintptr {
	r, _, _ := procWaitForSingleObject.Call(stopEvt, pollMs)
	return r
}

func WriteFile(h uintptr, data *byte, a2 uintptr, written *uint32, a4 uintptr) (uintptr, uintptr) {
	r, _, err := procWriteFile.Call(h, uintptr(unsafe.Pointer(data)), a2, uintptr(unsafe.Pointer(written)), a4)
	return r, uintptr(err.(syscall.Errno))
}

func LstrlenW(lParam uintptr) uintptr {
	r, _, _ := procLstrlenW.Call(lParam)
	return r
}

func GetVolumePathNameW(path *uint16, root *uint16, size uintptr) uintptr {
	r, _, _ := procGetVolumePathNameW.Call(uintptr(unsafe.Pointer(path)), uintptr(unsafe.Pointer(root)), size)
	return r
}

func GetDriveTypeW(root *uint16) uintptr {
	r, _, _ := procGetDriveTypeW.Call(uintptr(unsafe.Pointer(root)))
	return r
}

func K32GetProcessMemoryInfo(process uintptr, counters unsafe.Pointer, size uintptr) uintptr {
	r, _, _ := procK32GetProcessMemoryInfo.Call(process, uintptr(counters), size)
	return r
}

func CreatePseudoConsole(size uintptr, in uintptr, out uintptr, flags uintptr, console *uintptr) uintptr {
	r, _, _ := ProcCreatePseudoConsole.Call(size, in, out, flags, uintptr(unsafe.Pointer(console)))
	return r
}

func ResizePseudoConsole(console uintptr, size uintptr) uintptr {
	r, _, _ := procResizePseudoConsole.Call(console, size)
	return r
}

func ClosePseudoConsole(console uintptr) {
	procClosePseudoConsole.Call(console)
}

func InitializeProcThreadAttributeList(list *byte, count uintptr, flags uintptr, size *uintptr) (uintptr, uintptr) {
	r, _, err := procInitializeProcThreadAttributeList.Call(uintptr(unsafe.Pointer(list)), count, flags, uintptr(unsafe.Pointer(size)))
	return r, uintptr(err.(syscall.Errno))
}

func UpdateProcThreadAttribute(list *byte, flags uintptr, attribute uintptr, value uintptr, size uintptr, previous uintptr, returnSize uintptr) (uintptr, uintptr) {
	r, _, err := procUpdateProcThreadAttribute.Call(uintptr(unsafe.Pointer(list)), flags, attribute, value, size, previous, returnSize)
	return r, uintptr(err.(syscall.Errno))
}

func DeleteProcThreadAttributeList(list *byte) {
	procDeleteProcThreadAttributeList.Call(uintptr(unsafe.Pointer(list)))
}

func LoadLibraryExW(name *uint16, file uintptr, flags uintptr) (uintptr, uintptr) {
	r, _, err := procLoadLibraryExW.Call(uintptr(unsafe.Pointer(name)), file, flags)
	return r, uintptr(err.(syscall.Errno))
}
