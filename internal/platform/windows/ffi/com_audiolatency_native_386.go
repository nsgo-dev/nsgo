//go:build windows

package ffi

import (
	"unsafe"
)

func ACGetDevicePeriod(self uintptr, phnsDefaultDevicePeriod *int64, phnsMinimumDevicePeriod *int64) {
	comCall(self, 9, uintptr(unsafe.Pointer(phnsDefaultDevicePeriod)), uintptr(unsafe.Pointer(phnsMinimumDevicePeriod)))
}

func ACGetMixFormat(self uintptr, ppDeviceFormat *unsafe.Pointer) uintptr {
	return comCall(self, 8, uintptr(unsafe.Pointer(ppDeviceFormat)))
}

func CCGetBuffer(self uintptr, ppData *unsafe.Pointer, pNumFramesToRead *uint32, pdwFlags *uint32, pu64DevicePosition *uint64, pu64QPCPosition *uint64) uintptr {
	return comCall(self, 3, uintptr(unsafe.Pointer(ppData)), uintptr(unsafe.Pointer(pNumFramesToRead)), uintptr(unsafe.Pointer(pdwFlags)), uintptr(unsafe.Pointer(pu64DevicePosition)), uintptr(unsafe.Pointer(pu64QPCPosition)))
}

func CCGetNextPacketSize(self uintptr, pNumFramesInNextPacket *uint32) uintptr {
	return comCall(self, 5, uintptr(unsafe.Pointer(pNumFramesInNextPacket)))
}

func CCReleaseBuffer(self uintptr, numFramesRead uintptr) {
	comCall(self, 4, numFramesRead)
}
