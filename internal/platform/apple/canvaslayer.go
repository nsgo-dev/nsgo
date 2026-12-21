//go:build darwin

package apple

import (
	"math"
	"sync"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

var canvasLayerOnce sync.Once

func ensureCanvasLayer() {
	canvasLayerOnce.Do(func() {
		ffi.LoadCoreGraphics()
	})
}

// CanvasLayer is what a drawing's static part (driver.CanvasSplit)
// paints, rasterized once into a CGLayer made for the contexts it is
// drawn into, as NSH's macOS Prefix: a frame then draws the layer and
// plays only the painting after it (PlayOver).
type CanvasLayer struct {
	ref uintptr
	// Drawing, Width and Height (in pixels) are what it was made for.
	Drawing       *driver.Drawing
	Width, Height int
}

// NewCanvasLayer rasterizes what ops paint before split.At into a layer
// made for ctx, w × h points at scale pixels each. It reports nil when an
// image the part draws has not loaded yet, which the layer would miss.
func NewCanvasLayer(ctx uintptr, d *driver.Drawing, ops []driver.DrawOp, split driver.CanvasSplit,
	w, h, scale float64, host CanvasHost) *CanvasLayer {
	ensureCanvasLayer()
	ensureCanvas()
	pw, ph := int(math.Ceil(w*scale)), int(math.Ceil(h*scale))
	if pw <= 0 || ph <= 0 || split.At <= 0 {
		return nil
	}
	// The size is in the user space of the context it is made for, not
	// its device's: in pixels.
	ref := ffi.CGLayerCreateWithContext(ctx, float64(pw), float64(ph), 0)
	if ref == 0 {
		return nil
	}
	lc := ffi.CGLayerGetContext(ref)
	if lc == 0 {
		Release(ref)
		return nil
	}
	// Top down, in points; the layer's base space points up.
	ffi.CGContextTranslateCTM(lc, 0, float64(ph))
	ffi.CGContextScaleCTM(lc, scale, -scale)
	host.BaseUp = true
	p := newPlayer(lc, d, ops[:split.At], driver.CanvasSplit{}, host)
	p.run()
	if p.waited {
		Release(ref)
		return nil
	}
	return &CanvasLayer{ref: ref, Drawing: d, Width: pw, Height: ph}
}

// Draw draws the layer over ctx's top-down w × h points.
func (l *CanvasLayer) Draw(ctx uintptr, w, h float64) {
	ffi.CGContextSaveGState(ctx)
	// Layers draw bottom up.
	ffi.CGContextTranslateCTM(ctx, 0, h)
	ffi.CGContextScaleCTM(ctx, 1, -1)
	ffi.CGContextDrawLayerInRect(ctx, Rect(0, 0, w, h), l.ref)
	ffi.CGContextRestoreGState(ctx)
}

// Release lets the layer go; l may be nil.
func (l *CanvasLayer) Release() {
	if l != nil && l.ref != 0 {
		Release(l.ref)
		l.ref = 0
	}
}

// StretchCanvas has Core Animation stretch layer, the content layer of a
// canvas playing d, as d's Upscale says: smoothly or to the nearest
// pixel, which a drawing at a ResolutionScale below 1 shows.
func StretchCanvas(layer objc.ID, d *driver.Drawing) {
	filter := "linear"
	if !d.Smooth() {
		filter = "nearest"
	}
	ffi.SendID(layer, sel("setMagnificationFilter:"), NSString(filter))
}
