//go:build darwin

package ffi

import (
	"unsafe"
)

// System's functions NSGo calls that may call back into Go, or that NSGo does not
// know cannot: they reenter.
//
//c0:c
type systemCalls interface {
	//c0:fn symDNSServiceBrowse
	dnsServiceBrowse(sdRef *uintptr, flags uint32, interfaceIndex uint32, regtype *byte, domain *byte, callBack uintptr, context uintptr) int32
	//c0:fn symDNSServiceRefDeallocate
	DNSServiceRefDeallocate(sdRef uintptr)
	//c0:fn symDNSServiceRegister
	dnsServiceRegister(sdRef *uintptr, flags uint32, interfaceIndex uint32, name *byte, regtype *byte, domain *byte, host *byte, port uint16, txtLen uint16, txtRecord *byte, callBack uintptr, context uintptr) int32
	//c0:fn symDNSServiceResolve
	dnsServiceResolve(sdRef *uintptr, flags uint32, interfaceIndex uint32, name *byte, regtype *byte, domain *byte, callBack uintptr, context uintptr) int32
	//c0:fn symDNSServiceSetDispatchQueue
	DNSServiceSetDispatchQueue(service uintptr, queue uintptr) int32
	//c0:fn symOsLogImpl
	OsLogImpl(dso unsafe.Pointer, log uintptr, typ uint8, format *byte, buf *byte, size uint32)
	//c0:fn symDispatchQueueCreate
	dispatchQueueCreate(label *byte, attr uintptr) uintptr
	//c0:fn symDispatchRelease
	DispatchRelease(object uintptr)
	//c0:fn symDispatchResume
	DispatchResume(object uintptr)
	//c0:fn symDispatchSetContext
	DispatchSetContext(object uintptr, context uintptr)
	//c0:fn symDispatchSourceCancel
	DispatchSourceCancel(source uintptr)
	//c0:fn symDispatchSourceCreate
	DispatchSourceCreate(typ uintptr, handle uintptr, mask uintptr, queue uintptr) uintptr
	//c0:fn symDispatchSourceGetData
	DispatchSourceGetData(source uintptr) uintptr
	//c0:fn symDispatchSourceSetCancelHandlerF
	DispatchSourceSetCancelHandlerF(source uintptr, handler uintptr)
	//c0:fn symDispatchSourceSetEventHandlerF
	DispatchSourceSetEventHandlerF(source uintptr, handler uintptr)
	//c0:fn symDladdr
	Dladdr(addr uintptr, info unsafe.Pointer) int32
	//c0:fn symOsLogCreate
	osLogCreate(subsystem *byte, category *byte) uintptr
	//c0:fn symOsLogTypeEnabled
	OsLogTypeEnabled(log uintptr, kind uint8) bool
	//c0:fn symProcPidRusage
	ProcPidRusage(pid int32, flavor int32, buffer unsafe.Pointer) int32
	//c0:fn symPthreadSetQosClassSelfNp
	PthreadSetQosClassSelfNp(qosClass uint32, relativePriority int32) int32
	//c0:fn symSetenv
	setenv(name *byte, value *byte, overwrite int32) int32
	//c0:fn symUnsetenv
	unsetenv(name *byte) int32
}

// System's functions that are leaves, each group saying why.
//
//c0:c noreenter
type systemLeaves interface {
	// clocks and thread identity are read in C alone.
	//c0:fn symMachAbsoluteTime
	MachAbsoluteTime() uint64
	//c0:fn symMachTimebaseInfo
	MachTimebaseInfo(info unsafe.Pointer) int32
	//c0:fn symPthreadSelf
	PthreadSelf() uintptr
}

// DNSServiceBrowse is DNSServiceBrowse, of Go strings.
func DNSServiceBrowse(a0 *uintptr, a1 uint32, a2 uint32, a3 string, a4 string, a5 uintptr, a6 uintptr) int32 {
	return dnsServiceBrowse(a0, a1, a2, cString(a3), cString(a4), a5, a6)
}

// DNSServiceRegister is DNSServiceRegister, of Go strings.
func DNSServiceRegister(a0 *uintptr, a1 uint32, a2 uint32, a3 string, a4 string, a5 string, a6 *byte, a7 uint16, a8 uint16, a9 *byte, a10 uintptr, a11 uintptr) int32 {
	return dnsServiceRegister(a0, a1, a2, cString(a3), cString(a4), cString(a5), a6, a7, a8, a9, a10, a11)
}

// DNSServiceResolve is DNSServiceResolve, of Go strings.
func DNSServiceResolve(a0 *uintptr, a1 uint32, a2 uint32, a3 string, a4 string, a5 string, a6 uintptr, a7 uintptr) int32 {
	return dnsServiceResolve(a0, a1, a2, cString(a3), cString(a4), cString(a5), a6, a7)
}

// DispatchQueueCreate is dispatch_queue_create, of Go strings.
func DispatchQueueCreate(label string, attr uintptr) uintptr {
	return dispatchQueueCreate(cString(label), attr)
}

// OsLogCreate is os_log_create, of Go strings.
func OsLogCreate(subsystem string, category string) uintptr {
	return osLogCreate(cString(subsystem), cString(category))
}

// Setenv is setenv, of Go strings.
func Setenv(name string, value string, overwrite int32) int32 {
	return setenv(cString(name), cString(value), overwrite)
}

// Unsetenv is unsetenv, of Go strings.
func Unsetenv(name string) int32 {
	return unsetenv(cString(name))
}

var (
	symDNSServiceBrowse                uintptr
	symDNSServiceRefDeallocate         uintptr
	symDNSServiceRegister              uintptr
	symDNSServiceResolve               uintptr
	symDNSServiceSetDispatchQueue      uintptr
	symOsLogImpl                       uintptr
	symDispatchQueueCreate             uintptr
	symDispatchRelease                 uintptr
	symDispatchResume                  uintptr
	symDispatchSetContext              uintptr
	symDispatchSourceCancel            uintptr
	symDispatchSourceCreate            uintptr
	symDispatchSourceGetData           uintptr
	symDispatchSourceSetCancelHandlerF uintptr
	symDispatchSourceSetEventHandlerF  uintptr
	symDladdr                          uintptr
	symMachAbsoluteTime                uintptr
	symMachTimebaseInfo                uintptr
	symOsLogCreate                     uintptr
	symOsLogTypeEnabled                uintptr
	symProcPidRusage                   uintptr
	symPthreadSelf                     uintptr
	symPthreadSetQosClassSelfNp        uintptr
	symSetenv                          uintptr
	symUnsetenv                        uintptr
)

func init() {
	systemLib.bind(&symDNSServiceBrowse, "DNSServiceBrowse")
	systemLib.bind(&symDNSServiceRefDeallocate, "DNSServiceRefDeallocate")
	systemLib.bind(&symDNSServiceRegister, "DNSServiceRegister")
	systemLib.bind(&symDNSServiceResolve, "DNSServiceResolve")
	systemLib.bind(&symDNSServiceSetDispatchQueue, "DNSServiceSetDispatchQueue")
	systemLib.bind(&symOsLogImpl, "_os_log_impl")
	systemLib.bind(&symDispatchQueueCreate, "dispatch_queue_create")
	systemLib.bind(&symDispatchRelease, "dispatch_release")
	systemLib.bind(&symDispatchResume, "dispatch_resume")
	systemLib.bind(&symDispatchSetContext, "dispatch_set_context")
	systemLib.bind(&symDispatchSourceCancel, "dispatch_source_cancel")
	systemLib.bind(&symDispatchSourceCreate, "dispatch_source_create")
	systemLib.bind(&symDispatchSourceGetData, "dispatch_source_get_data")
	systemLib.bind(&symDispatchSourceSetCancelHandlerF, "dispatch_source_set_cancel_handler_f")
	systemLib.bind(&symDispatchSourceSetEventHandlerF, "dispatch_source_set_event_handler_f")
	systemLib.bind(&symDladdr, "dladdr")
	systemLib.bind(&symMachAbsoluteTime, "mach_absolute_time")
	systemLib.bind(&symMachTimebaseInfo, "mach_timebase_info")
	systemLib.bind(&symOsLogCreate, "os_log_create")
	systemLib.bind(&symOsLogTypeEnabled, "os_log_type_enabled")
	systemLib.bind(&symProcPidRusage, "proc_pid_rusage")
	systemLib.bind(&symPthreadSelf, "pthread_self")
	systemLib.bind(&symPthreadSetQosClassSelfNp, "pthread_set_qos_class_self_np")
	systemLib.bind(&symSetenv, "setenv")
	systemLib.bind(&symUnsetenv, "unsetenv")
}
