//go:build darwin && !ios

package apple

import (
	"github.com/ebitengine/purego/objc"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

// artworkImage returns an autoreleased NSImage wrapping CGImage image at
// requested size (falling back to natural when requested is empty).
func artworkImage(image uintptr, natural, requested CGSize) objc.ID {
	if requested.Width <= 0 || requested.Height <= 0 {
		requested = natural
	}
	return ffi.GetID(ffi.GetIDOfUintptrSize(ffi.GetID(objc.ID(Class("NSImage")), sel("alloc")), sel("initWithCGImage:size:"), image, requested), sel("autorelease"))
}
