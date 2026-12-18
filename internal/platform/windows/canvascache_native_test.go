//go:build windows

package windows

import (
	"image"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/canvastest"
)

// TestStaticCanvasListsSharedAcrossViews draws one static drawing in two
// views and again in a remounted one: vector, mixing into an offscreen
// bitmap, and below the screen's density, each is recorded once for the
// window and draws what a view of its own draws.
func TestStaticCanvasListsSharedAcrossViews(t *testing.T) {
	g, err := devices()
	if err != nil {
		t.Skip(err)
	}
	const size = 24
	vector := driver.NewDrawing(nil)
	vector.SetFillColor(driver.RGB(0x336699)).FillRect(2, 2, 20, 20)
	mixed := driver.NewDrawing(nil)
	mixed.SetFillColor(driver.RGB(0x336699)).FillRect(0, 0, size, size).Clear(6, 6, 12, 12)
	low := canvastest.Resolution(nil, driver.ImageSamplingNearest)
	for _, tc := range []struct {
		name string
		d    *driver.Drawing
		size int
		kept func(c *canvasCache) *comObject
	}{
		{"vector", vector, size, func(c *canvasCache) *comObject { return c.head }},
		{"mixed", mixed, size, func(c *canvasCache) *comObject { return c.head }},
		{"low", low, canvastest.ResolutionSize, func(c *canvasCache) *comObject { return c.low }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := &window{scale: canvastest.Scale, animator: driver.NewAnimator(nil)}
			defer w.canvasLists.Clear()
			n := float32(tc.size)
			own := drawImage(t, g, tc.size, tc.size, func(p *painter) {
				p.playCanvas(&view{drawing: tc.d}, tc.d.Ops, n, n)
			}, w)
			v1, v2 := &view{id: 1, drawing: tc.d}, &view{id: 2, drawing: tc.d}
			first := drawImage(t, g, tc.size, tc.size, func(p *painter) { p.canvas(v1, n, n) }, w)
			second := drawImage(t, g, tc.size, tc.size, func(p *painter) { p.canvas(v2, n, n) }, w)
			k1, k2 := tc.kept(&v1.canvasCache), tc.kept(&v2.canvasCache)
			if k1 == nil || k1 != k2 {
				t.Fatalf("views keep %p and %p, want one shared recording", k1, k2)
			}
			if got := w.canvasLists.Len(); got != 1 {
				t.Fatalf("the window keeps %d recordings, want 1", got)
			}
			if tc.name != "low" {
				for name, img := range map[string]*image.RGBA{"first": first, "second": second} {
					if n, at := canvastest.Differ(own, img); n > 0 {
						t.Errorf("%s view: %d pixels differ from a play of its own, the first at %v", name, n, at)
					}
				}
			}
			v1.canvasCache.release()
			v2.canvasCache.release()
			v3 := &view{id: 3, drawing: tc.d}
			drawImage(t, g, tc.size, tc.size, func(p *painter) { p.canvas(v3, n, n) }, w)
			if got := tc.kept(&v3.canvasCache); got != k1 {
				t.Errorf("a remounted view keeps %p, want the shared %p", got, k1)
			}
			v3.canvasCache.release()
		})
	}
}

// TestCanvasListsShareOnlyStaticDrawings keeps the recordings of pooled
// drawings and drawings with bound arguments per view, and lets the shared
// ones go with the device that made them.
func TestCanvasListsShareOnlyStaticDrawings(t *testing.T) {
	g, err := devices()
	if err != nil {
		t.Skip(err)
	}
	w := &window{scale: canvastest.Scale, animator: driver.NewAnimator(nil)}
	defer w.canvasLists.Clear()
	defer w.closeCanvasImages()
	draw := func(d *driver.Drawing) {
		v := &view{id: 1, drawing: d}
		w.animator.BindCanvas(v.id, d.Slots)
		drawImage(t, g, 24, 24, func(p *painter) { p.canvas(v, 24, 24) }, w)
		v.canvasCache.release()
	}
	pooled := driver.NewPooledDrawing(nil, nil)
	pooled.SetFillColor(driver.RGB(0x112233)).FillRect(0, 0, 24, 24)
	pooled.Retain()
	draw(pooled)
	pooled.Release()
	bound := driver.NewDrawing(nil)
	w.animator.Apply([]driver.AnimationOp{{Kind: driver.AnimCreateValue, Node: 7, Value: 12}})
	bound.SetFillColor(driver.RGB(0x112233)).FillRect(0, 0, 24, 24)
	bound.Slots = append(bound.Slots, driver.DrawSlot{Op: len(bound.Ops) - 1, Arg: driver.ArgW, Node: 7})
	draw(bound)
	if got := w.canvasLists.Len(); got != 0 {
		t.Fatalf("the window keeps %d recordings of drawings that change, want none", got)
	}

	static := driver.NewDrawing(nil)
	static.SetFillColor(driver.RGB(0x112233)).FillRect(0, 0, 24, 24)
	draw(static)
	if got := w.canvasLists.Len(); got != 1 {
		t.Fatalf("the window keeps %d recordings, want 1", got)
	}
	gfxGeneration++
	defer func() { gfxGeneration-- }()
	if o := w.sharedCanvas(w.canvasListKey(&view{drawing: static}, 24, 24, canvastest.Scale, false)); o != nil {
		o.release()
		t.Fatal("a recording outlived the device that made it")
	}
	if got := w.canvasLists.Len(); got != 0 {
		t.Fatalf("the window keeps %d recordings of a lost device, want none", got)
	}
}
