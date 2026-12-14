//go:build ios

package apple

import "github.com/ebitengine/purego/objc"

// artworkImage returns an autoreleased UIImage wrapping CGImage image.
func artworkImage(image uintptr, _, _ CGSize) objc.ID {
	return objc.ID(Class("UIImage")).Send(sel("alloc")).Send(sel("initWithCGImage:"), image).Send(sel("autorelease"))
}
