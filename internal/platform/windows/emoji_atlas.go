//go:build windows

package windows

import (
	"math"
	"runtime"
	"time"
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// emojiAtlas caches rasterized Windows 11 COLRv1 color emoji tiles in GPU
// ID2D1Bitmap1 pages on the main graphics device. Direct2D's DrawTextLayout
// re-evaluates COLRv1 paint graphs on the CPU on every call (~0.6 ms warm and
// ~3–13 ms cold per emoji), whereas blitting a cached tile from an atlas takes
// ~0.5 µs.
type emojiAtlas struct {
	index          emojiAtlasIndex
	pages          []*comObject
	bakeBrush      *comObject
	bakeBrushColor driver.Color
	bakeBrushSet   bool
	dcColorBrush   *comObject
	fontsVersion   uint64
}

func (g *gfx) emojis() *emojiAtlas {
	if g == nil {
		return nil
	}
	v := fontsVersion.Load()
	if g.emojiAtlas == nil {
		g.emojiAtlas = &emojiAtlas{
			index:        newEmojiAtlasIndex(emojiAtlasPageSize, emojiAtlasMaxPages, emojiAtlasGutter),
			fontsVersion: v,
		}
		return g.emojiAtlas
	}
	if g.emojiAtlas.fontsVersion != v {
		g.emojiAtlas.release()
		g.emojiAtlas.fontsVersion = v
	}
	return g.emojiAtlas
}

func (a *emojiAtlas) release() {
	if a == nil {
		return
	}
	for i := range a.pages {
		releaseAll(&a.pages[i])
	}
	a.pages = nil
	releaseAll(&a.bakeBrush, &a.dcColorBrush)
	a.bakeBrushSet = false
	a.index.reset()
}

func (a *emojiAtlas) solidOnBake(bake *comObject, c driver.Color) *comObject {
	if a.bakeBrush == nil {
		col := colorOf(c)
		bake.call(rtCreateSolidColorBrush, uintptr(unsafe.Pointer(&col)), 0, uintptr(unsafe.Pointer(&a.bakeBrush)))
		a.bakeBrushColor = c
		a.bakeBrushSet = a.bakeBrush != nil
		return a.bakeBrush
	}
	if !a.bakeBrushSet || a.bakeBrushColor != c {
		col := colorOf(c)
		a.bakeBrush.call(brushSetColor, uintptr(unsafe.Pointer(&col)))
		a.bakeBrushColor = c
		a.bakeBrushSet = true
	}
	return a.bakeBrush
}

func (a *emojiAtlas) layerBrushFor(g *gfx, dc *comObject) *comObject {
	if g == nil || dc != g.dc {
		return nil
	}
	if a.dcColorBrush == nil {
		black := colorF{a: 1}
		dc.call(rtCreateSolidColorBrush, uintptr(unsafe.Pointer(&black)), 0, uintptr(unsafe.Pointer(&a.dcColorBrush)))
	}
	return a.dcColorBrush
}

func createEmojiAtlasPage(bake *comObject, scale float32) *comObject {
	props := bitmapProperties1{
		format:    dxgiFormatBGRA,
		alphaMode: d2dAlphaPremultiplied,
		dpiX:      96 * scale,
		dpiY:      96 * scale,
		options:   d2dBitmapTarget,
	}
	var bmp *comObject
	if failed(bake.callSize(dcCreateBitmap, emojiAtlasPageSize, emojiAtlasPageSize, 0, 0,
		uintptr(unsafe.Pointer(&props)), uintptr(unsafe.Pointer(&bmp)))) {
		return nil
	}
	return bmp
}

// bake rasterizes l into an atlas slot at scale and returns its page bitmap and
// slot on success.
func (a *emojiAtlas) bake(g *gfx, l *textLayout, key emojiAtlasKey, scale float32) (*comObject, emojiAtlasSlot, bool) {
	m := l.emojiMetrics
	ov := l.emojiOverhang
	plan, ok := planEmojiTile(
		m.left, m.top, m.width, m.height,
		m.layoutWidth, m.layoutHeight,
		ov.left, ov.top, ov.right, ov.bottom,
		float32(l.style.Font.Size), scale,
	)
	if !ok {
		return nil, emojiAtlasSlot{}, false
	}
	alloc, ok := a.index.allocate(key, scale, plan)
	if !ok {
		return nil, emojiAtlasSlot{}, false
	}
	slot := alloc.slot
	var bmp *comObject
	switch {
	case alloc.createPage:
		bmp = createEmojiAtlasPage(g.bake, scale)
		if bmp == nil {
			delete(a.index.entries, key)
			a.index.pages = a.index.pages[:len(a.index.pages)-1]
			return nil, emojiAtlasSlot{}, false
		}
		a.pages = append(a.pages, bmp)
	case alloc.recreateBMP:
		bmp = createEmojiAtlasPage(g.bake, scale)
		if bmp == nil {
			delete(a.index.entries, key)
			a.pages[slot.page].release()
			a.pages[slot.page] = nil
			a.index.pages[slot.page].reset(0)
			return nil, emojiAtlasSlot{}, false
		}
		a.pages[slot.page].release()
		a.pages[slot.page] = bmp
	default:
		if slot.page < 0 || slot.page >= len(a.pages) || a.pages[slot.page] == nil {
			delete(a.index.entries, key)
			return nil, emojiAtlasSlot{}, false
		}
		bmp = a.pages[slot.page]
	}

	bake := g.bake
	brush := a.solidOnBake(bake, l.color)
	if brush == nil {
		delete(a.index.entries, key)
		return nil, emojiAtlasSlot{}, false
	}
	inv := 1 / scale
	slotRect := rectF{
		left:   float32(slot.x) * inv,
		top:    float32(slot.y) * inv,
		right:  float32(slot.x+slot.w) * inv,
		bottom: float32(slot.y+slot.h) * inv,
	}

	bake.call(dcSetTarget, bmp.ptr())
	bake.callF(rtSetDpi, 0b11, f32(96*scale), f32(96*scale))
	bake.call(rtBeginDraw)
	t := identity.d2d()
	bake.call(rtSetTransform, uintptr(unsafe.Pointer(&t)))
	if alloc.createPage || alloc.recreateBMP || alloc.clearPage {
		clear := colorF{}
		bake.call(rtClear, uintptr(unsafe.Pointer(&clear)))
	}
	bake.call(rtPushAxisAlignedClip, uintptr(unsafe.Pointer(&slotRect)), d2dAntialiasAliased)
	bake.callPoint(rtDrawTextLayout, slotRect.left+slot.padLeft-m.left, slotRect.top+slot.padTop-m.top,
		l.layout.ptr(), brush.ptr(), d2dDrawTextEnableColorFont)
	bake.call(rtPopAxisAlignedClip)
	hr := bake.call(rtEndDraw, 0, 0)
	bake.call(dcSetTarget, 0)
	if failed(hr) {
		delete(a.index.entries, key)
		return nil, emojiAtlasSlot{}, false
	}
	return bmp, slot, true
}

// drawEmojiAtlas draws a pure-emoji single-line layout from the GPU bitmap
// atlas, baking it lazily under the frame's COLRv1 budget or drawing fast
// COLRv0 immediately and scheduling a follow-up bake when scrolling or over
// budget.
func (l *textLayout) drawEmojiAtlas(p *painter, x, y float32) bool {
	if !l.emojiOnly || l.emojiText == "" || p.g == nil || p.g.bake == nil || p.dc == p.g.bake {
		return false
	}
	if p.scale <= 0 || p.m.maxScale() > emojiMaxDrawScale {
		return false
	}
	a := p.g.emojis()
	key := makeEmojiAtlasKey(l.emojiText, l.style.Font, l.color, p.scale)
	if slot, ok := a.index.lookup(key); ok && slot.page >= 0 && slot.page < len(a.pages) && a.pages[slot.page] != nil {
		blitEmojiTile(p, a.pages[slot.page], slot, l.emojiMetrics.left, l.emojiMetrics.top, x, y, p.scale)
		return true
	}
	if decideEmojiBake(p.emojiScrolling, p.emojiBakeBudget, p.emojiBakeUsed) {
		start := time.Now()
		bmp, slot, ok := a.bake(p.g, l, key, p.scale)
		p.emojiBakeUsed += time.Since(start)
		if !ok {
			return false
		}
		blitEmojiTile(p, bmp, slot, l.emojiMetrics.left, l.emojiMetrics.top, x, y, p.scale)
		return true
	}
	// While scrolling or past the per-frame COLRv1 bake budget, render
	// immediately via COLRv0 (~0.09 ms cold) and queue this view to upgrade to
	// cached COLRv1 once the scroll settles or on a following resting frame.
	ctx := textDrawContext{
		dc:           p.dc,
		defaultBrush: p.solid(l.color),
		layerBrush:   a.layerBrushFor(p.g, p.dc),
		scale:        p.scale,
		colorFont:    true,
	}
	l.layout.callF(layoutDraw, 0b1100, uintptr(unsafe.Pointer(&ctx)), textRendererObj.ptr(), f32(x), f32(y))
	runtime.KeepAlive(&ctx)
	if p.w != nil && p.emojiView != nil {
		p.w.queueEmojiBake(p.emojiView)
	}
	return true
}

func blitEmojiTile(p *painter, bmp *comObject, slot emojiAtlasSlot, mLeft, mTop, x, y, scale float32) {
	inv := 1 / scale
	src := rectF{
		left:   float32(slot.x) * inv,
		top:    float32(slot.y) * inv,
		right:  float32(slot.x+slot.w) * inv,
		bottom: float32(slot.y+slot.h) * inv,
	}
	dstX := x + mLeft - slot.padLeft
	dstY := y + mTop - slot.padTop
	// Its text is baked on whole device pixels, while the text matrix (textLayout.draw) moves the layout by the fraction that puts its baseline on one: draw the tile on whole pixels too, or it blurs.
	if m := p.m; m.a == 1 && m.d == 1 && m.b == 0 && m.c == 0 {
		dstX = wholePixel(dstX, m.e, scale)
		dstY = wholePixel(dstY, m.f, scale)
	}
	dst := rectF{
		left:   dstX,
		top:    dstY,
		right:  dstX + float32(slot.w)*inv,
		bottom: dstY + float32(slot.h)*inv,
	}
	p.dc.callF(rtDrawBitmap, 0b100, bmp.ptr(), uintptr(unsafe.Pointer(&dst)), f32(1), d2dInterpolationLinear, uintptr(unsafe.Pointer(&src)))
}

// wholePixel returns v moved to put it, translated by offset, on the closest device pixel.
func wholePixel(v float32, offset float64, scale float32) float32 {
	return float32(math.Round((float64(v)+offset)*float64(scale))/float64(scale) - offset)
}

// scrollActive reports whether any scroll view in w is actively moving or
// moved within emojiScrollQuiet.
func (w *window) scrollActive(now time.Time) bool {
	if w.barDrag != nil || w.touching != nil || w.selectionAutoScroll != nil {
		return true
	}
	if !w.lastScrollAt.IsZero() && now.Sub(w.lastScrollAt) < emojiScrollQuiet {
		return true
	}
	for _, v := range w.animating {
		if !v.deleted && (v.wheeling != nil || v.scrolling != nil || v.glide != nil || v.zooming != nil) {
			return true
		}
	}
	return false
}

// queueEmojiBake schedules v to redraw on a subsequent resting frame so its
// emoji glyph bakes into the COLRv1 GPU atlas.
func (w *window) queueEmojiBake(v *view) {
	if v == nil || v.deleted || w.destroyed || w.destroying {
		return
	}
	if w.emojiPendingSet == nil {
		w.emojiPendingSet = map[*view]struct{}{}
	}
	if _, ok := w.emojiPendingSet[v]; !ok {
		w.emojiPendingSet[v] = struct{}{}
		w.emojiPending = append(w.emojiPending, v)
	}
	if w.emojiTicking {
		return
	}
	w.emojiTicking = true
	w.onFrame(func(now time.Time) bool {
		if w.destroyed || w.destroying {
			w.clearEmojiPending()
			return false
		}
		if len(w.emojiPending) == 0 {
			w.emojiTicking = false
			return false
		}
		if w.scrollActive(now) {
			return true
		}
		woken := 0
		for len(w.emojiPending) > 0 && woken < emojiPendingPerTick {
			next := w.emojiPending[0]
			w.emojiPending[0] = nil
			w.emojiPending = w.emojiPending[1:]
			delete(w.emojiPendingSet, next)
			if next.deleted || next.text == nil || (next.area.empty() && !w.inOverlayPopup(next)) {
				continue
			}
			w.redrawView(next)
			woken++
		}
		if len(w.emojiPending) == 0 {
			w.emojiPending = nil
			w.emojiTicking = false
			return false
		}
		return true
	})
}

func (w *window) inOverlayPopup(v *view) bool {
	if len(w.overlayPopups) == 0 {
		return false
	}
	for p := v; p != nil; p = p.parent {
		if p.viewProps().BeyondWindow && w.popupOf(p) != nil {
			return true
		}
	}
	return false
}

func (w *window) clearEmojiPending() {
	clear(w.emojiPending)
	w.emojiPending = nil
	clear(w.emojiPendingSet)
	w.emojiTicking = false
}
