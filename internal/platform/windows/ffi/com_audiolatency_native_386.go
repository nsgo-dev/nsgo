//go:build windows

package ffi

import (
	"unsafe"
)

func ACGetDevicePeriod(self uintptr, period *int64, minimum *int64) {
	comCall(self, 9, uintptr(unsafe.Pointer(period)), uintptr(unsafe.Pointer(minimum)))
}

func ACGetMixFormat(self uintptr, format *unsafe.Pointer) uintptr {
	return comCall(self, 8, uintptr(unsafe.Pointer(format)))
}

func CCGetBuffer(self uintptr, data *unsafe.Pointer, frames *uint32, flags *uint32, position *uint64, qpc *uint64) uintptr {
	return comCall(self, 3, uintptr(unsafe.Pointer(data)), uintptr(unsafe.Pointer(frames)), uintptr(unsafe.Pointer(flags)), uintptr(unsafe.Pointer(position)), uintptr(unsafe.Pointer(qpc)))
}

func CCGetNextPacketSize(self uintptr, size *uint32) uintptr {
	return comCall(self, 5, uintptr(unsafe.Pointer(size)))
}

func CCReleaseBuffer(self uintptr, frames uintptr) {
	comCall(self, 4, frames)
}
