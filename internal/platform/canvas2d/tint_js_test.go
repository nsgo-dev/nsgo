//go:build js && wasm

package canvas2d

import (
	"syscall/js"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// tintRig counts what tinting asks of the page: the scratch canvases it makes and the pixels it reads back, and records the image each draw into the main context takes.
type tintRig struct {
	img, ctx  js.Value
	made      []js.Value
	readbacks *int
}

func newTintRig(t *testing.T, w, h int) *tintRig {
	t.Helper()
	ClearTints()
	t.Cleanup(ClearTints)
	img := js.Global().Get("Object").New()
	img.Set("width", w)
	img.Set("height", h)
	ctx := js.Global().Get("Function").New(`
		const drawn = [];
		return { drawn, drawImage(img) { drawn.push(img) } };
	`).Invoke()
	return &tintRig{img: img, ctx: ctx, readbacks: new(int)}
}

// player returns a new player into the rig's context, as a canvas gets at every paint.
func (r *tintRig) player(d *driver.Drawing) *Player {
	p := NewPlayer(r.ctx, 1, 100)
	p.Drawing = d
	p.Image = func(driver.ImageSource, bool) (js.Value, float64, bool) { return r.img, 1, true }
	p.NewCanvas = func(w, h int) js.Value {
		readbacks := r.readbacks
		read := js.FuncOf(func(js.Value, []js.Value) any {
			*readbacks++
			return map[string]any{"data": js.Global().Get("Uint8ClampedArray").New(w * h * 4)}
		})
		canvas := js.Global().Get("Function").New("w", "h", "read", `
			const ctx = { drawImage() {}, getImageData: read, putImageData() {} };
			return { width: w, height: h, getContext() { return ctx } };
		`).Invoke(w, h, read)
		r.made = append(r.made, canvas)
		return canvas
	}
	return p
}

// drawn returns the images the main context drew since the last call.
func (r *tintRig) drawn() []js.Value {
	d := r.ctx.Get("drawn")
	out := make([]js.Value, d.Length())
	for i := range out {
		out[i] = d.Index(i)
	}
	d.Set("length", 0)
	return out
}

// tintedDraws draws source rectangles of src's image in each of colors.
func tintedDraws(src driver.ImageSource, colors ...driver.Color) *driver.Drawing {
	d := &driver.Drawing{Images: []driver.ImageSource{src}}
	for _, c := range colors {
		d.Ops = append(d.Ops, driver.DrawOp{
			Kind: driver.DrawImage, ImageIndex: 1, Tinted: true, Color: c,
			X1: 2, Y1: 2, X2: 4, Y2: 4, W: 4, H: 4,
		})
	}
	return d
}

func TestTintsLastAcrossPlays(t *testing.T) {
	r := newTintRig(t, 16, 32)
	flash, poison := driver.Color(0xffffffff-0x10), driver.Color(0x40ff40ff)
	d := tintedDraws(driver.ImageSource{URI: "sheet.png"}, flash, poison, flash)
	for frame := range 3 {
		p := r.player(d)
		for i := range d.Ops {
			p.Play(&d.Ops[i])
		}
		if len(r.made) != 2 || *r.readbacks != 2 {
			t.Fatalf("frame %d: %d scratch canvases and %d readbacks in all, want 2 and 2", frame, len(r.made), *r.readbacks)
		}
		drawn := r.drawn()
		if len(drawn) != 3 || !drawn[0].Equal(r.made[0]) || !drawn[1].Equal(r.made[1]) || !drawn[2].Equal(r.made[0]) {
			t.Fatalf("frame %d did not draw each tint's copy", frame)
		}
	}
}

func TestOffscreenTintsLastOnePlay(t *testing.T) {
	r := newTintRig(t, 8, 8)
	d := tintedDraws(driver.ImageSource{Offscreen: &driver.OffscreenCanvas{ID: 1, Version: 1}}, 0xff0000ff, 0xff0000ff)
	for frame := range 2 {
		p := r.player(d)
		for i := range d.Ops {
			p.Play(&d.Ops[i])
		}
		if want := frame + 1; len(r.made) != want {
			t.Fatalf("frame %d: %d scratch canvases in all, want %d", frame, len(r.made), want)
		}
	}
}

func TestReleaseTintsFreesTheCopies(t *testing.T) {
	r := newTintRig(t, 8, 8)
	d := tintedDraws(driver.ImageSource{URI: "sheet.png"}, 0xff0000ff, 0x00ff00ff)
	play := func() {
		p := r.player(d)
		for i := range d.Ops {
			p.Play(&d.Ops[i])
		}
	}
	play()
	other := js.Global().Get("Object").New()
	tints.put(other, js.Global().Get("Object").New(), 8, 8, 0xff0000ff, driver.ImageColorSpaceSRGB)
	ReleaseTints(r.img)
	for i, c := range r.made {
		if c.Get("width").Int() != 0 || c.Get("height").Int() != 0 {
			t.Errorf("copy %d keeps its pixels after its image was released", i)
		}
	}
	if len(tints.copies) != 1 || !tints.copies[0].source.Equal(other) || tints.pixels != 64 {
		t.Errorf("after the release the cache holds %d copies of %d pixels, want only the other image's", len(tints.copies), tints.pixels)
	}
	play()
	if len(r.made) != 4 {
		t.Errorf("%d scratch canvases after the release, want the 2 tints made again", len(r.made))
	}
	ClearTints()
	if len(tints.copies) != 0 || tints.pixels != 0 {
		t.Errorf("ClearTints left %d copies of %d pixels", len(tints.copies), tints.pixels)
	}
}

func TestTintCacheBounds(t *testing.T) {
	var c tintCache
	newObject := func() js.Value { return js.Global().Get("Object").New() }
	src := newObject()
	// Five 2048x1024 tints are 10M pixels: the oldest goes, unless it was drawn since.
	for i := range 5 {
		c.put(src, newObject(), 2048, 1024, driver.Color(i), driver.ImageColorSpaceSRGB)
		if i == 3 {
			c.get(src, 2048, 1024, 0, driver.ImageColorSpaceSRGB)
		}
	}
	if c.pixels > maxTintPixels || len(c.copies) != 4 {
		t.Fatalf("cache keeps %d copies of %d pixels, want 4 within %d", len(c.copies), c.pixels, maxTintPixels)
	}
	if c.get(src, 2048, 1024, 1, driver.ImageColorSpaceSRGB).Truthy() || !c.get(src, 2048, 1024, 0, driver.ImageColorSpaceSRGB).Truthy() {
		t.Error("the cache let the recently drawn tint go rather than the least recently used one")
	}
	// A copy past the whole budget stays, alone, for the draws that follow it.
	c.put(src, newObject(), 4096, 4096, 9, driver.ImageColorSpaceSRGB)
	if len(c.copies) != 1 || !c.get(src, 4096, 4096, 9, driver.ImageColorSpaceSRGB).Truthy() {
		t.Errorf("cache keeps %d copies after one past the budget, want it alone", len(c.copies))
	}
	for i := range maxTints + 1 {
		c.put(newObject(), newObject(), 1, 1, driver.Color(i), driver.ImageColorSpaceSRGB)
	}
	if len(c.copies) != maxTints {
		t.Errorf("cache keeps %d copies, want %d", len(c.copies), maxTints)
	}
	// The color space and the size are part of the key.
	c.put(src, newObject(), 1, 1, 7, driver.ImageColorSpaceSRGB)
	if c.get(src, 1, 1, 7, driver.ImageColorSpaceDisplayP3).Truthy() || c.get(src, 2, 1, 7, driver.ImageColorSpaceSRGB).Truthy() {
		t.Error("a copy answered for another color space or size")
	}
}
