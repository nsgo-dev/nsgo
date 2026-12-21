//go:build darwin

package ffi

// ImageIO's functions NSGo calls that may call back into Go, or that NSGo does not
// know cannot: they reenter.
//
//c0:c
type imageIOCalls interface {
	//c0:fn symCGImageDestinationAddImage
	CGImageDestinationAddImage(dest uintptr, image uintptr, properties uintptr)
	//c0:fn symCGImageDestinationCreateWithData
	CGImageDestinationCreateWithData(data uintptr, uti uintptr, count int, options uintptr) uintptr
	//c0:fn symCGImageDestinationFinalize
	CGImageDestinationFinalize(dest uintptr) bool
	//c0:fn symCGImageSourceCopyPropertiesAtIndex
	CGImageSourceCopyPropertiesAtIndex(src uintptr, i int, options uintptr) uintptr
	//c0:fn symCGImageSourceCreateImageAtIndex
	CGImageSourceCreateImageAtIndex(src uintptr, i int, options uintptr) uintptr
	//c0:fn symCGImageSourceCreateThumbnailAtIndex
	CGImageSourceCreateThumbnailAtIndex(src uintptr, i int, options uintptr) uintptr
	//c0:fn symCGImageSourceCreateWithData
	CGImageSourceCreateWithData(data uintptr, options uintptr) uintptr
	//c0:fn symCGImageSourceCreateWithURL
	CGImageSourceCreateWithURL(url uintptr, options uintptr) uintptr
	//c0:fn symCGImageSourceGetCount
	CGImageSourceGetCount(src uintptr) int
}

var (
	symCGImageDestinationAddImage          uintptr
	symCGImageDestinationCreateWithData    uintptr
	symCGImageDestinationFinalize          uintptr
	symCGImageSourceCopyPropertiesAtIndex  uintptr
	symCGImageSourceCreateImageAtIndex     uintptr
	symCGImageSourceCreateThumbnailAtIndex uintptr
	symCGImageSourceCreateWithData         uintptr
	symCGImageSourceCreateWithURL          uintptr
	symCGImageSourceGetCount               uintptr
)

func init() {
	imageIOLib.bind(&symCGImageDestinationAddImage, "CGImageDestinationAddImage")
	imageIOLib.bind(&symCGImageDestinationCreateWithData, "CGImageDestinationCreateWithData")
	imageIOLib.bind(&symCGImageDestinationFinalize, "CGImageDestinationFinalize")
	imageIOLib.bind(&symCGImageSourceCopyPropertiesAtIndex, "CGImageSourceCopyPropertiesAtIndex")
	imageIOLib.bind(&symCGImageSourceCreateImageAtIndex, "CGImageSourceCreateImageAtIndex")
	imageIOLib.bind(&symCGImageSourceCreateThumbnailAtIndex, "CGImageSourceCreateThumbnailAtIndex")
	imageIOLib.bind(&symCGImageSourceCreateWithData, "CGImageSourceCreateWithData")
	imageIOLib.bind(&symCGImageSourceCreateWithURL, "CGImageSourceCreateWithURL")
	imageIOLib.bind(&symCGImageSourceGetCount, "CGImageSourceGetCount")
}
