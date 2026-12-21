//go:build windows

package ffi

import (
	"unsafe"
)

func WICCreateDecoderFromStream(self uintptr, stream uintptr, a1 uintptr, a2 uintptr, decoder unsafe.Pointer) uintptr {
	return comCall(self, 4, stream, a1, a2, uintptr(decoder))
}

func WICCreateScaler(self uintptr, scaler unsafe.Pointer) uintptr {
	return comCall(self, 11, uintptr(scaler))
}

func WICCreateStream(self uintptr, stream unsafe.Pointer) uintptr {
	return comCall(self, 14, uintptr(stream))
}

func WICDecoderFrame(self uintptr, index uintptr, frame unsafe.Pointer) uintptr {
	return comCall(self, 13, index, uintptr(frame))
}

func WICDecoderGetFrameCount(self uintptr, count *uint32) uintptr {
	return comCall(self, 12, uintptr(unsafe.Pointer(count)))
}

func WICFactoryCreateDecoderFromFilename(self uintptr, pathUTF16 *uint16, a1 uintptr, genericRead uintptr, wicDecodeMetadataCacheOnDemand uintptr, decoder unsafe.Pointer) uintptr {
	return comCall(self, 3, uintptr(unsafe.Pointer(pathUTF16)), a1, genericRead, wicDecodeMetadataCacheOnDemand, uintptr(decoder))
}

func WICScalerInitialize(self uintptr, source uintptr, outW uintptr, outH uintptr, interpolationFant uintptr) uintptr {
	return comCall(self, 8, source, outW, outH, interpolationFant)
}

func WICSourceCopyPixels(self uintptr, a0 uintptr, a1 uintptr, a2 uintptr, mem unsafe.Pointer) uintptr {
	return comCall(self, 7, a0, a1, a2, uintptr(mem))
}

func WICSourceSize(self uintptr, width *uint32, height *uint32) uintptr {
	return comCall(self, 3, uintptr(unsafe.Pointer(width)), uintptr(unsafe.Pointer(height)))
}

func WICStreamFromMemory(self uintptr, mem uintptr, n uintptr) uintptr {
	return comCall(self, 16, mem, n)
}
