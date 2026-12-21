//go:build darwin

package apple

import (
	"math"

	"github.com/ebitengine/purego/objc"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

// LayerImage draws layer's tree, w by h points from its origin, into a new
// sRGB CGImage at scale pixels a point, which the caller releases; 0 when
// it cannot. Call it on the main thread. renderInContext: draws no Metal
// layer, video, web page, backdrop blur or glass, as Picture does not.
func LayerImage(layer objc.ID, w, h, scale float64) uintptr {
	pw, ph := int(math.Ceil(w*scale)), int(math.Ceil(h*scale))
	if layer == 0 || pw <= 0 || ph <= 0 {
		return 0
	}
	bitmapsLoaded.Do(loadBitmaps)
	const premultipliedFirst, byteOrder32Little = 2, 2 << 12
	ctx := cgBitmapContextCreate(0, uintptr(pw), uintptr(ph), 8, uintptr(pw*4), srgb, premultipliedFirst|byteOrder32Little)
	if ctx == 0 {
		return 0
	}
	defer Release(ctx)
	ffi.CGContextClearRect(ctx, Rect(0, 0, float64(pw), float64(ph)))
	// Layers draw with y down from the top, as the bitmap's rows go.
	ffi.CGContextTranslateCTM(ctx, 0, float64(ph))
	ffi.CGContextScaleCTM(ctx, scale, -scale)
	WithoutAnimation(func() { ffi.SendUintptr(layer, sel("renderInContext:"), ctx) })
	return ffi.CGBitmapContextCreateImage(ctx)
}

// DrawImage draws image into ctx's rectangle r.
func DrawImage(ctx uintptr, r CGRect, image uintptr) {
	if ctx == 0 || image == 0 {
		return
	}
	ffi.CGContextDrawImage(ctx, r, image)
}

// DrawImageFilling draws image over ctx's clip bounds, whether ctx's user
// space is in points or in pixels.
func DrawImageFilling(ctx uintptr, image uintptr) {
	if ctx == 0 || image == 0 {
		return
	}
	bitmapsLoaded.Do(loadBitmaps)
	ffi.CGContextDrawImage(ctx, ffi.CGContextGetClipBoundingBox(ctx), image)
}
