//go:build windows

package ffi

import (
	"syscall"
	"unsafe"
)

func DnsServiceConstructInstance(pServiceName *uint16, pHostName *uint16, pIp4 uintptr, pIp6 uintptr, wPort uintptr, wPriority uintptr, wWeight uintptr, dwPropertiesCount uintptr, keys **uint16, values **uint16) (uintptr, uintptr) {
	r, _, err := ProcDnsServiceConstructInstance.Call(uintptr(unsafe.Pointer(pServiceName)), uintptr(unsafe.Pointer(pHostName)), pIp4, pIp6, wPort, wPriority, wWeight, dwPropertiesCount, uintptr(unsafe.Pointer(keys)), uintptr(unsafe.Pointer(values)))
	return r, uintptr(err.(syscall.Errno))
}

func DnsServiceDeRegister(pRequest unsafe.Pointer, pCancel uintptr) uintptr {
	r, _, _ := ProcDnsServiceDeRegister.Call(uintptr(pRequest), pCancel)
	return r
}

func DnsServiceFreeInstance(pInstance unsafe.Pointer) {
	ProcDnsServiceFreeInstance.Call(uintptr(pInstance))
}

func DnsServiceRegister(pRequest unsafe.Pointer, pCancel uintptr) uintptr {
	r, _, _ := ProcDnsServiceRegister.Call(uintptr(pRequest), pCancel)
	return r
}

func DnsServiceBrowse(pRequest unsafe.Pointer, pCancel unsafe.Pointer) uintptr {
	r, _, _ := ProcDnsServiceBrowse.Call(uintptr(pRequest), uintptr(pCancel))
	return r
}

func DnsServiceBrowseCancel(pCancelHandle unsafe.Pointer) uintptr {
	r, _, _ := ProcDnsServiceBrowseCancel.Call(uintptr(pCancelHandle))
	return r
}

func DnsServiceResolve(pRequest unsafe.Pointer, pCancel unsafe.Pointer) uintptr {
	r, _, _ := ProcDnsServiceResolve.Call(uintptr(pRequest), uintptr(pCancel))
	return r
}

func DnsServiceResolveCancel(pCancelHandle unsafe.Pointer) uintptr {
	r, _, _ := ProcDnsServiceResolveCancel.Call(uintptr(pCancelHandle))
	return r
}
