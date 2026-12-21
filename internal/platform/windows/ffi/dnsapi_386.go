//go:build windows

package ffi

import (
	"syscall"
	"unsafe"
)

func DnsServiceConstructInstance(name *uint16, hostname *uint16, a2 uintptr, a3 uintptr, port uintptr, a5 uintptr, a6 uintptr, a7 uintptr, a8 **uint16, a9 **uint16) (uintptr, uintptr) {
	r, _, err := ProcDnsServiceConstructInstance.Call(uintptr(unsafe.Pointer(name)), uintptr(unsafe.Pointer(hostname)), a2, a3, port, a5, a6, a7, uintptr(unsafe.Pointer(a8)), uintptr(unsafe.Pointer(a9)))
	return r, uintptr(err.(syscall.Errno))
}

func DnsServiceDeRegister(request unsafe.Pointer, a1 uintptr) uintptr {
	r, _, _ := ProcDnsServiceDeRegister.Call(uintptr(request), a1)
	return r
}

func DnsServiceFreeInstance(instance unsafe.Pointer) {
	ProcDnsServiceFreeInstance.Call(uintptr(instance))
}

func DnsServiceRegister(request unsafe.Pointer, a1 uintptr) uintptr {
	r, _, _ := ProcDnsServiceRegister.Call(uintptr(request), a1)
	return r
}

func DnsServiceBrowse(request unsafe.Pointer, cancel unsafe.Pointer) uintptr {
	r, _, _ := ProcDnsServiceBrowse.Call(uintptr(request), uintptr(cancel))
	return r
}

func DnsServiceBrowseCancel(cancel unsafe.Pointer) uintptr {
	r, _, _ := ProcDnsServiceBrowseCancel.Call(uintptr(cancel))
	return r
}

func DnsServiceResolve(request unsafe.Pointer, cancel unsafe.Pointer) uintptr {
	r, _, _ := ProcDnsServiceResolve.Call(uintptr(request), uintptr(cancel))
	return r
}

func DnsServiceResolveCancel(cancel unsafe.Pointer) uintptr {
	r, _, _ := ProcDnsServiceResolveCancel.Call(uintptr(cancel))
	return r
}
