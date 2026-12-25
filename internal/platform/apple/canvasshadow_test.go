//go:build darwin

package apple

import (
	"image"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/canvastest"
)

// TestShadowsKeepTheirSizeInEveryContext casts shadows in each kind of
// context a canvas plays in. Core Graphics measures them in the context's
// base space: points in a content layer, pixels in a bitmap or a CGLayer.
func TestShadowsKeepTheirSizeInEveryContext(t *testing.T) {
	ensureCanvas()
	const w, h, scale = canvastest.ShadowWidth, canvastest.ShadowHeight, canvastest.Scale
	// kept plays d into a CGLayer made for ctx and draws that, as CanvasPaint does.
	kept := func(ctx uintptr, d *driver.Drawing, baseUp bool) {
		l := NewCanvasLayer(ctx, d, d.Ops, driver.CanvasSplit{At: len(d.Ops)}, w, h, scale, CanvasHost{Ratio: scale, BaseUp: baseUp})
		if l == nil {
			t.Fatal("no layer")
		}
		defer l.Release()
		l.Draw(ctx, w, h)
	}
	onWhite := func(img uintptr) *image.RGBA {
		if img == 0 {
			t.Fatal("no image")
		}
		defer Release(img)
		ctx, out := bitmap(w, h)
		defer Release(ctx)
		cgContextDrawImage(ctx, Rect(0, 0, w, h), img)
		return out
	}
	for _, c := range []struct {
		name string
		draw func(d *driver.Drawing) *image.RGBA
	}{
		{"content layer", func(d *driver.Drawing) *image.RGBA { return play(t, "shadow", d, w, h, false) }},
		{"flipped content layer", func(d *driver.Drawing) *image.RGBA { return play(t, "shadow", d, w, h, true) }},
		{"asynchronous content layer", func(d *driver.Drawing) *image.RGBA {
			return playLayer(w, h, false, true, func(ctx uintptr, baseUp bool) {
				Play(ctx, d, d.Ops, CanvasHost{Ratio: scale, BaseUp: baseUp})
			})
		}},
		{"kept layer of a content layer", func(d *driver.Drawing) *image.RGBA {
			return playLayer(w, h, false, false, func(ctx uintptr, baseUp bool) { kept(ctx, d, baseUp) })
		}},
		{"kept layer of a bitmap", func(d *driver.Drawing) *image.RGBA {
			ctx, img := bitmap(w, h)
			defer Release(ctx)
			DrawTopDown(ctx, h, true, func(baseUp bool) { kept(ctx, d, baseUp) })
			return img
		}},
		{"offscreen image", func(d *driver.Drawing) *image.RGBA {
			off := &driver.OffscreenCanvas{ID: 1 << 40, Version: 1, Size: driver.Size{Width: w, Height: h}, Scale: scale, Drawing: d}
			defer ReleaseOffscreen(off.ID)
			img, _, _, _, _ := offscreenImage(driver.ImageSource{Offscreen: off}, CanvasHost{Ratio: scale})
			return onWhite(img)
		}},
		{"rasterized drawing", func(d *driver.Drawing) *image.RGBA { return onWhite(RasterizeDrawing(d, w, h, scale)) }},
	} {
		for _, s := range canvastest.Shadows(TextEngine{}) {
			for _, f := range canvastest.CheckShadow(c.draw(s.Drawing), s, scale) {
				t.Errorf("%s, %s: %s", c.name, s.Name, f)
			}
		}
	}
}

// TestTextShadowsAreInPoints casts a text's shadow in a content layer, the
// only context texts draw their shadows in.
func TestTextShadowsAreInPoints(t *testing.T) {
	const w, h, scale = 240, 120, canvastest.Scale
	st := driver.TextStyle{Font: driver.Font{Size: 40, Weight: driver.FontWeightBold}, Color: driver.RGB(0xff0000), Align: driver.TextAlignStart}
	p := TextEngine{}.Prepare(&driver.AttributedText{Text: "HH", Style: st,
		Shadow: driver.TextShadow{Offset: driver.Point{X: 100, Y: 20}, Color: driver.RGB(0x0000ff)}})
	defer p.Release()
	l := p.Layout(driver.Size{Width: w, Height: h}).(*Layout)
	for _, flipped := range []bool{false, true} {
		img := playLayer(w, h, flipped, false, func(ctx uintptr, baseUp bool) { l.Draw(ctx, h, Rect(0, 0, w, h), baseUp) })
		var text, shadow image.Rectangle
		for y := range img.Rect.Dy() {
			for x := range img.Rect.Dx() {
				at := image.Rect(x, y, x+1, y+1)
				switch p := img.RGBAAt(x, y); {
				case p.R > 200 && p.G < 60 && p.B < 60:
					text = text.Union(at)
				case p.R < 60 && p.G < 60 && p.B > 200:
					shadow = shadow.Union(at)
				}
			}
		}
		if want := text.Add(image.Pt(100*scale, 20*scale)); text.Empty() || shadow != want {
			t.Errorf("flipped %v: the shadow of %v covers %v, want %v", flipped, text, shadow, want)
		}
	}
}
