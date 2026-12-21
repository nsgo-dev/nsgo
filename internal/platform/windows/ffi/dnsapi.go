//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// The functions of dnsapi.dll reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:c
type dnsapiCalls interface {
	//c0:fn ProcDnsServiceBrowse.Addr()
	DnsServiceBrowse(request unsafe.Pointer, cancel unsafe.Pointer) uintptr
	//c0:fn ProcDnsServiceBrowseCancel.Addr()
	DnsServiceBrowseCancel(cancel unsafe.Pointer) uintptr
	//c0:fn ProcDnsServiceDeRegister.Addr()
	DnsServiceDeRegister(request unsafe.Pointer, a1 uintptr) uintptr
	//c0:fn ProcDnsServiceFreeInstance.Addr()
	DnsServiceFreeInstance(instance unsafe.Pointer)
	//c0:fn ProcDnsServiceRegister.Addr()
	DnsServiceRegister(request unsafe.Pointer, a1 uintptr) uintptr
	//c0:fn ProcDnsServiceResolve.Addr()
	DnsServiceResolve(request unsafe.Pointer, cancel unsafe.Pointer) uintptr
	//c0:fn ProcDnsServiceResolveCancel.Addr()
	DnsServiceResolveCancel(cancel unsafe.Pointer) uintptr
}

// The functions of dnsapi.dll reenter: they may run Go on the calling goroutine, or no one has shown they cannot. Their last error is returned after their result.
//
//c0:c errno
type dnsapiCallsErrno interface {
	//c0:fn ProcDnsServiceConstructInstance.Addr()
	DnsServiceConstructInstance(name *uint16, hostname *uint16, a2 uintptr, a3 uintptr, port uintptr, a5 uintptr, a6 uintptr, a7 uintptr, a8 **uint16, a9 **uint16) uintptr
}
