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
	DnsServiceBrowse(pRequest unsafe.Pointer, pCancel unsafe.Pointer) uintptr
	//c0:fn ProcDnsServiceBrowseCancel.Addr()
	DnsServiceBrowseCancel(pCancelHandle unsafe.Pointer) uintptr
	//c0:fn ProcDnsServiceDeRegister.Addr()
	DnsServiceDeRegister(pRequest unsafe.Pointer, pCancel uintptr) uintptr
	//c0:fn ProcDnsServiceFreeInstance.Addr()
	DnsServiceFreeInstance(pInstance unsafe.Pointer)
	//c0:fn ProcDnsServiceRegister.Addr()
	DnsServiceRegister(pRequest unsafe.Pointer, pCancel uintptr) uintptr
	//c0:fn ProcDnsServiceResolve.Addr()
	DnsServiceResolve(pRequest unsafe.Pointer, pCancel unsafe.Pointer) uintptr
	//c0:fn ProcDnsServiceResolveCancel.Addr()
	DnsServiceResolveCancel(pCancelHandle unsafe.Pointer) uintptr
}

// The functions of dnsapi.dll reenter: they may run Go on the calling goroutine, or no one has shown they cannot. Their last error is returned after their result.
//
//c0:c errno
type dnsapiCallsErrno interface {
	//c0:fn ProcDnsServiceConstructInstance.Addr()
	DnsServiceConstructInstance(pServiceName *uint16, pHostName *uint16, pIp4 uintptr, pIp6 uintptr, wPort uintptr, wPriority uintptr, wWeight uintptr, dwPropertiesCount uintptr, keys **uint16, values **uint16) uintptr
}
