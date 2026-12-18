//go:build darwin

package apple

import (
	"math"
	"sync"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// A shareable static drawing (driver.Drawing.Shareable) of at least
// MinStaticCanvasOps ops that a second content layer shows, or one that
// shows it again after a remount, at the same pixels is rasterized once
// into a CanvasLayer the process keeps (canvasRasters), which the content
// layers showing it draw rather than play the drawing. Memory trims let
// them go (TrimCanvasRasters).

// canvasRasterKey names a static drawing's raster: pw × ph pixels at
// scale pixels per point.
type canvasRasterKey struct {
	drawing *driver.Drawing
	pw, ph  int
	scale   float64
}

var (
	canvasRastersMu sync.Mutex
	canvasRasters   = driver.NewRasterCache[canvasRasterKey]((*CanvasLayer).Release)
)

// sharedCanvas draws d, w × h points at scale pixels each, from the raster
// the process keeps of it into ctx, making the raster the second time it
// is asked for, and reports whether it did.
func sharedCanvas(ctx uintptr, d *driver.Drawing, ops []driver.DrawOp, w, h, scale float64, host CanvasHost) bool {
	if len(ops) < MinStaticCanvasOps || !d.Shareable() || d.Shaded() {
		return false
	}
	pw, ph := int(math.Ceil(w*scale)), int(math.Ceil(h*scale))
	if pw <= 0 || ph <= 0 || pw*ph > driver.MaxCachedRasterEntry {
		return false
	}
	key := canvasRasterKey{drawing: d, pw: pw, ph: ph, scale: scale}
	canvasRastersMu.Lock()
	defer canvasRastersMu.Unlock()
	l, ok := canvasRasters.Get(key)
	if !ok {
		if !canvasRasters.Seen(key) {
			return false
		}
		if l = NewCanvasLayer(ctx, d, ops, driver.CanvasSplit{At: len(ops)}, w, h, scale, host); l == nil {
			return false
		}
		canvasRasters.Put(key, l, pw*ph)
	}
	l.Draw(ctx, w, h)
	return true
}

// TrimCanvasRasters lets the static drawings' rasters go.
func TrimCanvasRasters() {
	canvasRastersMu.Lock()
	canvasRasters.Clear()
	canvasRastersMu.Unlock()
}
