//go:build darwin

package ffi

// VideoToolbox's functions NSGo calls that may call back into Go, or that NSGo does not
// know cannot: they reenter.
//
//c0:c
type videoToolboxCalls interface {
	//c0:fn symVTCreateCGImageFromCVPixelBuffer
	VTCreateCGImageFromCVPixelBuffer(a0 uintptr, a1 uintptr, a2 *uintptr) int32
}

var (
	symVTCreateCGImageFromCVPixelBuffer uintptr
)

func init() {
	videoToolboxLib.bind(&symVTCreateCGImageFromCVPixelBuffer, "VTCreateCGImageFromCVPixelBuffer")
}
