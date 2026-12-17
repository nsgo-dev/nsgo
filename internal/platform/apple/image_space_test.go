//go:build darwin

package apple

import (
	"encoding/binary"
	"math"
	"testing"
	"unsafe"

	"github.com/ebitengine/purego"
)

// halfPixel reads the first pixel of an image of RGBA half floats.
func halfPixel(t *testing.T, img uintptr) [4]float32 {
	t.Helper()
	var provider func(uintptr) uintptr
	var copyData func(uintptr) uintptr
	purego.RegisterLibFunc(&provider, cgLib, "CGImageGetDataProvider")
	purego.RegisterLibFunc(&copyData, cgLib, "CGDataProviderCopyData")
	encodeOnce.Do(loadEncode)
	data := copyData(provider(img))
	if data == 0 || cfDataGetLength(data) < 8 {
		t.Fatal("no pixels")
	}
	defer Release(data)
	b := unsafe.Slice(cfDataGetBytePtr(data), 8)
	var px [4]float32
	for i := range px {
		px[i] = halfToFloat(binary.LittleEndian.Uint16(b[i*2:]))
	}
	return px
}

func halfToFloat(h uint16) float32 {
	sign, exp, frac := uint32(h>>15), uint32(h>>10)&0x1f, uint32(h)&0x3ff
	switch {
	case exp == 0:
		v := float32(frac) / 1024 * float32(math.Pow(2, -14))
		if sign != 0 {
			return -v
		}
		return v
	case exp == 0x1f:
		return float32(math.Inf(1))
	}
	return math.Float32frombits(sign<<31 | (exp+112)<<23 | frac<<13)
}

// iOS and tvOS decode into extended sRGB on a wide-gamut screen: sRGB and
// gray images stay as they are, and a Display P3 one becomes half floats
// that keep its colors outside sRGB.
func TestTouchScreenSpaceKeepsWideColors(t *testing.T) {
	ensureHDRColorSpaces()
	ensureAtlas()
	if cgDisplayP3 == 0 || cgExtendedSRGB == 0 {
		t.Skip("no Display P3 or extended sRGB color space")
	}
	if got := TouchScreenSpace(true); got != cgExtendedSRGB {
		t.Fatalf("TouchScreenSpace(true) = %x, want extended sRGB", got)
	}
	if got := TouchScreenSpace(false); got != srgb {
		t.Fatalf("TouchScreenSpace(false) = %x, want sRGB", got)
	}
	spaceOnce.Do(func() { purego.RegisterLibFunc(&cgImageGetBitsPerComponent, cgLib, "CGImageGetBitsPerComponent") })
	red := []byte{255, 0, 0, 255, 255, 0, 0, 255, 255, 0, 0, 255, 255, 0, 0, 255}

	img := rgbaImageWithSpace(red, 2, 2, srgb)
	if kept := inSpace(img, TouchScreenSpace(true)); kept != img {
		Release(kept)
		t.Fatal("an sRGB image was redrawn for extended sRGB")
	}
	Release(img)

	gray := cgColorSpaceCreateWithName(constant(cgLib, "kCGColorSpaceGenericGrayGamma2_2"))
	defer Release(gray)
	ctx := cgBitmapContextCreate(0, 2, 2, 8, 0, gray, 0)
	img = cgBitmapContextCreateImage(ctx)
	Release(ctx)
	if kept := inSpace(img, TouchScreenSpace(true)); kept != img {
		Release(kept)
		t.Fatal("a gray image was redrawn for extended sRGB")
	}
	Release(img)

	wide := inSpace(rgbaImageWithSpace(red, 2, 2, cgDisplayP3), TouchScreenSpace(true))
	defer Release(wide)
	if !cfEqual(cgImageGetColorSpace(wide), cgExtendedSRGB) || cgImageGetBitsPerComponent(wide) != 16 {
		t.Fatalf("Display P3 red: space equal = %v, bits = %d, want extended sRGB half floats",
			cfEqual(cgImageGetColorSpace(wide), cgExtendedSRGB), cgImageGetBitsPerComponent(wide))
	}
	// Display P3's red lies outside sRGB: about (1.09, -0.23, -0.15).
	if px := halfPixel(t, wide); px[0] < 1.05 || px[1] > -0.15 || px[2] > -0.1 || px[3] != 1 {
		t.Fatalf("Display P3 red in extended sRGB = %v, want about (1.09, -0.23, -0.15, 1)", px)
	}

	narrow := inSpace(rgbaImageWithSpace(red, 2, 2, cgDisplayP3), TouchScreenSpace(false))
	defer Release(narrow)
	if !cfEqual(cgImageGetColorSpace(narrow), srgb) || cgImageGetBitsPerComponent(narrow) != 8 {
		t.Fatal("Display P3 red was not redrawn into 8-bit sRGB for an sRGB screen")
	}
}
