//go:build windows

package ffi

import (
	"unsafe"
)

func WICCreateDecoderFromStream(self uintptr, pIStream uintptr, pguidVendor uintptr, metadataOptions uintptr, ppIDecoder unsafe.Pointer) uintptr {
	return comCall(self, 4, pIStream, pguidVendor, metadataOptions, uintptr(ppIDecoder))
}

func WICCreateScaler(self uintptr, ppIBitmapScaler unsafe.Pointer) uintptr {
	return comCall(self, 11, uintptr(ppIBitmapScaler))
}

func WICCreateStream(self uintptr, ppIWICStream unsafe.Pointer) uintptr {
	return comCall(self, 14, uintptr(ppIWICStream))
}

func WICDecoderFrame(self uintptr, index uintptr, ppIBitmapFrame unsafe.Pointer) uintptr {
	return comCall(self, 13, index, uintptr(ppIBitmapFrame))
}

func WICDecoderGetFrameCount(self uintptr, pCount *uint32) uintptr {
	return comCall(self, 12, uintptr(unsafe.Pointer(pCount)))
}

func WICFactoryCreateDecoderFromFilename(self uintptr, wzFilename *uint16, pguidVendor uintptr, dwDesiredAccess uintptr, metadataOptions uintptr, ppIDecoder unsafe.Pointer) uintptr {
	return comCall(self, 3, uintptr(unsafe.Pointer(wzFilename)), pguidVendor, dwDesiredAccess, metadataOptions, uintptr(ppIDecoder))
}

func WICScalerInitialize(self uintptr, pISource uintptr, uiWidth uintptr, uiHeight uintptr, mode uintptr) uintptr {
	return comCall(self, 8, pISource, uiWidth, uiHeight, mode)
}

func WICSourceCopyPixels(self uintptr, prc uintptr, cbStride uintptr, cbBufferSize uintptr, pbBuffer unsafe.Pointer) uintptr {
	return comCall(self, 7, prc, cbStride, cbBufferSize, uintptr(pbBuffer))
}

func WICSourceSize(self uintptr, puiWidth *uint32, puiHeight *uint32) uintptr {
	return comCall(self, 3, uintptr(unsafe.Pointer(puiWidth)), uintptr(unsafe.Pointer(puiHeight)))
}

func WICStreamFromMemory(self uintptr, pbBuffer uintptr, cbBufferSize uintptr) uintptr {
	return comCall(self, 16, pbBuffer, cbBufferSize)
}
