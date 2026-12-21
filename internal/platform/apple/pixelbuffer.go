//go:build darwin

package apple

import (
	"sync"

	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

const pixelBGRA = uint32(0x42475241) // kCVPixelFormatType_32BGRA

var (
	pixelBuffersLoaded sync.Once
	cvPixelFormatKey   uintptr
)

func loadPixelBuffers() {
	cv := load("/System/Library/Frameworks/CoreVideo.framework/CoreVideo")
	cvPixelFormatKey = constant(cv, "kCVPixelBufferPixelFormatTypeKey")
	ffi.LoadCoreVideo()
}
