//go:build windows

package windows

import (
	"math"
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// A canvas plays its drawing into Direct2D command lists, as NSH's do,
// and a frame draws the lists: a drawing is played once, not on every
// frame the window draws. A drawing with bound arguments is two lists:
// its static part (driver.CanvasSplit), played once, and the rest,
// played again when an argument changes, which plays the static part's
// state (transforms, styles, the path, clips) without painting it. A
// rest that would combine with what the static part drew, under a
// composite operation other than source-over or with DrawClear, is
// played whole on each change instead. Command lists are vector: they
// stay sharp under any transform.
//
// Lists are played on a context of their own (gfx.record), so the frame's
// layers stay pushed while they are made.
//
// A shareable static drawing (driver.Drawing.Shareable) is recorded once
// for all the views of a window that show it at one size and scale, and
// again only once the cache lets it go: the window keeps its list, or the
// bitmap of a drawing below the screen's density, in canvasLists, which
// image loads, memory trims and lost devices empty.

// canvasCache is a canvas's lists.
type canvasCache struct {
	drawing *driver.Drawing
	split   driver.CanvasSplit // At 0 when the drawing is one list
	atlas   bool               // a recording can contain aliased sprites
	// shaded plays the drawing on each frame, as its shaded ops render
	// at the pixels the frame shows (canvasshade.go).
	shaded bool
	// mixes reports whether the drawing uses DrawClear or non-source-over composites, which rasterize into an offscreen bitmap scaled with world.
	mixes bool
	// head is the static part's list, or the whole drawing's; tail the
	// rest's, nil until played for the arguments' current values.
	head, tail *comObject
	// low is the bitmap a drawing below the screen's density
	// (driver.Drawing.ResolutionScale) plays into, lowW × lowH pixels,
	// which frames stretch to the canvas; nil until played.
	low        *comObject
	lowW, lowH uint32
	scale      float32
	generation uint64
	paramsGen  uint64
	// last are the ops as the bound arguments last changed them, for the
	// damage of the next change; spare is the buffer it was before.
	last, spare []driver.DrawOp
}

// setDrawing takes v's new drawing.
func (c *canvasCache) setDrawing(d *driver.Drawing) {
	c.release()
	c.drawing, c.split, c.atlas, c.mixes, c.shaded, c.last = d, driver.CanvasSplit{}, false, false, false, nil
	if d == nil {
		return
	}
	_, hasCanvasShaders := shadeCanvas.Get()
	c.shaded = d.Shaded() && hasCanvasShaders
	for _, op := range d.Ops {
		if op.Kind == driver.DrawAtlas {
			c.atlas = true
			break
		}
	}
	c.mixes = mixesAfter(d.Ops, 0)
	if s := driver.SplitCanvas(d); s.Static(d) && !mixesAfter(d.Ops, s.At) {
		c.split = s
	}
}

// mixesAfter reports whether the ops from at on combine with what those
// before drew: a composite operation other than source-over set before
// at or from at on, or a DrawClear from at on.
func mixesAfter(ops []driver.DrawOp, at int) bool {
	for i, op := range ops {
		switch {
		case op.Kind == driver.DrawComposite && op.Composite() != driver.CompositeSourceOver:
			return true
		case op.Kind == driver.DrawClear && i >= at:
			return true
		}
	}
	return false
}

// argsChanged drops the list the arguments' old values played.
func (c *canvasCache) argsChanged() {
	if c.split.At > 0 {
		releaseAll(&c.tail)
	} else {
		releaseAll(&c.head)
	}
	releaseAll(&c.low)
}

func (c *canvasCache) release() { releaseAll(&c.head, &c.tail, &c.low) }

// canvasListKey names what a window shares of a static drawing: its list
// at width × height points recorded at scale, or with low its bitmap of
// width × height pixels at scale.
type canvasListKey struct {
	drawing              *driver.Drawing
	width, height, scale float32
	low                  bool
	// background is what DrawClear paints where the drawing has no
	// bitmap of its own (canvasPlayer.clear).
	background driver.Color
}

// sharesCanvas reports whether c's drawing is recorded once for every view
// of the window that shows it: a shareable drawing played whole, at the
// pixels of no frame.
func (c *canvasCache) sharesCanvas() bool {
	return c.split.At == 0 && !c.shaded && c.drawing.Shareable()
}

// canvasListKey is what v's drawing is shared as, with c's settings.
func (w *window) canvasListKey(v *view, width, height, scale float32, low bool) canvasListKey {
	k := canvasListKey{drawing: v.drawing, width: width, height: height, scale: scale, low: low}
	for i := range v.drawing.Ops {
		if v.drawing.Ops[i].Kind == driver.DrawClear {
			k.background = background(v)
			break
		}
	}
	return k
}

// sharedCanvas returns a reference of the caller's own to what the window
// keeps for k, or nil.
func (w *window) sharedCanvas(k canvasListKey) *comObject {
	gen := gfxGeneration ^ (renderingParamsGeneration() << 32)
	if w.canvasListsGen != gen {
		w.canvasLists.Clear()
		w.canvasListsGen = gen
	}
	o, ok := w.canvasLists.Get(k)
	if !ok {
		return nil
	}
	o.addRef()
	return o
}

// shareCanvas keeps o, which covers pixels pixels, for k, with a reference
// of the window's own.
func (w *window) shareCanvas(k canvasListKey, o *comObject, pixels int) {
	if o == nil {
		return
	}
	gen := gfxGeneration ^ (renderingParamsGeneration() << 32)
	if w.canvasListsGen != gen {
		w.canvasLists.Clear()
		w.canvasListsGen = gen
	}
	if w.canvasLists == nil {
		w.canvasLists = driver.NewRasterCache[canvasListKey]((*comObject).release)
	}
	o.addRef()
	if !w.canvasLists.Put(k, o, pixels) {
		o.release()
	}
}

// canvasPixelCount is how many pixels width × height points cover at
// scale.
func canvasPixelCount(width, height, scale float32) int {
	return int(math.Ceil(float64(width*scale))) * int(math.Ceil(float64(height*scale)))
}

// offscreenScale is the pixels per point an offscreen canvas bitmap draws at under world transform world: baseScale times driver.RasterStep of world's stretch, bounded to 4096 × 4096 pixels and a 16384-pixel side.
func offscreenScale(width, height, baseScale float32, world matrix) float32 {
	if baseScale <= 0 {
		baseScale = 1
	}
	step := driver.RasterStep(world.maxScale())
	if step <= 1 || width <= 0 || height <= 0 {
		return baseScale
	}
	const maxPixels = 4096 * 4096
	const maxSide = 16384
	w, h := float64(width), float64(height)
	s := float64(baseScale) * step
	s = min(s, math.Sqrt(maxPixels/(w*h)), maxSide/max(w, h))
	return max(float32(s), baseScale)
}

// canvas draws v's drawing from its lists, played as needed; it plays
// the drawing into the frame where a list cannot be made.
func (p *painter) canvas(v *view, width, height float32) {
	c := &v.canvasCache
	if c.drawing != v.drawing {
		c.setDrawing(v.drawing)
	}
	if c.last == nil && len(v.drawing.Slots) > 0 {
		// What this frame shows, for the damage of the first change of
		// its bound arguments, which would draw the canvas whole without.
		c.last, c.spare = append(c.spare[:0], p.w.animator.CanvasOps(v.id, v.drawing)...), nil
	}
	if v.drawing.ResolutionScale() < 1 && p.lowCanvas(v, width, height) {
		return
	}
	scale := p.scale
	if c.mixes {
		scale = offscreenScale(width, height, p.scale, p.m)
	}
	paramsGen := renderingParamsGeneration()
	if c.scale != scale || c.generation != gfxGeneration || c.paramsGen != paramsGen {
		c.release()
		c.scale, c.generation, c.paramsGen = scale, gfxGeneration, paramsGen
	}
	ops := p.w.animator.CanvasOps(v.id, v.drawing)
	if c.shaded || c.atlas && !atlasListTransform(p.m, p.scale) {
		p.playCanvas(v, ops, width, height)
		return
	}
	if c.head == nil {
		switch {
		case c.split.At > 0:
			c.head, _ = p.recordCanvas(v, ops[:c.split.At], driver.CanvasSplit{}, width, height, scale)
		case c.sharesCanvas():
			key := p.w.canvasListKey(v, width, height, scale, false)
			if c.head = p.w.sharedCanvas(key); c.head == nil {
				var waited bool
				if c.head, waited = p.recordCanvas(v, ops, driver.CanvasSplit{}, width, height, scale); !waited {
					p.w.shareCanvas(key, c.head, canvasPixelCount(width, height, scale))
				}
			}
		default:
			c.head, _ = p.recordCanvas(v, ops, driver.CanvasSplit{}, width, height, scale)
		}
	}
	if c.split.At > 0 && c.tail == nil {
		c.tail, _ = p.recordCanvas(v, ops, c.split, width, height, scale)
	}
	if c.head == nil || c.split.At > 0 && c.tail == nil {
		p.playCanvas(v, ops, width, height)
		return
	}
	drawM := p.m
	snapped := false
	if c.mixes && scale == p.scale {
		drawM, snapped = snapOffscreenMatrix(p.m, scale)
	}
	p.setTransform(drawM)
	for _, list := range []*comObject{c.head, c.tail} {
		if list != nil {
			p.dc.call(dcDrawImage, list.ptr(), 0, 0, d2dInterpolationLinear, 0)
		}
	}
	if snapped {
		p.setTransform(p.m)
	}
}

// playCanvas plays ops into the frame.
func (p *painter) playCanvas(v *view, ops []driver.DrawOp, width, height float32) {
	mixes := false
	for i := range ops {
		if op := &ops[i]; op.Kind == driver.DrawClear || op.Kind == driver.DrawComposite && op.Composite() != 0 {
			mixes = true
			break
		}
	}
	if mixes && p.canvasOffscreen(v, ops, width, height, offscreenScale(width, height, p.scale, p.m)) {
		return
	}
	c := p.newCanvasPlayer(v, v.drawing, p.m, width, height)
	c.playAll(ops)
}

// recordCanvas plays ops into a new command list on the recording
// context, leaving out what split skips; nil when it cannot. waited
// reports an image the list misses as it is still loading.
func (p *painter) recordCanvas(v *view, ops []driver.DrawOp, split driver.CanvasSplit, width, height, scale float32) (list *comObject, waited bool) {
	rec := p.g.record
	if failed(rec.call(dcCreateCommandList, uintptr(unsafe.Pointer(&list)))) {
		return nil, false
	}
	rec.call(dcSetTarget, list.ptr())
	rec.callF(rtSetDpi, 0b11, f32(96*scale), f32(96*scale))
	setTextRenderingParams(rec, p.windowHWND(), scale)
	rec.call(rtBeginDraw)
	// The brush is the device's, which any of its contexts draws with.
	r := &painter{w: p.w, g: p.g, dc: rec, scale: scale, m: identity, alpha: 1, brush: p.brush}
	r.setTransform(identity)
	mixes := false
	for i := range ops {
		if op := &ops[i]; !split.Skips(i, op) &&
			(op.Kind == driver.DrawClear || op.Kind == driver.DrawComposite && op.Composite() != 0) {
			mixes = true
			break
		}
	}
	if !(mixes && split.At == 0 && r.canvasOffscreen(v, ops, width, height, scale)) {
		c := r.newCanvasPlayer(v, v.drawing, identity, width, height)
		c.split = split
		c.playAll(ops)
		r.waited = r.waited || c.waited
	}
	for len(r.pushed) > 0 {
		r.pop()
	}
	hr := rec.call(rtEndDraw, 0, 0)
	rec.call(dcSetTarget, 0)
	if failed(hr) || failed(list.call(commandListClose)) {
		list.release()
		return nil, false
	}
	return list, r.waited
}

// lowCanvas draws v's drawing below the screen's density: played into a
// bitmap of the canvas's own at the pixels per point it would draw at
// times its ResolutionScale, again only when the drawing, that scale or
// its bound arguments change, and stretched to the canvas smoothly or to
// the nearest pixel (driver.Drawing.Smooth). False when there is no
// bitmap.
func (p *painter) lowCanvas(v *view, width, height float32) bool {
	c := &v.canvasCache
	d := v.drawing
	scale := offscreenScale(width, height, p.scale, p.m) * float32(d.ResolutionScale())
	pw, ph := uint32(driver.CanvasPixels(driver.Points(width), float64(scale))), uint32(driver.CanvasPixels(driver.Points(height), float64(scale)))
	if pw == 0 || ph == 0 || uint64(pw)*uint64(ph) > 1<<24 {
		return false
	}
	paramsGen := renderingParamsGeneration()
	if c.scale != scale || c.generation != gfxGeneration || c.paramsGen != paramsGen || c.lowW != pw || c.lowH != ph {
		c.release()
		c.scale, c.generation, c.paramsGen, c.lowW, c.lowH = scale, gfxGeneration, paramsGen, pw, ph
	}
	shared := c.sharesCanvas()
	var key canvasListKey
	if c.low == nil && shared {
		key = p.w.canvasListKey(v, float32(pw), float32(ph), scale, true)
		c.low = p.w.sharedCanvas(key)
	}
	if c.low == nil || c.shaded {
		if c.low == nil {
			props := bitmapProperties1{format: dxgiFormatBGRA, alphaMode: d2dAlphaPremultiplied, dpiX: 96 * scale,
				dpiY: 96 * scale, options: d2dBitmapTarget}
			if failed(p.dc.callSize(dcCreateBitmap, pw, ph, 0, 0, uintptr(unsafe.Pointer(&props)), uintptr(unsafe.Pointer(&c.low)))) {
				c.low = nil
				return false
			}
		}
		ops := p.w.animator.CanvasOps(v.id, d)
		world := p.m
		waited := false
		p.flatten(func() {
			var target *comObject
			p.dc.call(dcGetTarget, uintptr(unsafe.Pointer(&target)))
			p.dc.call(dcSetTarget, c.low.ptr())
			// The context keeps its DPI, the window's, across targets.
			p.dc.callF(rtSetDpi, 0b11, f32(96*scale), f32(96*scale))
			setTextRenderingParams(p.dc, p.windowHWND(), scale)
			pushed, split, pscale := p.pushed, p.split, p.scale
			p.pushed, p.split, p.scale = nil, nil, scale
			p.setTransform(identity)
			clear := colorF{}
			p.dc.call(rtClear, uintptr(unsafe.Pointer(&clear)))
			cp := p.newCanvasPlayer(v, d, identity, width, height)
			cp.off, cp.pixelScale = c.low, scale
			cp.playAll(ops)
			waited = cp.waited
			for len(p.pushed) > 0 {
				p.pop()
			}
			p.pushed, p.split, p.scale = pushed, split, pscale
			p.dc.callF(rtSetDpi, 0b11, f32(96*pscale), f32(96*pscale))
			setTextRenderingParams(p.dc, p.windowHWND(), pscale)
			p.dc.call(dcSetTarget, target.ptr())
			target.release()
		})
		p.setTransform(world)
		if waited {
			// Played again once the image loads, which redraws the canvas.
			defer releaseAll(&c.low)
		} else if shared {
			p.w.shareCanvas(key, c.low, int(pw)*int(ph))
		}
	}
	mode := uintptr(d2dInterpolationLinear)
	if !d.Smooth() {
		mode = d2dInterpolationNearest
	}
	dst := rectF{0, 0, float32(pw) / scale, float32(ph) / scale}
	p.dc.callF(rtDrawBitmap, 0b100, c.low.ptr(), uintptr(unsafe.Pointer(&dst)), f32(1), mode, 0)
	return true
}
