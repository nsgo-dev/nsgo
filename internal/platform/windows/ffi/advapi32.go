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
	CredFree(buffer unsafe.Pointer)
	//c0:fn procGetSecurityInfo.Addr()
	GetSecurityInfo(handle uintptr, objectType uintptr, securityInfo uintptr, ppsidOwner uintptr, ppsidGroup uintptr, ppDacl *uintptr, ppSacl uintptr, ppSecurityDescriptor *uintptr) uintptr
	//c0:fn procRegCreateKeyExW.Addr()
	RegCreateKeyExW(hKey uintptr, lpSubKey *uint16, reserved uintptr, lpClass uintptr, dwOptions uintptr, samDesired uintptr, lpSecurityAttributes uintptr, phkResult unsafe.Pointer, lpdwDisposition uintptr) uintptr
	//c0:fn procRegDeleteTreeW.Addr()
	RegDeleteTreeW(hKey uintptr, lpSubKey *uint16)
	//c0:fn procRegDeleteValueW.Addr()
	RegDeleteValueW(hKey uintptr, lpValueName *uint16) uintptr
	//c0:fn procRegSetValueExW.Addr()
	RegSetValueExW(hKey uintptr, lpValueName *uint16, reserved uintptr, dwType uintptr, lpData unsafe.Pointer, cbData uintptr) uintptr
}

// The functions of advapi32.dll reenter: they may run Go on the calling goroutine, or no one has shown they cannot. Their last error is returned after their result.
//
//c0:c errno
type advapi32CallsErrno interface {
	//c0:fn procConvertSecurityDescriptorToStringSecurityDescriptorW.Addr()
	ConvertSecurityDescriptorToStringSecurityDescriptorW(securityDescriptor uintptr, requestedStringSDRevision uintptr, securityInformation uintptr, stringSecurityDescriptor **uint16, stringSecurityDescriptorLen *uint32) uintptr
	//c0:fn procConvertStringSecurityDescriptorToSecurityDescriptorW.Addr()
	ConvertStringSecurityDescriptorToSecurityDescriptorW(stringSecurityDescriptor *uint16, stringSDRevision uintptr, securityDescriptor *uintptr, securityDescriptorSize uintptr) uintptr
	//c0:fn procCredDeleteW.Addr()
	CredDeleteW(targetName *uint16, typ uintptr, flags uintptr) uintptr
	//c0:fn procCredReadW.Addr()
	CredReadW(targetName *uint16, typ uintptr, flags uintptr, credential unsafe.Pointer) uintptr
	//c0:fn procCredWriteW.Addr()
	CredWriteW(credential unsafe.Pointer, flags uintptr) uintptr
}
