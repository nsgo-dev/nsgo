package driver

import (
	"image"
	"testing"
)

func TestImageSourceColorSpace(t *testing.T) {
	pix := image.NewRGBA(image.Rect(0, 0, 2, 2))
	srgb := ImageSource{Pixels: pix, Version: 1}
	p3 := ImageSource{Pixels: pix, Version: 1, ColorSpace: ImageColorSpaceDisplayP3}
	ext := ImageSource{Pixels: pix, Version: 1, ColorSpace: ImageColorSpaceExtendedLinearSRGB}

	if srgb.ColorSpace != ImageColorSpaceSRGB {
		t.Fatalf("zero ColorSpace = %v, want ImageColorSpaceSRGB", srgb.ColorSpace)
	}
	if srgb.Key() == p3.Key() || p3.Key() == ext.Key() || srgb.Key() == ext.Key() {
		t.Fatalf("cache keys collided across color spaces: srgb=%q p3=%q ext=%q", srgb.Key(), p3.Key(), ext.Key())
	}
	if srgb.Same(p3) {
		t.Fatal("Same() ignored ColorSpace difference")
	}
	if !p3.Same(ImageSource{Pixels: pix, Version: 1, ColorSpace: ImageColorSpaceDisplayP3}) {
		t.Fatal("Same() returned false for identical P3 sources")
	}
	if empty := (ImageSource{ColorSpace: ImageColorSpaceDisplayP3}); empty.Key() != "" {
		t.Fatalf("empty source key = %q, want empty", empty.Key())
	}
}

func TestDrawingSetColorSpaceAndPrecedence(t *testing.T) {
	pix := image.NewRGBA(image.Rect(0, 0, 4, 4))
	srgbSrc := ImageSource{Pixels: pix, Version: 1}
	p3Src := ImageSource{Pixels: pix, Version: 1, ColorSpace: ImageColorSpaceDisplayP3}

	d := NewDrawing(nil)
	d.DrawImage(srgbSrc, 0, 0)                                                 // op 0: sRGB
	d.DrawImage(p3Src, 4, 0)                                                   // op 1: Display P3 from source
	d.Save().SetColorSpace(ImageColorSpaceDisplayP3).DrawImage(srgbSrc, 8, 0)  // op 3: Display P3 from drawing override
	d.Restore().DrawImage(srgbSrc, 12, 0)                                      // op 5: restored to sRGB
	d.SetColorSpace(ImageColorSpaceExtendedLinearSRGB).DrawImage(p3Src, 16, 0) // op 6: ExtendedLinearSRGB override

	var spaces []ImageColorSpace
	for i := range d.Ops {
		if d.Ops[i].Kind == DrawImage {
			spaces = append(spaces, d.ImageColorSpace(&d.Ops[i]))
		}
	}
	want := []ImageColorSpace{
		ImageColorSpaceSRGB,
		ImageColorSpaceDisplayP3,
		ImageColorSpaceDisplayP3,
		ImageColorSpaceSRGB,
		ImageColorSpaceExtendedLinearSRGB,
	}
	if len(spaces) != len(want) {
		t.Fatalf("got %d image ops, want %d", len(spaces), len(want))
	}
	for i := range want {
		if spaces[i] != want[i] {
			t.Errorf("op %d ImageColorSpace = %v, want %v", i, spaces[i], want[i])
		}
	}

	// Reset restores default sRGB color space.
	d.Reset()
	d.DrawImage(srgbSrc, 0, 0)
	if got := d.ImageColorSpace(&d.Ops[0]); got != ImageColorSpaceSRGB {
		t.Fatalf("after Reset, ImageColorSpace = %v, want ImageColorSpaceSRGB", got)
	}
}

// TestOnlyImagesHaveAColorSpace covers the ops that keep something else where an image keeps its color space: taken for one, they gave a browser's whole canvas a wide color space.
func TestOnlyImagesHaveAColorSpace(t *testing.T) {
	d := NewDrawing(nil)
	d.SetLineCap(CapRound).SetLineJoin(JoinRound).SetComposite(CompositeSourceIn).SetTextAlign(TextAlignCenter).FillText("a", 0, 0, Font{Size: 12})
	for i := range d.Ops {
		if d.Ops[i].attr == 0 {
			t.Errorf("op %d of kind %v keeps nothing there", i, d.Ops[i].Kind)
		}
		if got := d.ImageColorSpace(&d.Ops[i]); got != ImageColorSpaceSRGB {
			t.Errorf("op %d of kind %v has the color space %v, want sRGB", i, d.Ops[i].Kind, got)
		}
	}
}
