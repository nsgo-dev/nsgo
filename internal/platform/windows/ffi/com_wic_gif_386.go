//go:build windows

package ffi

import (
	"unsafe"
)

func WICDecoderFrameCount(self uintptr, pCount *uint32) uintptr {
	return comCall(self, 12, uintptr(unsafe.Pointer(pCount)))
}

func WICDecoderMetadata(self uintptr, ppIMetadataQueryReader unsafe.Pointer) uintptr {
	return comCall(self, 8, uintptr(ppIMetadataQueryReader))
}

func WICFrameMetadata(self uintptr, ppIMetadataQueryReader unsafe.Pointer) uintptr {
	return comCall(self, 8, uintptr(ppIMetadataQueryReader))
}

func WICMetadataByName(self uintptr, wzName *uint16, pvarValue unsafe.Pointer) uintptr {
	return comCall(self, 5, uintptr(unsafe.Pointer(wzName)), uintptr(pvarValue))
}
