//go:build windows

package ffi

import (
	"syscall"
	"unsafe"
)

func ConvertSecurityDescriptorToStringSecurityDescriptorW(securityDescriptor uintptr, requestedStringSDRevision uintptr, securityInformation uintptr, stringSecurityDescriptor **uint16, stringSecurityDescriptorLen *uint32) (uintptr, uintptr) {
	r, _, err := procConvertSecurityDescriptorToStringSecurityDescriptorW.Call(securityDescriptor, requestedStringSDRevision, securityInformation, uintptr(unsafe.Pointer(stringSecurityDescriptor)), uintptr(unsafe.Pointer(stringSecurityDescriptorLen)))
	return r, uintptr(err.(syscall.Errno))
}

func ConvertStringSecurityDescriptorToSecurityDescriptorW(stringSecurityDescriptor *uint16, stringSDRevision uintptr, securityDescriptor *uintptr, securityDescriptorSize uintptr) (uintptr, uintptr) {
	r, _, err := procConvertStringSecurityDescriptorToSecurityDescriptorW.Call(uintptr(unsafe.Pointer(stringSecurityDescriptor)), stringSDRevision, uintptr(unsafe.Pointer(securityDescriptor)), securityDescriptorSize)
	return r, uintptr(err.(syscall.Errno))
}

func CredDeleteW(targetName *uint16, typ uintptr, flags uintptr) (uintptr, uintptr) {
	r, _, err := procCredDeleteW.Call(uintptr(unsafe.Pointer(targetName)), typ, flags)
	return r, uintptr(err.(syscall.Errno))
}

func CredFree(buffer unsafe.Pointer) {
	procCredFree.Call(uintptr(buffer))
}

func CredReadW(targetName *uint16, typ uintptr, flags uintptr, credential unsafe.Pointer) (uintptr, uintptr) {
	r, _, err := procCredReadW.Call(uintptr(unsafe.Pointer(targetName)), typ, flags, uintptr(credential))
	return r, uintptr(err.(syscall.Errno))
}

func CredWriteW(credential unsafe.Pointer, flags uintptr) (uintptr, uintptr) {
	r, _, err := procCredWriteW.Call(uintptr(credential), flags)
	return r, uintptr(err.(syscall.Errno))
}

func GetSecurityInfo(handle uintptr, objectType uintptr, securityInfo uintptr, ppsidOwner uintptr, ppsidGroup uintptr, ppDacl *uintptr, ppSacl uintptr, ppSecurityDescriptor *uintptr) uintptr {
	r, _, _ := procGetSecurityInfo.Call(handle, objectType, securityInfo, ppsidOwner, ppsidGroup, uintptr(unsafe.Pointer(ppDacl)), ppSacl, uintptr(unsafe.Pointer(ppSecurityDescriptor)))
	return r
}

func RegCreateKeyExW(hKey uintptr, lpSubKey *uint16, reserved uintptr, lpClass uintptr, dwOptions uintptr, samDesired uintptr, lpSecurityAttributes uintptr, phkResult unsafe.Pointer, lpdwDisposition uintptr) uintptr {
	r, _, _ := procRegCreateKeyExW.Call(hKey, uintptr(unsafe.Pointer(lpSubKey)), reserved, lpClass, dwOptions, samDesired, lpSecurityAttributes, uintptr(phkResult), lpdwDisposition)
	return r
}

func RegDeleteTreeW(hKey uintptr, lpSubKey *uint16) {
	procRegDeleteTreeW.Call(hKey, uintptr(unsafe.Pointer(lpSubKey)))
}

func RegDeleteValueW(hKey uintptr, lpValueName *uint16) uintptr {
	r, _, _ := procRegDeleteValueW.Call(hKey, uintptr(unsafe.Pointer(lpValueName)))
	return r
}

func RegSetValueExW(hKey uintptr, lpValueName *uint16, reserved uintptr, dwType uintptr, lpData unsafe.Pointer, cbData uintptr) uintptr {
	r, _, _ := procRegSetValueExW.Call(hKey, uintptr(unsafe.Pointer(lpValueName)), reserved, dwType, uintptr(lpData), cbData)
	return r
}
