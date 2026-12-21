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
	ACGetDevicePeriod(self uintptr, phnsDefaultDevicePeriod *int64, phnsMinimumDevicePeriod *int64)
	//c0:slot 8
	ACGetMixFormat(self uintptr, ppDeviceFormat *unsafe.Pointer) uintptr
	//c0:slot 3
	CCGetBuffer(self uintptr, ppData *unsafe.Pointer, pNumFramesToRead *uint32, pdwFlags *uint32, pu64DevicePosition *uint64, pu64QPCPosition *uint64) uintptr
	//c0:slot 5
	CCGetNextPacketSize(self uintptr, pNumFramesInNextPacket *uint32) uintptr
	//c0:slot 4
	CCReleaseBuffer(self uintptr, numFramesRead uintptr)
}
