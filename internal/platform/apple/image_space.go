//go:build darwin

package apple

import (
	"sync"

	"github.com/ebitengine/purego"
)

// Core Animation shows a layer's image in its screen's color space and
// converts one in another space on the main thread as the layer's change
// commits: on a Mac, 13 to 30 ms for 120 grid thumbnails in sRGB and as
// long for a single 4000-pixel photo, against under a millisecond for
// either already in the screen's space. A view whose backend names its
// screen's space (ImageView.SetScreenSpace) has its decodes converted to it on their
// own goroutine instead.
//
// On iOS and tvOS Core Animation works in extended sRGB: sRGB and gray
// images commit as they are, but one in Display P3, such as a camera's
// photo, is converted as it commits, 40 ms for 120 thumbnails and 50 ms
// for one 4000-pixel photo in an iPhone simulator. TouchScreenSpace names
// that space, and inSpace redraws such images into 16-bit floats in it,
// which keep the colors outside sRGB a wide-gamut screen shows.

var (
	spaceOnce                  sync.Once
	cgImageGetBitsPerComponent func(uintptr) int
)

// TouchScreenSpace returns the space iOS and tvOS image views decode
// into: extended sRGB on a screen of wide gamut, sRGB otherwise. The
// spaces live as long as the process.
func TouchScreenSpace(wide bool) uintptr {
	if wide {
		ensureHDRColorSpaces()
		return cgExtendedSRGB
	}
	return srgb
}

// inSpace returns img redrawn in space, releasing img, when img is an
// 8-bit RGB or gray image in another space; otherwise img. Deeper images,
// such as HDR ones, keep theirs.
func inSpace(img, space uintptr) uintptr {
	if img == 0 || space == 0 {
		return img
	}
	ensureAtlas()  // cgColorSpaceModel, cfEqual
	ensureCanvas() // cgContextSetBlendMode
	bitmapsLoaded.Do(loadBitmaps)
	spaceOnce.Do(func() { purego.RegisterLibFunc(&cgImageGetBitsPerComponent, cgLib, "CGImageGetBitsPerComponent") })
	cs := cgImageGetColorSpace(img)
	if cs == 0 || cs == space || cfEqual(cs, space) || cgImageGetBitsPerComponent(img) != 8 {
		return img
	}
	if cgColorSpaceModel(space) != 1 { // target bitmap context is RGB
		return img
	}
	model := cgColorSpaceModel(cs)
	if model != 0 && model != 1 { // monochrome, RGB
		return img
	}
	ensureHDRColorSpaces()
	extended := cgExtendedSRGB != 0 && cfEqual(space, cgExtendedSRGB)
	if extended && (model == 0 || cfEqual(cs, srgb)) {
		return img // Core Animation shows them in extended sRGB as they are
	}
	const (
		premultipliedFirst, noneSkipFirst = 2, 6
		byteOrder32Little                 = 2 << 12
		blendCopy                         = 17
	)
	alpha := false
	switch cgImageGetAlphaInfo(img) & 0x1f {
	case 1, 2, 3, 4: // premultiplied or straight alpha, last or first
		alpha = true
	case 7: // a mask
		return img
	}
	bits, info := uintptr(8), uint32(noneSkipFirst|byteOrder32Little)
	if alpha {
		info = premultipliedFirst | byteOrder32Little
	}
	if extended {
		// 8 bits would clip the colors outside sRGB: RGBA half floats.
		const premultipliedLast, noneSkipLast, byteOrder16Little, floats = 1, 5, 1 << 12, 1 << 8
		bits, info = 16, noneSkipLast|byteOrder16Little|floats
		if alpha {
			info = premultipliedLast | byteOrder16Little | floats
		}
	}
	w, h := cgImageGetWidth(img), cgImageGetHeight(img)
	if w <= 0 || h <= 0 {
		return img
	}
	ctx := cgBitmapContextCreate(0, uintptr(w), uintptr(h), bits, 0, space, info)
	if ctx == 0 {
		return img
	}
	defer Release(ctx)
	cgContextSetBlendMode(ctx, blendCopy)
	cgContextDrawImage(ctx, Rect(0, 0, float64(w), float64(h)), img)
	out := cgBitmapContextCreateImage(ctx)
	if out == 0 {
		return img
	}
	Release(img)
	return out
}
