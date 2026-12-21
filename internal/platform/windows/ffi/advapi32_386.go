//go:build windows

package ffi

import (
	"syscall"
	"unsafe"
)

func ConvertSecurityDescriptorToStringSecurityDescriptorW(sd uintptr, instanceSDDLRevision1 uintptr, instanceDACLSecurityInfo uintptr, strPtr **uint16, strLen *uint32) (uintptr, uintptr) {
	r, _, err := procConvertSecurityDescriptorToStringSecurityDescriptorW.Call(sd, instanceSDDLRevision1, instanceDACLSecurityInfo, uintptr(unsafe.Pointer(strPtr)), uintptr(unsafe.Pointer(strLen)))
	return r, uintptr(err.(syscall.Errno))
}

func ConvertStringSecurityDescriptorToSecurityDescriptorW(a0 *uint16, instanceSDDLRevision1 uintptr, sd *uintptr, a3 uintptr) (uintptr, uintptr) {
	r, _, err := procConvertStringSecurityDescriptorToSecurityDescriptorW.Call(uintptr(unsafe.Pointer(a0)), instanceSDDLRevision1, uintptr(unsafe.Pointer(sd)), a3)
	return r, uintptr(err.(syscall.Errno))
}

func CredDeleteW(target *uint16, credTypeGeneric uintptr, a2 uintptr) (uintptr, uintptr) {
	r, _, err := procCredDeleteW.Call(uintptr(unsafe.Pointer(target)), credTypeGeneric, a2)
	return r, uintptr(err.(syscall.Errno))
}

func CredFree(c unsafe.Pointer) {
	procCredFree.Call(uintptr(c))
}

func CredReadW(target *uint16, credTypeGeneric uintptr, a2 uintptr, c unsafe.Pointer) (uintptr, uintptr) {
	r, _, err := procCredReadW.Call(uintptr(unsafe.Pointer(target)), credTypeGeneric, a2, uintptr(c))
	return r, uintptr(err.(syscall.Errno))
}

func CredWriteW(c unsafe.Pointer, a1 uintptr) (uintptr, uintptr) {
	r, _, err := procCredWriteW.Call(uintptr(c), a1)
	return r, uintptr(err.(syscall.Errno))
}

func GetSecurityInfo(pipe uintptr, instanceSEKernelObject uintptr, instanceDACLSecurityInfo uintptr, a3 uintptr, a4 uintptr, dacl *uintptr, a6 uintptr, sd *uintptr) uintptr {
	r, _, _ := procGetSecurityInfo.Call(pipe, instanceSEKernelObject, instanceDACLSecurityInfo, a3, a4, uintptr(unsafe.Pointer(dacl)), a6, uintptr(unsafe.Pointer(sd)))
	return r
}

func RegCreateKeyExW(hKEY_CURRENT_USER uintptr, a1 *uint16, a2 uintptr, a3 uintptr, regOptionVolatile uintptr, kEY_WRITE uintptr, a6 uintptr, key unsafe.Pointer, a8 uintptr) uintptr {
	r, _, _ := procRegCreateKeyExW.Call(hKEY_CURRENT_USER, uintptr(unsafe.Pointer(a1)), a2, a3, regOptionVolatile, kEY_WRITE, a6, uintptr(key), a8)
	return r
}

func RegDeleteTreeW(hKEY_CURRENT_USER uintptr, a1 *uint16) {
	procRegDeleteTreeW.Call(hKEY_CURRENT_USER, uintptr(unsafe.Pointer(a1)))
}

func RegDeleteValueW(key uintptr, a1 *uint16) uintptr {
	r, _, _ := procRegDeleteValueW.Call(key, uintptr(unsafe.Pointer(a1)))
	return r
}

func RegSetValueExW(key uintptr, valueName *uint16, a2 uintptr, rEG_SZ uintptr, v unsafe.Pointer, a5 uintptr) uintptr {
	r, _, _ := procRegSetValueExW.Call(key, uintptr(unsafe.Pointer(valueName)), a2, rEG_SZ, uintptr(v), a5)
	return r
}
