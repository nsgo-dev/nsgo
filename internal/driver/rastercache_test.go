package driver

import "testing"

func TestRasterCacheBoundsAndReleases(t *testing.T) {
	var released []int
	c := NewRasterCache[int](func(v int) { released = append(released, v) })
	if c.Seen(1) {
		t.Fatal("a key asked about once was seen")
	}
	if !c.Seen(1) {
		t.Fatal("a key asked about twice was not seen")
	}
	if c.Put(1, 10, MaxCachedRasterEntry+1) {
		t.Fatal("a raster larger than an entry was kept")
	}
	for k := range MaxCachedRasters + 1 {
		if !c.Put(k, k*10, 1) {
			t.Fatalf("raster %d was not kept", k)
		}
	}
	if c.Len() != MaxCachedRasters || len(released) != 1 || released[0] != 0 {
		t.Fatalf("past the count: %d kept, released %v; want %d kept and raster 0 released", c.Len(), released, MaxCachedRasters)
	}
	if v, ok := c.Get(1); !ok || v != 10 {
		t.Fatalf("Get(1) = %d, %v", v, ok)
	}
	// Raster 1, just used, outlives those the pixels push out.
	released = nil
	for k := 1000; k < 1004; k++ {
		c.Put(k, k, MaxCachedRasterEntry-1)
	}
	if _, ok := c.Get(1); !ok || len(released) == 0 {
		t.Errorf("released %d rasters past the pixels, the most recently used among them: %v", len(released), !ok)
	}
	if c.Pixels() > MaxCachedRasterPixels {
		t.Errorf("%d pixels kept, past %d", c.Pixels(), MaxCachedRasterPixels)
	}
	c.Put(1003, 7, 1)
	if released[len(released)-1] != 1003 {
		t.Errorf("replacing a raster released %v, want 1003 last", released)
	}
	released = nil
	n := c.Len()
	c.Clear()
	if c.Len() != 0 || c.Pixels() != 0 || len(released) != n {
		t.Errorf("after Clear: %d kept, %d pixels, %d released; want 0, 0, %d", c.Len(), c.Pixels(), len(released), n)
	}
	var nilCache *RasterCache[int, int]
	nilCache.Clear()
	if _, ok := nilCache.Get(1); ok || nilCache.Len() != 0 {
		t.Error("a nil cache keeps something")
	}
}

func TestShareable(t *testing.T) {
	static := NewDrawing(nil).FillRect(0, 0, 1, 1)
	pooled := NewPooledDrawing(nil, nil)
	bound := NewDrawing(nil).FillRect(0, 0, 1, 1)
	bound.Slots = append(bound.Slots, DrawSlot{Node: 1})
	offscreen := NewDrawing(nil)
	offscreen.Images = append(offscreen.Images, ImageSource{Offscreen: &OffscreenCanvas{}})
	for _, tc := range []struct {
		name string
		d    *Drawing
		want bool
	}{{"static", static, true}, {"nil", nil, false}, {"pooled", pooled, false}, {"bound", bound, false}, {"offscreen", offscreen, false}} {
		if got := tc.d.Shareable(); got != tc.want {
			t.Errorf("%s: Shareable() = %v, want %v", tc.name, got, tc.want)
		}
	}
}
