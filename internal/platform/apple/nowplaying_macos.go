//go:build darwin && !ios

package apple

import "github.com/ebitengine/purego/objc"

// artworkImage returns an autoreleased NSImage wrapping CGImage image at
// requested size (falling back to natural when requested is empty).
func artworkImage(image uintptr, natural, requested CGSize) objc.ID {
	if requested.Width <= 0 || requested.Height <= 0 {
		requested = natural
	}
	return objc.ID(Class("NSImage")).Send(sel("alloc")).Send(sel("initWithCGImage:size:"), image, requested).Send(sel("autorelease"))
}
