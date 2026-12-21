//go:build darwin

package apple

import (
	"image"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
	"github.com/nsgo-dev/nsgo/internal/platform/canvastest"
)

// staticDrawing records a drawing of at least MinStaticCanvasOps ops.
func staticDrawing(d *driver.Drawing) *driver.Drawing {
	for i := range MinStaticCanvasOps {
		x := float32(i % 12 * 4)
		y := float32(i / 12 * 4)
		d.SetFillColor(driver.Color(0x204080ff+uint32(i)<<8)).FillRect(x, y, 3, 3)
	}
	return d
}

// paintCanvas paints d through c into a bitmap of w × h points.
func paintCanvas(c *CanvasPaint, d *driver.Drawing, w, h int) *image.RGBA {
	ctx, img := bitmap(w, h)
	defer Release(ctx)
	DrawTopDown(ctx, float64(h), true, func(baseUp bool) {
		host := CanvasHost{Ratio: canvastest.Scale, BaseUp: baseUp}
		c.Paint(ctx, 0, d, d.Ops, float64(w), float64(h), canvastest.Scale, host)
	})
	return img
}

// TestStaticCanvasRasterSharedAcrossViews paints one static drawing in a
// content layer, a second and a remounted third: the second keeps a raster
// for the process, which the third draws rather than playing the drawing,
// and each shows what a play shows.
func TestStaticCanvasRasterSharedAcrossViews(t *testing.T) {
	TrimCanvasRasters()
	defer TrimCanvasRasters()
	const w, h = 48, 48
	d := staticDrawing(driver.NewDrawing(TextEngine{}))
	ctx, want := bitmap(w, h)
	DrawTopDown(ctx, h, true, func(baseUp bool) {
		Play(ctx, d, d.Ops, CanvasHost{Ratio: canvastest.Scale, BaseUp: baseUp})
	})
	Release(ctx)
	paint := func() *image.RGBA {
		var c CanvasPaint
		c.Set(d)
		defer c.Set(nil)
		return paintCanvas(&c, d, w, h)
	}
	for i, wantKept := range []int{0, 1} {
		got := paint()
		if n := canvasRasters.Len(); n != wantKept {
			t.Fatalf("after %d views the process keeps %d rasters, want %d", i+1, n, wantKept)
		}
		if n, at := canvastest.Differ(want, got); n > 0 {
			t.Errorf("view %d: %d pixels differ from a play, the first at %v", i+1, n, at)
		}
	}
	// Marked, the kept raster tells a draw of it from a play.
	l, ok := canvasRasters.Get(canvasRasterKey{drawing: d, pw: w * canvastest.Scale, ph: h * canvastest.Scale, scale: canvastest.Scale})
	if !ok {
		t.Fatal("no raster kept")
	}
	lc := ffi.CGLayerGetContext(l.ref)
	magenta := CGColor(0xff00ffff)
	ffi.CGContextSetFillColorWithColor(lc, magenta)
	Release(magenta)
	ffi.CGContextFillRect(lc, Rect(0, 0, w*canvastest.Scale, h*canvastest.Scale))
	if c := paint().RGBAAt(w, h); c.R != 0xff || c.G != 0 || c.B != 0xff {
		t.Errorf("a remounted view played the drawing: its middle is %v", c)
	}

	TrimCanvasRasters()
	if n := canvasRasters.Len(); n != 0 {
		t.Errorf("a trim left %d rasters", n)
	}
}

// TestCanvasRastersKeepOnlyStaticDrawings paints drawings no raster is
// kept for in two content layers each: a short one, which plays faster
// than a layer draws, a pooled one and one with a bound argument.
func TestCanvasRastersKeepOnlyStaticDrawings(t *testing.T) {
	TrimCanvasRasters()
	defer TrimCanvasRasters()
	short := driver.NewDrawing(TextEngine{})
	short.SetFillColor(driver.RGB(0x336699)).FillRect(0, 0, 20, 20)
	pooled := staticDrawing(driver.NewPooledDrawing(TextEngine{}, nil))
	pooled.Retain()
	defer pooled.Release()
	bound := staticDrawing(driver.NewDrawing(TextEngine{}))
	bound.Slots = append(bound.Slots, driver.DrawSlot{Op: len(bound.Ops) - 1, Arg: driver.ArgW, Node: 9})
	for _, d := range []*driver.Drawing{short, pooled, bound} {
		for range 2 {
			var c CanvasPaint
			c.Set(d)
			paintCanvas(&c, d, 48, 48)
			c.Set(nil)
		}
	}
	if n := canvasRasters.Len(); n != 0 {
		t.Errorf("drawings that change or play fast keep %d rasters, want none", n)
	}
}
