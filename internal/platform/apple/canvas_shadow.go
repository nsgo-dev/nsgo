//go:build darwin

package apple

import (
	"math"
	"slices"
	"structs"
	"sync"
	"sync/atomic"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"
)

// Banded 8-bit coverage mask cache for canvas fill shadows on macOS and iOS.
// Shapes that differ only in straight-sided band lengths share one blurred
// coverage mask; each drawn length gets an exact-length byte-copied mask in a
// second LRU, falling back to slice drawing past limits.

var (
	canvasShadowOnce sync.Once

	cgPathApply                func(path, info, fn uintptr)
	cgImageMaskCreate          func(w, h, bpc, bpp, bpr, provider uintptr, decode *float64, shouldInterpolate bool) uintptr
	cgColorCreateCopyWithAlpha func(color uintptr, alpha float64) uintptr
	cgColorGetAlpha            func(color uintptr) float64
	cgShadowBitmapCreate       func(data uintptr, w, h, bpc, bpr, space uintptr, info uint32) uintptr
	cgShadowBitmapData         func(ctx uintptr) unsafe.Pointer
	cgShadowBitmapBytesPerRow  func(ctx uintptr) uintptr
	cgShadowBitmapBPC          func(ctx uintptr) uintptr

	shadowPathCB uintptr
)

type cgPathElement struct {
	_      structs.HostLayout
	kind   int32
	_      int32
	points *CGPoint
}

var (
	shadowWalkMu    sync.Mutex
	shadowWalkElems []shadowElement
	shadowWalkMat   affine
	shadowWalkCount int
)

func shadowPathVisit(_ uintptr, el *cgPathElement) {
	shadowWalkCount++
	if shadowWalkCount > shadowMaxElements || el == nil {
		return
	}
	e := shadowElement{Kind: el.kind}
	n := e.pointCount()
	m := shadowWalkMat
	if n > 0 && el.points != nil {
		pts := unsafe.Slice(el.points, n)
		for i := range n {
			p := pts[i]
			e.Points[i] = shadowPoint{
				X: m.A*p.X + m.C*p.Y + m.X,
				Y: m.B*p.X + m.D*p.Y + m.Y,
			}
		}
	}
	shadowWalkElems = append(shadowWalkElems, e)
}

func ensureCanvasShadow() {
	canvasShadowOnce.Do(func() {
		ensureCanvas()
		cg := load("/System/Library/Frameworks/CoreGraphics.framework/CoreGraphics")
		reg := purego.RegisterLibFunc
		reg(&cgPathApply, cg, "CGPathApply")
		reg(&cgImageMaskCreate, cg, "CGImageMaskCreate")
		reg(&cgColorCreateCopyWithAlpha, cg, "CGColorCreateCopyWithAlpha")
		reg(&cgColorGetAlpha, cg, "CGColorGetAlpha")
		reg(&cgShadowBitmapCreate, cg, "CGBitmapContextCreate")
		reg(&cgShadowBitmapData, cg, "CGBitmapContextGetData")
		reg(&cgShadowBitmapBytesPerRow, cg, "CGBitmapContextGetBytesPerRow")
		reg(&cgShadowBitmapBPC, cg, "CGBitmapContextGetBitsPerComponent")
		shadowPathCB = purego.NewCallback(shadowPathVisit)
	})
}

type shadowEntry struct {
	path   []int32
	meta   shadowMeta
	hash   uint64
	id     uint64
	image  uintptr // retained CGImage mask
	raw    []byte  // 8-bit coverage bytes (kept only for banded entries)
	w, h   int
	cut    [2]int32 // -1 when uncut
	parts  []uintptr
	pixels int
	used   uint64
	usedAt time.Time
}

func (e *shadowEntry) release() {
	Release(e.image)
	for _, p := range e.parts {
		Release(p)
	}
	e.image, e.parts, e.raw = 0, nil, nil
}

type shadowExact struct {
	id      uint64
	removed [2]uint32
	image   uintptr // retained CGImage mask
	w, h    int
	pixels  int
	used    uint64
	usedAt  time.Time
}

func (x *shadowExact) release() {
	Release(x.image)
	x.image = 0
}

type canvasShadowCache struct {
	mu          sync.Mutex
	entries     []shadowEntry
	pixels      int
	exact       []shadowExact
	exactPixels int
	clock       uint64
	nextID      uint64
	scratch     shadowScratch
	disabled    bool
	noBands     bool
	noExact     bool
	// masksAsImages forces CGContextDrawImage even into bitmaps (tests only).
	masksAsImages bool
}

var (
	shadowCache      canvasShadowCache
	shadowLastSweep  atomic.Int64
	shadowSweepEpoch = time.Now()
)

// SweepCanvasShadows drops cached shadow masks not drawn for shadowIdle,
// throttled to at most once every shadowSweepEvery.
func SweepCanvasShadows() {
	now := time.Now()
	ms := now.Sub(shadowSweepEpoch).Milliseconds()
	last := shadowLastSweep.Load()
	if ms < last+shadowSweepEvery.Milliseconds() || !shadowLastSweep.CompareAndSwap(last, ms) {
		return
	}
	if !shadowCache.mu.TryLock() {
		return
	}
	defer shadowCache.mu.Unlock()
	shadowCache.expireLocked(now)
}

// TrimCanvasShadows empties all cached canvas shadow masks (on background or
// memory pressure).
func TrimCanvasShadows() {
	shadowCache.mu.Lock()
	defer shadowCache.mu.Unlock()
	shadowCache.clearLocked()
}

func (c *canvasShadowCache) clearLocked() {
	for i := range c.entries {
		c.entries[i].release()
	}
	c.entries = c.entries[:0]
	c.pixels = 0
	for i := range c.exact {
		c.exact[i].release()
	}
	c.exact = c.exact[:0]
	c.exactPixels = 0
}

func (c *canvasShadowCache) expireLocked(now time.Time) {
	kept := c.entries[:0]
	for i := range c.entries {
		if now.Sub(c.entries[i].usedAt) >= shadowIdle {
			c.pixels -= c.entries[i].pixels
			c.entries[i].release()
			continue
		}
		kept = append(kept, c.entries[i])
	}
	clear(c.entries[len(kept):])
	c.entries = kept

	keptExact := c.exact[:0]
	for i := range c.exact {
		if now.Sub(c.exact[i].usedAt) >= shadowIdle {
			c.exactPixels -= c.exact[i].pixels
			c.exact[i].release()
			continue
		}
		keptExact = append(keptExact, c.exact[i])
	}
	clear(c.exact[len(keptExact):])
	c.exact = keptExact
}

func (c *canvasShadowCache) entryAgesLocked() []shadowCacheAge {
	out := make([]shadowCacheAge, len(c.entries))
	for i := range c.entries {
		out[i] = shadowCacheAge{pixels: c.entries[i].pixels, used: c.entries[i].used, usedAt: c.entries[i].usedAt}
	}
	return out
}

func (c *canvasShadowCache) exactAgesLocked() []shadowCacheAge {
	out := make([]shadowCacheAge, len(c.exact))
	for i := range c.exact {
		out[i] = shadowCacheAge{pixels: c.exact[i].pixels, used: c.exact[i].used, usedAt: c.exact[i].usedAt}
	}
	return out
}

func (c *canvasShadowCache) insertEntryLocked(entry shadowEntry) int {
	c.pixels += entry.pixels
	c.entries = append(c.entries, entry)
	at := len(c.entries) - 1
	for len(c.entries) > shadowMaxEntries || c.pixels > shadowMaxPixels {
		victim := -1
		for i := range c.entries {
			if i == at {
				continue
			}
			if victim < 0 || c.entries[i].used < c.entries[victim].used {
				victim = i
			}
		}
		if victim < 0 {
			break
		}
		c.pixels -= c.entries[victim].pixels
		c.entries[victim].release()
		last := len(c.entries) - 1
		c.entries[victim] = c.entries[last]
		c.entries[last] = shadowEntry{}
		c.entries = c.entries[:last]
		if at == last {
			at = victim
		}
	}
	return at
}

func (c *canvasShadowCache) insertExactLocked(entry shadowExact) {
	c.exactPixels += entry.pixels
	c.exact = append(c.exact, entry)
	at := len(c.exact) - 1
	for len(c.exact) > shadowMaxExact || c.exactPixels > shadowMaxExactPixels {
		victim := -1
		for i := range c.exact {
			if i == at {
				continue
			}
			if victim < 0 || c.exact[i].used < c.exact[victim].used {
				victim = i
			}
		}
		if victim < 0 {
			break
		}
		c.exactPixels -= c.exact[victim].pixels
		c.exact[victim].release()
		last := len(c.exact) - 1
		c.exact[victim] = c.exact[last]
		c.exact[last] = shadowExact{}
		c.exact = c.exact[:last]
		if at == last {
			at = victim
		}
	}
}

func walkShadowPath(path uintptr, toPixels affine, dst []shadowElement) ([]shadowElement, bool) {
	shadowWalkMu.Lock()
	defer shadowWalkMu.Unlock()
	shadowWalkElems = dst[:0]
	shadowWalkMat = toPixels
	shadowWalkCount = 0
	cgPathApply(path, 0, shadowPathCB)
	ok := shadowWalkCount <= shadowMaxElements
	out := shadowWalkElems
	shadowWalkElems = nil
	return out, ok
}

func makeShadowMask(raw []byte, w, h int) uintptr {
	if len(raw) == 0 || w <= 0 || h <= 0 || len(raw) != w*h {
		return 0
	}
	data := cfDataCreate(0, &raw[0], len(raw))
	if data == 0 {
		return 0
	}
	defer Release(data)
	provider := cgDataProviderCreateWithData(data)
	if provider == 0 {
		return 0
	}
	defer Release(provider)
	decode := [2]float64{1.0, 0.0}
	return cgImageMaskCreate(uintptr(w), uintptr(h), 8, 8, uintptr(w), provider, &decode[0], false)
}

func blurShadowMask(elements []shadowElement, shape shadowShape, at [2]float64, w, h int, evenOdd bool, blur float64) (img uintptr, raw []byte) {
	if w <= 0 || h <= 0 {
		return 0, nil
	}
	const alphaOnly = 7 // kCGImageAlphaOnly
	bctx := cgShadowBitmapCreate(0, uintptr(w), uintptr(h), 8, uintptr(w), 0, alphaOnly)
	if bctx == 0 {
		return 0, nil
	}
	defer Release(bctx)
	opaque := CGColor(0x000000ff)
	defer Release(opaque)

	away := float64(w) + 4.0*blur + 16.0
	drawing.Lock()
	cgContextSetShadowWithColor(bctx, CGSize{Width: away, Height: 0}, blur, opaque)
	cgContextTranslateCTM(bctx, at[0]-away, at[1])
	cgContextSetFillColor(bctx, opaque)
	cgContextBeginPath(bctx)
	for _, e := range elements {
		var p [3]shadowPoint
		n := e.pointCount()
		for i := range n {
			p[i] = shape.canonical(e.Points[i])
		}
		switch e.Kind {
		case shadowPathMoveTo:
			cgContextMoveToPoint(bctx, p[0].X, p[0].Y)
		case shadowPathLineTo:
			cgContextAddLineToPoint(bctx, p[0].X, p[0].Y)
		case shadowPathQuadTo:
			cgContextAddQuadCurve(bctx, p[0].X, p[0].Y, p[1].X, p[1].Y)
		case shadowPathCurveTo:
			cgContextAddCurve(bctx, p[0].X, p[0].Y, p[1].X, p[1].Y, p[2].X, p[2].Y)
		case shadowPathClose:
			cgContextClosePath(bctx)
		}
	}
	if evenOdd {
		cgContextEOFillPath(bctx)
	} else {
		cgContextFillPath(bctx)
	}
	drawing.Unlock()

	row := int(cgShadowBitmapBytesPerRow(bctx))
	ptr := cgShadowBitmapData(bctx)
	if ptr == nil || row < w {
		return 0, nil
	}
	src := unsafe.Slice((*byte)(ptr), row*h)
	raw = make([]byte, w*h)
	if row == w {
		copy(raw, src[:w*h])
	} else {
		for y := range h {
			copy(raw[y*w:y*w+w], src[y*row:y*row+w])
		}
	}
	img = makeShadowMask(raw, w, h)
	if img == 0 {
		return 0, nil
	}
	return img, raw
}

func makeShadowSlices(image uintptr, w, h uint32, cut [2]int32) ([]uintptr, bool) {
	if cut[0] < 0 && cut[1] < 0 {
		return nil, true
	}
	if (cut[0] >= 0 && uint32(cut[0])+1 >= w) || (cut[1] >= 0 && uint32(cut[1])+1 >= h) {
		return nil, false
	}
	xs, nx := shadowSpans(w, cut[0], 0)
	ys, ny := shadowSpans(h, cut[1], 0)
	parts := make([]uintptr, 0, nx*ny)
	for yi := range ny {
		y := ys[yi]
		top := h - y[0] - y[1]
		for xi := range nx {
			x := xs[xi]
			sub := cgImageCreateWithImageInRect(image, Rect(float64(x[0]), float64(top), float64(x[1]), float64(y[1])))
			if sub == 0 {
				for _, p := range parts {
					Release(p)
				}
				return nil, false
			}
			parts = append(parts, sub)
		}
	}
	return parts, true
}

func fillShadowMask(ctx uintptr, r CGRect, mask uintptr, asImage bool) {
	if !asImage && cgShadowBitmapBPC(ctx) > 0 {
		cgContextSaveGState(ctx)
		cgContextClipToMask(ctx, r, mask)
		cgContextFillRect(ctx, r)
		cgContextRestoreGState(ctx)
	} else {
		cgContextDrawImage(ctx, r, mask)
	}
}

func paintSingleShadowMask(ctx uintptr, toPixels affine, color, mask uintptr, at [2]float64, w, h int, asImage bool) {
	drawing.Lock()
	defer drawing.Unlock()
	cgContextSaveGState(ctx)
	cgContextSetShadowWithColor(ctx, CGSize{}, 0, 0)
	cgContextConcatCTM(ctx, toPixels.invert())
	cgContextSetFillColor(ctx, color)
	fillShadowMask(ctx, Rect(at[0], at[1], float64(w), float64(h)), mask, asImage)
	cgContextRestoreGState(ctx)
}

func paintSlicedShadowMask(ctx uintptr, toPixels affine, color uintptr, parts []uintptr, w, h uint32, cut [2]int32, at [2]float64, removed [2]uint32, asImage bool) {
	drawing.Lock()
	defer drawing.Unlock()
	cgContextSaveGState(ctx)
	cgContextSetShadowWithColor(ctx, CGSize{}, 0, 0)
	cgContextConcatCTM(ctx, toPixels.invert())
	cgContextSetFillColor(ctx, color)
	const interpNone = 1 // kCGInterpolationNone
	cgContextSetInterpolationQuality(ctx, interpNone)
	xs, nx := shadowSpans(w, cut[0], removed[0])
	ys, ny := shadowSpans(h, cut[1], removed[1])
	idx := 0
	for yi := range ny {
		y := ys[yi]
		for xi := range nx {
			x := xs[xi]
			if idx < len(parts) {
				r := Rect(at[0]+float64(x[2]), at[1]+float64(y[2]), float64(x[3]), float64(y[3]))
				fillShadowMask(ctx, r, parts[idx], asImage)
			}
			idx++
		}
	}
	cgContextRestoreGState(ctx)
}

// fillCachedShadow draws the shadow of filling path (in ctx's current user
// space) from the banded 8-bit coverage mask cache. base is ctx's CTM at Play
// start (mapping top-down canvas points to device pixels), offset and blur are
// in canvas points. Returns false if the shadow should fall back to Core
// Graphics' own blur.
func fillCachedShadow(ctx, path uintptr, base affine, evenOdd bool, shadowColor uintptr, shapeAlpha uint8, blur float64, offset CGSize) bool {
	if path == 0 || shadowColor == 0 || blur <= 0 {
		return false
	}
	ensureCanvasShadow()
	toPixels := cgContextGetCTM(ctx)
	toDet := toPixels.A*toPixels.D - toPixels.B*toPixels.C
	baseDet := math.Abs(base.A*base.D - base.B*base.C)
	if toDet == 0 || baseDet == 0 || math.IsNaN(toDet) || math.IsInf(toDet, 0) || math.IsNaN(baseDet) || math.IsInf(baseDet, 0) {
		return false
	}
	blurDev := blur * math.Sqrt(baseDet)
	offsetX := math.Round(base.A*offset.Width + base.C*offset.Height)
	offsetY := math.Round(base.B*offset.Width + base.D*offset.Height)
	if math.IsNaN(blurDev) || math.IsInf(blurDev, 0) || math.IsNaN(offsetX) || math.IsInf(offsetX, 0) || math.IsNaN(offsetY) || math.IsInf(offsetY, 0) {
		return false
	}
	SweepCanvasShadows()

	// Walk path outside shadowCache.mu to avoid holding the cache lock during CGPathApply.
	elems, ok := walkShadowPath(path, toPixels, nil)
	if !ok || len(elems) == 0 {
		return false
	}

	shadowCache.mu.Lock()
	if shadowCache.disabled {
		shadowCache.mu.Unlock()
		return false
	}
	allowBands := !shadowCache.noBands
	allowExact := !shadowCache.noExact
	asImage := shadowCache.masksAsImages
	shadowCache.scratch.elements = elems
	shape, ok := shadowBuildShape(&shadowCache.scratch, offsetX, offsetY, blurDev, allowBands)
	if !ok {
		shadowCache.mu.Unlock()
		return false
	}
	meta := shadowMeta{
		evenOdd: evenOdd,
		blur:    shape.blur,
		quarter: shape.quarter,
		banded:  shape.hasBand,
	}
	hash := shadowHashKey(shadowCache.scratch.key, meta)
	shadowCache.clock++
	clock := shadowCache.clock
	now := time.Now()

	found := -1
	for i := range shadowCache.entries {
		e := &shadowCache.entries[i]
		if e.hash == hash && e.meta == meta && slices.Equal(e.path, shadowCache.scratch.key) {
			found = i
			break
		}
	}

	if found < 0 {
		m := shape.margin
		w := int(math.Ceil(shape.size[0] + 2.0*m + 1.0))
		h := int(math.Ceil(shape.size[1] + 2.0*m + 1.0))
		if w <= 0 || h <= 0 || !shadowCacheAdmits(shadowCache.entryAgesLocked(), shadowCache.pixels, shadowMaxEntries, shadowMaxPixels, w*h, now) {
			shadowCache.mu.Unlock()
			return false
		}
		// Copy key and elements before unlocking to blur off-lock.
		keyCopy := slices.Clone(shadowCache.scratch.key)
		elemsCopy := slices.Clone(elems)
		shadowCache.mu.Unlock()

		at := [2]float64{
			shape.quarterAt(0) + m - shape.origin[0],
			shape.quarterAt(1) + m - shape.origin[1],
		}
		img, raw := blurShadowMask(elemsCopy, shape, at, w, h, evenOdd, blurDev)
		if img == 0 {
			return false
		}
		cut := [2]int32{-1, -1}
		for axis := range 2 {
			if shape.hasBand[axis] {
				b := shape.bands[axis]
				start := float64(b.Start)/shadowUnit + shape.quarterAt(axis) + m
				middle := start + float64(b.Len)/shadowUnit/2.0
				cut[axis] = int32(math.Floor(middle))
			}
		}
		parts, slicesOK := makeShadowSlices(img, uint32(w), uint32(h), cut)
		if !slicesOK {
			Release(img)
			return false
		}
		if cut[0] < 0 && cut[1] < 0 {
			raw = nil
		}

		shadowCache.mu.Lock()
		// Re-check in case another goroutine inserted the same key while blurring.
		found = -1
		for i := range shadowCache.entries {
			e := &shadowCache.entries[i]
			if e.hash == hash && e.meta == meta && slices.Equal(e.path, keyCopy) {
				found = i
				break
			}
		}
		if found >= 0 {
			Release(img)
			for _, p := range parts {
				Release(p)
			}
		} else {
			shadowCache.nextID++
			entry := shadowEntry{
				path:   keyCopy,
				meta:   meta,
				hash:   hash,
				id:     shadowCache.nextID,
				image:  img,
				raw:    raw,
				w:      w,
				h:      h,
				cut:    cut,
				parts:  parts,
				pixels: w * h,
				used:   clock,
				usedAt: now,
			}
			found = shadowCache.insertEntryLocked(entry)
		}
	}

	e := &shadowCache.entries[found]
	e.used = clock
	e.usedAt = now

	var removed [2]uint32
	for axis := range 2 {
		if shape.hasBand[axis] {
			removed[axis] = shape.bands[axis].Removed
		}
	}

	// Prepare color (scaled by shapeAlpha when translucent).
	color := shadowColor
	var scaledColor uintptr
	if shapeAlpha != 255 {
		alpha := cgColorGetAlpha(shadowColor) * float64(shapeAlpha) / 255.0
		scaledColor = cgColorCreateCopyWithAlpha(shadowColor, alpha)
		if scaledColor == 0 {
			shadowCache.mu.Unlock()
			return false
		}
		color = scaledColor
		defer Release(scaledColor)
	}

	if removed == [2]uint32{0, 0} {
		img := cfRetain(e.image)
		w, h := e.w, e.h
		shadowCache.mu.Unlock()
		paintSingleShadowMask(ctx, toPixels, color, img, shape.at, w, h, asImage)
		Release(img)
		return true
	}

	id := e.id
	dstW := e.w + int(removed[0])
	dstH := e.h + int(removed[1])
	for i := range shadowCache.exact {
		x := &shadowCache.exact[i]
		if x.id == id && x.removed == removed {
			x.used = clock
			x.usedAt = now
			img := cfRetain(x.image)
			shadowCache.mu.Unlock()
			paintSingleShadowMask(ctx, toPixels, color, img, shape.at, dstW, dstH, asImage)
			Release(img)
			return true
		}
	}

	if allowExact && len(e.raw) == e.w*e.h && shadowCacheAdmits(shadowCache.exactAgesLocked(), shadowCache.exactPixels, shadowMaxExact, shadowMaxExactPixels, dstW*dstH, now) {
		stretchedRaw := shadowStretchMaskBytes(e.raw, e.w, e.h, e.cut, removed)
		if img := makeShadowMask(stretchedRaw, dstW, dstH); img != 0 {
			paintImg := cfRetain(img)
			shadowCache.insertExactLocked(shadowExact{
				id:      id,
				removed: removed,
				image:   img,
				w:       dstW,
				h:       dstH,
				pixels:  dstW * dstH,
				used:    clock,
				usedAt:  now,
			})
			shadowCache.mu.Unlock()
			paintSingleShadowMask(ctx, toPixels, color, paintImg, shape.at, dstW, dstH, asImage)
			Release(paintImg)
			return true
		}
	}

	// Fallback: paint slices directly.
	if len(e.parts) == 0 {
		img := cfRetain(e.image)
		w, h := e.w, e.h
		shadowCache.mu.Unlock()
		paintSingleShadowMask(ctx, toPixels, color, img, shape.at, w, h, asImage)
		Release(img)
		return true
	}
	parts := make([]uintptr, len(e.parts))
	for i, p := range e.parts {
		parts[i] = cfRetain(p)
	}
	ew, eh, cut := uint32(e.w), uint32(e.h), e.cut
	shadowCache.mu.Unlock()
	paintSlicedShadowMask(ctx, toPixels, color, parts, ew, eh, cut, shape.at, removed, asImage)
	for _, p := range parts {
		Release(p)
	}
	return true
}
