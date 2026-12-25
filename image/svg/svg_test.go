package svg_test

import (
	"bytes"
	"compress/gzip"
	"image"
	"image/color"
	"image/png"
	"math"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/image/svg"
)

const icon = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 8 8">
	<title>Fold</title>
	<style>.fold { fill: currentColor; color: #e0a020 }</style>
	<rect width="8" height="8" fill="#204060"/>
	<use class="fold" href="#corner"/>
	<defs><path id="corner" d="M0 0L8 8H0Z"/></defs>
</svg>`

func TestRasterizeIconGolden(t *testing.T) {
	// A three-color golden at every scale: the diagonal crosses exactly
	// half of each pixel it touches. Compare all pixels, not PNG encodings.
	check := func(w, h int) {
		t.Helper()
		img, err := svg.Rasterize([]byte(icon), w, h)
		if err != nil {
			t.Fatalf("%dx%d: %v", w, h, err)
		}
		if img.Bounds() != image.Rect(0, 0, w, h) {
			t.Fatalf("%dx%d: bounds = %v", w, h, img.Bounds())
		}
		left := (w - h) / 2
		for y := range h {
			for x := range w {
				var want color.RGBA
				switch {
				case x < left || x >= left+h: // Transparent letterbox.
				case x-left < y:
					want = color.RGBA{0xe0, 0xa0, 0x20, 255}
				case x-left == y:
					want = color.RGBA{0x80, 0x70, 0x40, 255}
				default:
					want = color.RGBA{0x20, 0x40, 0x60, 255}
				}
				if got := img.RGBAAt(x, y); got != want {
					t.Fatalf("%dx%d at (%d,%d): got %v, want %v", w, h, x, y, got, want)
				}
			}
		}
	}
	for _, size := range []int{
		// Windows and smaller macOS icons.
		16, 20, 24, 32, 40, 48, 64, 256,
		// MSIX logos at 100%, 125%, 150%, 200% and 400%.
		44, 55, 66, 88, 176, 50, 63, 75, 100, 200, 150, 188, 225, 300, 600,
		// Web touch icon, Android launcher and adaptive layers.
		180, 192, 432,
		// macOS, Linux, web, iOS and watchOS.
		128, 512, 1024,
	} {
		check(size, size)
	}
	// tvOS icons and App Store artwork.
	check(400, 240)
	check(800, 480)
	check(1280, 768)
}

func TestRasterizeIconPNG(t *testing.T) {
	img, err := svg.Rasterize([]byte(icon), 1024, 1024)
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	decoded, err := png.Decode(&buf)
	if err != nil {
		t.Fatal(err)
	}
	if decoded.Bounds() != img.Bounds() || decoded.At(10, 900) != img.RGBAAt(10, 900) {
		t.Fatalf("decoded icon: bounds %v, corner %v", decoded.Bounds(), decoded.At(10, 900))
	}
}

func TestRasterizeCompressedGradient(t *testing.T) {
	var buf bytes.Buffer
	z := gzip.NewWriter(&buf)
	_, err := z.Write([]byte(`<svg viewBox="0 0 4 4" preserveAspectRatio="none">
		<linearGradient id="g"><stop stop-color="red"/><stop offset="1" stop-color="blue"/></linearGradient>
		<clipPath id="c"><rect width="4" height="2"/></clipPath>
		<g clip-path="url(#c)"><rect width="4" height="4" style="fill:url(#g); opacity:0.5"/></g>
	</svg>`))
	if err != nil {
		t.Fatal(err)
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	img, err := svg.Rasterize(buf.Bytes(), 32, 8)
	if err != nil {
		t.Fatal(err)
	}
	left, right := img.RGBAAt(0, 0), img.RGBAAt(31, 0)
	if left.A != 128 || left.R < 120 || left.R > left.A || right.B < 120 || right.B > right.A || img.RGBAAt(0, 4).A != 0 {
		t.Fatalf("premultiplied gradient: left %v, right %v, clipped %v", left, right, img.RGBAAt(0, 4))
	}
}

func TestRasterizeRejectsUnsupportedFeatures(t *testing.T) {
	for _, tc := range []struct{ body, feature string }{
		{`<text>logo</text>`, "text"},
		{`<image href="logo.png"/>`, "image"},
		{`<filter id="blur"/>`, "filter"},
		{`<mask id="cutout"/>`, "mask"},
		{`<pattern/>`, "pattern"},
		{`<animate/>`, "animate"},
		{`<unknown/>`, "unknown"},
		{`<g filter="url(#blur)"/>`, "filter"},
		{`<g style="mask:url(#a)"/>`, "mask"},
		{`<style>.dash { stroke-dasharray:1,2 }</style><path class="dash"/>`, "stroke-dasharray"},
		{`<style>g > path {fill:red}</style>`, "selector"},
		{`<style>/* unterminated</style>`, "comment"},
		{`<style>.a { fill: red</style>`, "CSS rule"},
		{`<style>.a { fill: red !IMPORTANT }</style>`, "!important"},
		{`<path style="fill:red !IMPORTANT"/>`, "style"},
		{`<path fill="var(--brand)"/>`, "var("},
		{`<clipPath clipPathUnits="objectBoundingBox"/>`, "clipPathUnits"},
		{`<clipPath id="c"><g><rect width="4" height="4"/></g></clipPath>`, "clipPath"},
		{`<defs><g id="g"><rect width="4" height="4"/></g></defs><clipPath id="c"><use href="#g"/></clipPath>`, "clipPath"},
		{`<defs><symbol id="s" transform="scale(2)"><rect width="4" height="4"/></symbol></defs><use href="#s"/>`, "transform"},
		{`<defs><symbol id="s"><rect width="4" height="4"/></symbol></defs><use href="#s" width="4" height="4"/>`, "height"},
		{`<defs><symbol id="s"><rect width="4" height="4"/></symbol></defs><use href="#s" width="4"/>`, "width"},
		{`<use href="other.svg#brand"/>`, "other.svg"},
		{`<path fill="url(#missing)"/>`, "missing"},
		{`<svg viewBox="0 0 10 10"/>`, "nested"},
	} {
		src := `<svg viewBox="0 0 8 8"><circle r="4"/>` + tc.body + `</svg>`
		img, err := svg.Rasterize([]byte(src), 16, 16)
		if img != nil || err == nil || !strings.Contains(err.Error(), tc.feature) {
			t.Errorf("%s: got image=%t, error=%v; want error naming %q", tc.body, img != nil, err, tc.feature)
		}
	}
	if _, err := svg.Rasterize([]byte(`<svg id="root" viewBox="0 0 8 8"><use href="#root"/></svg>`), 16, 16); err == nil {
		t.Errorf("accepted <use> targeting root <svg>")
	}
	if _, err := svg.Rasterize([]byte(`<svg viewBox="0 0 8 8"><path d="M0 4H8" stroke="#000" stroke-dasharray="none" stroke-dashoffset="0px"/></svg>`), 16, 16); err != nil {
		t.Errorf("rejected zero stroke-dashoffset with units: %v", err)
	}
}

func TestRasterizeRejectsInvalidInput(t *testing.T) {
	for _, src := range []string{"", `<svg/>`, `<svg viewBox="0 0 1 1"><g></svg>`, icon + icon, icon + "junk"} {
		if _, err := svg.Rasterize([]byte(src), 16, 16); err == nil {
			t.Errorf("accepted invalid document %q", src)
		}
	}
	for _, tc := range []struct {
		w, h int
		want string
	}{
		{0, 10, "positive"}, {10, -1, "positive"},
		{math.MaxInt, math.MaxInt, "8192"}, {1, 8193, "8192"}, {4097, 4097, "16777216"},
	} {
		if _, err := svg.Rasterize([]byte(icon), tc.w, tc.h); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%dx%d: got %v, want error mentioning %s", tc.w, tc.h, err, tc.want)
		}
	}
}

func TestSVGAssetAttributesCheckedInDeterministicOrder(t *testing.T) {
	for _, tc := range []struct{ name, doc, want string }{
		{
			"style is checked before every other attribute",
			`<svg viewBox="0 0 8 8"><path d="M0 0H4" filter="url(#missing)" style="fill:red !IMPORTANT"/></svg>`,
			`svg: unsupported or invalid style="fill:red !IMPORTANT" on <path>`,
		},
		{
			"remaining attributes are checked in sorted key order",
			`<svg viewBox="0 0 8 8"><defs><symbol id="s"><rect width="4" height="4"/></symbol></defs><use href="#s" width="4" height="4"/></svg>`,
			`svg: unsupported or invalid height="4" on <use>`,
		},
	} {
		// Attributes live in a Go map, so repeat the same input to catch
		// any iteration-order dependence in the first reported error.
		for run := range 50 {
			img, err := svg.Rasterize([]byte(tc.doc), 16, 16)
			if img != nil || err == nil {
				t.Fatalf("%s run %d: got image=%t, error=%v; want error %q", tc.name, run, img != nil, err, tc.want)
			}
			if got := err.Error(); got != tc.want {
				t.Fatalf("%s run %d: got %q, want %q", tc.name, run, got, tc.want)
			}
		}
	}
}
