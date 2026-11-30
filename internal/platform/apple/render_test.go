//go:build darwin

package apple

import (
	"context"
	"image"
	"image/color"
	"testing"

	"github.com/ebitengine/purego"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// tintAtlasDrawing draws one white image with tints A, B, A, B, then as an atlas sprite, so the render caches tints and an atlas crop.
func tintAtlasDrawing(px *image.RGBA, size driver.Size) *driver.Drawing {
	src := driver.ImageSource{Pixels: px, Size: size}
	d := driver.NewDrawing(nil)
	for i, c := range []driver.Color{driver.RGB(0xff0000), driver.RGB(0x00ff00), driver.RGB(0xff0000), driver.RGB(0x00ff00)} {
		d.DrawTintedImageIn(src, c, float32(i*8), 0, 8, 8)
	}
	d.DrawAtlas(src, []driver.Bounds{{Size: driver.Size{Width: 2, Height: 2}}}, []driver.RSXform{{SCos: 1, TX: 32, TY: 0}}, []float32{1})
	return d
}

func whitePixels() *image.RGBA {
	px := image.NewRGBA(image.Rect(0, 0, 8, 8))
	for i := range px.Pix {
		px.Pix[i] = 0xff
	}
	return px
}

// RenderDrawing draws an image with alternating tints correctly and gives back every atlas crop it cached (#2807).
func TestRenderDrawingAlternatingTintsAndCrops(t *testing.T) {
	prev := disableAtlasFast
	disableAtlasFast = true
	defer func() { disableAtlasFast = prev }()
	want := []color.RGBA{{255, 0, 0, 255}, {0, 255, 0, 255}, {255, 0, 0, 255}, {0, 255, 0, 255}}
	for _, size := range []driver.Size{{}, {Width: 4, Height: 4}} {
		before := atlasCropPixels.Load()
		got, err := RenderDrawing(tintAtlasDrawing(whitePixels(), size), driver.Size{Width: 40, Height: 8}, 1)
		if err != nil {
			t.Fatalf("size %v: %v", size, err)
		}
		for i, w := range want {
			if px := got.RGBAAt(i*8+4, 4); px != w {
				t.Errorf("size %v: draw %d pixel = %v, want %v", size, i, px, w)
			}
		}
		if px := got.RGBAAt(33, 1); px != (color.RGBA{255, 255, 255, 255}) {
			t.Errorf("size %v: atlas pixel = %v, want white", size, px)
		}
		if after := atlasCropPixels.Load(); after != before {
			t.Errorf("size %v: atlas crop pixels = %d after the render, want %d", size, after, before)
		}
	}
}

// A render's cleanup gives back each tint and atlas crop its images cached, once (#2807).
func TestDrawingRendererReleasesTintsAndCrops(t *testing.T) {
	var retainCount func(uintptr) int
	purego.RegisterLibFunc(&retainCount, load("/System/Library/Frameworks/CoreFoundation.framework/CoreFoundation"), "CFGetRetainCount")
	prev := disableAtlasFast
	disableAtlasFast = true
	defer func() { disableAtlasFast = prev }()
	before := atlasCropPixels.Load()
	r := &drawingRenderer{ctx: context.Background(), images: map[renderImageKey]*loadedImage{}, visiting: map[*driver.OffscreenCanvas]bool{}}
	px := whitePixels()
	for _, size := range []driver.Size{{}, {Width: 4, Height: 4}} {
		bitmap, _, _, err := r.bitmap(tintAtlasDrawing(px, size), driver.Size{Width: 40, Height: 8}, 1)
		if err != nil {
			t.Fatal(err)
		}
		Release(bitmap)
	}
	if len(r.images) != 2 {
		t.Fatalf("images = %d, want one per size", len(r.images))
	}
	var held []uintptr
	for key, img := range r.images {
		if len(img.tints) != 2 || len(img.atlasCrops) != 1 {
			t.Errorf("size %v: tints = %d, crops = %d, want 2 and 1", key.size, len(img.tints), len(img.atlasCrops))
		}
		for _, tint := range img.tints {
			held = append(held, Retain(tint.image))
		}
		for _, crop := range img.atlasCrops {
			held = append(held, Retain(crop))
		}
	}
	r.release()
	for _, ref := range held {
		if n := retainCount(ref); n != 1 {
			t.Errorf("retain count after release = %d, want 1", n)
		}
		Release(ref)
	}
	if after := atlasCropPixels.Load(); after != before {
		t.Errorf("atlas crop pixels = %d after release, want %d", after, before)
	}
}

// An image keeps its last few tints, so alternating colors reuse them, and drops the least recently drawn beyond that.
func TestLoadedImageTintCache(t *testing.T) {
	px := image.NewRGBA(image.Rect(0, 0, 2, 2))
	img := &loadedImage{image: rgbaImage(px.Pix, 2, 2)}
	defer img.release()
	red, green := driver.RGB(0xff0000), driver.RGB(0x00ff00)
	a, b := img.tinted(red), img.tinted(green)
	if a == 0 || b == 0 || a == b {
		t.Fatalf("tints = %#x, %#x", a, b)
	}
	if img.tinted(red) != a || img.tinted(green) != b {
		t.Fatal("alternating tints made new images")
	}
	for i := range maxImageTints {
		img.tinted(driver.RGB(uint32(i + 1)))
	}
	if len(img.tints) != maxImageTints {
		t.Fatalf("tints kept = %d, want %d", len(img.tints), maxImageTints)
	}
	for _, tint := range img.tints {
		if tint.color == red || tint.color == green {
			t.Fatalf("tint %v kept past %d newer ones", tint.color, maxImageTints)
		}
	}
}
