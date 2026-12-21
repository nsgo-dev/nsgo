//go:build darwin

package ffi

// VideoToolbox's functions NSGo calls that may call back into Go, or that NSGo does not
// know cannot: they reenter.
//
//c0:c
type videoToolboxCalls interface {
	//c0:fn symVTCreateCGImageFromCVPixelBuffer
	VTCreateCGImageFromCVPixelBuffer(pixelBuffer uintptr, options uintptr, imageOut *uintptr) int32
}

var (
	symVTCreateCGImageFromCVPixelBuffer uintptr
)

func init() {
	videoToolboxLib.bind(&symVTCreateCGImageFromCVPixelBuffer, "VTCreateCGImageFromCVPixelBuffer")
}
