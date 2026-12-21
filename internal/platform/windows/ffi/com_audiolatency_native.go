//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// The COM methods of audiolatency_native.go reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:com
type audiolatencyNativeMethods interface {
	//c0:slot 9
	ACGetDevicePeriod(self uintptr, period *int64, minimum *int64)
	//c0:slot 8
	ACGetMixFormat(self uintptr, format *unsafe.Pointer) uintptr
	//c0:slot 3
	CCGetBuffer(self uintptr, data *unsafe.Pointer, frames *uint32, flags *uint32, position *uint64, qpc *uint64) uintptr
	//c0:slot 5
	CCGetNextPacketSize(self uintptr, size *uint32) uintptr
	//c0:slot 4
	CCReleaseBuffer(self uintptr, frames uintptr)
}
