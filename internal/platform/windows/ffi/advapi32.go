//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// The functions of advapi32.dll reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:c
type advapi32Calls interface {
	//c0:fn procCredFree.Addr()
	CredFree(c unsafe.Pointer)
	//c0:fn procGetSecurityInfo.Addr()
	GetSecurityInfo(pipe uintptr, instanceSEKernelObject uintptr, instanceDACLSecurityInfo uintptr, a3 uintptr, a4 uintptr, dacl *uintptr, a6 uintptr, sd *uintptr) uintptr
	//c0:fn procRegCreateKeyExW.Addr()
	RegCreateKeyExW(hKEY_CURRENT_USER uintptr, a1 *uint16, a2 uintptr, a3 uintptr, regOptionVolatile uintptr, kEY_WRITE uintptr, a6 uintptr, key unsafe.Pointer, a8 uintptr) uintptr
	//c0:fn procRegDeleteTreeW.Addr()
	RegDeleteTreeW(hKEY_CURRENT_USER uintptr, a1 *uint16)
	//c0:fn procRegDeleteValueW.Addr()
	RegDeleteValueW(key uintptr, a1 *uint16) uintptr
	//c0:fn procRegSetValueExW.Addr()
	RegSetValueExW(key uintptr, valueName *uint16, a2 uintptr, rEG_SZ uintptr, v unsafe.Pointer, a5 uintptr) uintptr
}

// The functions of advapi32.dll reenter: they may run Go on the calling goroutine, or no one has shown they cannot. Their last error is returned after their result.
//
//c0:c errno
type advapi32CallsErrno interface {
	//c0:fn procConvertSecurityDescriptorToStringSecurityDescriptorW.Addr()
	ConvertSecurityDescriptorToStringSecurityDescriptorW(sd uintptr, instanceSDDLRevision1 uintptr, instanceDACLSecurityInfo uintptr, strPtr **uint16, strLen *uint32) uintptr
	//c0:fn procConvertStringSecurityDescriptorToSecurityDescriptorW.Addr()
	ConvertStringSecurityDescriptorToSecurityDescriptorW(a0 *uint16, instanceSDDLRevision1 uintptr, sd *uintptr, a3 uintptr) uintptr
	//c0:fn procCredDeleteW.Addr()
	CredDeleteW(target *uint16, credTypeGeneric uintptr, a2 uintptr) uintptr
	//c0:fn procCredReadW.Addr()
	CredReadW(target *uint16, credTypeGeneric uintptr, a2 uintptr, c unsafe.Pointer) uintptr
	//c0:fn procCredWriteW.Addr()
	CredWriteW(c unsafe.Pointer, a1 uintptr) uintptr
}
