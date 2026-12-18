//go:build js && wasm

package web

import (
	"math"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// mountDrawing mounts a canvas view id showing d, w × h points, in a
// holder of its own under the surface's root.
func mountDrawing(s *surface, holder, id driver.NodeID, d *driver.Drawing, w, h driver.Points) *view {
	f := driver.Bounds{Size: driver.Size{Width: w, Height: h}}
	s.mount(&driver.MountBatch{Items: []driver.MountItem{
		{Kind: driver.ItemCreate, ID: holder, View: driver.KindView},
		{Kind: driver.ItemCreate, ID: id, View: driver.KindCanvas},
		{Kind: driver.ItemCanvas, ID: id, Drawing: d},
		{Kind: driver.ItemFrame, ID: id, Frame: f},
		{Kind: driver.ItemInsert, ID: id, Parent: holder},
		{Kind: driver.ItemFrame, ID: holder, Frame: f},
		{Kind: driver.ItemInsert, ID: holder, Parent: 1},
	}})
	return s.view(id)
}

// TestStaticCanvasRasterSharedAcrossViews shows one static drawing in a
// canvas, a second and a remounted third: the second keeps its pixels for
// the surface, which the third copies rather than playing the drawing,
// and each shows what the first played.
func TestStaticCanvasRasterSharedAcrossViews(t *testing.T) {
	s, _ := canvasZoomSurface(t)
	d := driver.NewDrawing(nil)
	d.SetFillColor(driver.RGB(0x336699)).BeginPath().Arc(20, 20, 16, 0, 2*math.Pi, false).Fill()
	first := mountDrawing(s, 20, 21, d, 40, 40)
	if got := s.canvasRasters.Len(); got != 0 {
		t.Fatalf("a drawing one canvas shows keeps %d rasters, want none", got)
	}
	second := mountDrawing(s, 22, 23, d, 40, 40)
	if got := s.canvasRasters.Len(); got != 1 {
		t.Fatalf("a drawing two canvases show keeps %d rasters, want 1", got)
	}
	want := canvasPixels(first)
	if n, at := differ(want, canvasPixels(second), 0); n > 0 {
		t.Errorf("the second canvas differs from the first in %d pixels, the first at %v", n, at)
	}
	// Marked, the kept pixels tell a copy from a play.
	key := canvasRasterKey{drawing: d, pw: 80, ph: 80, ratio: 2}
	kept, ok := s.canvasRasters.Get(key)
	if !ok {
		t.Fatalf("no raster kept for %+v", key)
	}
	ctx := kept.Call("getContext", "2d")
	ctx.Set("fillStyle", "#ff00ff")
	ctx.Call("fillRect", 0, 0, 1, 1)
	s.mount(&driver.MountBatch{Items: []driver.MountItem{{Kind: driver.ItemRemove, ID: 22}}})
	third := mountDrawing(s, 24, 25, d, 40, 40)
	got := canvasPixels(third)
	if c := got.RGBAAt(0, 0); c.R != 0xff || c.G != 0 || c.B != 0xff {
		t.Errorf("the remounted canvas played the drawing: its corner is %v", c)
	}
	got.SetRGBA(0, 0, want.RGBAAt(0, 0))
	if n, at := differ(want, got, 0); n > 0 {
		t.Errorf("the remounted canvas differs from the first in %d pixels, the first at %v", n, at)
	}

	s.mount(&driver.MountBatch{Items: []driver.MountItem{{Kind: driver.ItemTrimMemory}}})
	if got := s.canvasRasters.Len(); got != 0 {
		t.Errorf("a memory trim left %d rasters", got)
	}
}

// TestCanvasRastersKeepOnlyStaticDrawings shows drawings that change, a
// pooled one and one with a bound argument, in two canvases each: neither
// is kept.
func TestCanvasRastersKeepOnlyStaticDrawings(t *testing.T) {
	s, _ := canvasZoomSurface(t)
	pooled := driver.NewPooledDrawing(nil, nil)
	pooled.SetFillColor(driver.RGB(0x112233)).FillRect(0, 0, 20, 20)
	s.animator.Apply([]driver.AnimationOp{{Kind: driver.AnimCreateValue, Node: 9, Value: 10}})
	bound := driver.NewDrawing(nil)
	bound.SetFillColor(driver.RGB(0x112233)).FillRect(0, 0, 20, 20)
	bound.Slots = append(bound.Slots, driver.DrawSlot{Op: len(bound.Ops) - 1, Arg: driver.ArgW, Node: 9})
	id := driver.NodeID(30)
	for _, d := range []*driver.Drawing{pooled, bound} {
		for range 2 {
			mountDrawing(s, id, id+1, d, 20, 20)
			id += 2
		}
	}
	if got := s.canvasRasters.Len(); got != 0 {
		t.Errorf("drawings that change keep %d rasters, want none", got)
	}
}
