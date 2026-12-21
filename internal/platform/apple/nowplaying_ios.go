//go:build ios

package apple

import (
	"github.com/ebitengine/purego/objc"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

// artworkImage returns an autoreleased UIImage wrapping CGImage image.
func artworkImage(image uintptr, _, _ CGSize) objc.ID {
	return ffi.GetID(ffi.GetIDOfUintptr(ffi.GetID(objc.ID(Class("UIImage")), sel("alloc")), sel("initWithCGImage:"), image), sel("autorelease"))
}
