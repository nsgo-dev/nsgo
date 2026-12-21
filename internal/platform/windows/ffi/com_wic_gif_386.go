//go:build windows

package ffi

import (
	"unsafe"
)

func WICDecoderFrameCount(self uintptr, frames *uint32) uintptr {
	return comCall(self, 12, uintptr(unsafe.Pointer(frames)))
}

func WICDecoderMetadata(self uintptr, metadata unsafe.Pointer) uintptr {
	return comCall(self, 8, uintptr(metadata))
}

func WICFrameMetadata(self uintptr, metadata unsafe.Pointer) uintptr {
	return comCall(self, 8, uintptr(metadata))
}

func WICMetadataByName(self uintptr, a0 *uint16, value unsafe.Pointer) uintptr {
	return comCall(self, 5, uintptr(unsafe.Pointer(a0)), uintptr(value))
}
