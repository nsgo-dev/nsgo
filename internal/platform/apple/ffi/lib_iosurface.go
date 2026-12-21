//go:build darwin

package ffi

// IOSurface's functions that are leaves, each group saying why.
//
//c0:c noreenter
type ioSurfaceLeaves interface {
	// Pixel buffers and surfaces are read and locked in C alone.
	//c0:fn symIOSurfaceGetHeight
	IOSurfaceGetHeight(a0 uintptr) uintptr
	//c0:fn symIOSurfaceGetHeightOfPlane
	IOSurfaceGetHeightOfPlane(a0 uintptr, a1 uintptr) uintptr
	//c0:fn symIOSurfaceGetPixelFormat
	IOSurfaceGetPixelFormat(a0 uintptr) uint32
	//c0:fn symIOSurfaceGetPlaneCount
	IOSurfaceGetPlaneCount(a0 uintptr) uintptr
	//c0:fn symIOSurfaceGetTypeID
	IOSurfaceGetTypeID() uintptr
	//c0:fn symIOSurfaceGetWidth
	IOSurfaceGetWidth(a0 uintptr) uintptr
	//c0:fn symIOSurfaceGetWidthOfPlane
	IOSurfaceGetWidthOfPlane(a0 uintptr, a1 uintptr) uintptr
}

var (
	symIOSurfaceGetHeight        uintptr
	symIOSurfaceGetHeightOfPlane uintptr
	symIOSurfaceGetPixelFormat   uintptr
	symIOSurfaceGetPlaneCount    uintptr
	symIOSurfaceGetTypeID        uintptr
	symIOSurfaceGetWidth         uintptr
	symIOSurfaceGetWidthOfPlane  uintptr
)

func init() {
	ioSurfaceLib.bind(&symIOSurfaceGetHeight, "IOSurfaceGetHeight")
	ioSurfaceLib.bind(&symIOSurfaceGetHeightOfPlane, "IOSurfaceGetHeightOfPlane")
	ioSurfaceLib.bind(&symIOSurfaceGetPixelFormat, "IOSurfaceGetPixelFormat")
	ioSurfaceLib.bind(&symIOSurfaceGetPlaneCount, "IOSurfaceGetPlaneCount")
	ioSurfaceLib.bind(&symIOSurfaceGetTypeID, "IOSurfaceGetTypeID")
	ioSurfaceLib.bind(&symIOSurfaceGetWidth, "IOSurfaceGetWidth")
	ioSurfaceLib.bind(&symIOSurfaceGetWidthOfPlane, "IOSurfaceGetWidthOfPlane")
}
