//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// The COM methods of webprocess.go reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:com
type webprocessMethods interface {
	//c0:slot 18
	Env8GetProcessInfos(self uintptr, value unsafe.Pointer) uintptr
	//c0:slot 4
	ProcessInfoGetKind(self uintptr, kind *int32)
	//c0:slot 3
	ProcessInfoGetProcessID(self uintptr, value *int32)
	//c0:slot 3
	ProcessInfosGetCount(self uintptr, value *uint32)
	//c0:slot 4
	ProcessInfosGetValueAt(self uintptr, index uintptr, value unsafe.Pointer) uintptr
}
