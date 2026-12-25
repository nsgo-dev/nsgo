package windows

import (
	"math"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

const (
	// emojiAtlasPageSize is the width and height in pixels of each GPU atlas page.
	emojiAtlasPageSize = 1024
	// emojiAtlasMaxPages bounds total GPU memory for cached color emoji tiles
	// (8 × 1024×1024 BGRA = 32 MB at full capacity, ~2,500–3,500 emojis at 2× DPI).
	emojiAtlasMaxPages = 8
	// emojiAtlasMaxTile caps the largest single cached emoji tile in pixels so
	// huge display emojis draw directly rather than consuming an entire page.
	emojiAtlasMaxTile = 256
	// emojiAtlasGutter leaves a transparent pixel border between packed tiles so
	// linear filtering never samples neighboring tiles.
	emojiAtlasGutter = 1
	// emojiBakeBudget limits main-thread COLRv1 rasterization per resting frame.
	emojiBakeBudget = 4 * time.Millisecond
	// emojiScrollQuiet is how long after the last scroll movement before
	// deferred COLRv1 emoji bakes resume.
	emojiScrollQuiet = 120 * time.Millisecond
	// emojiPendingPerTick bounds how many deferred emoji views wake per frame.
	emojiPendingPerTick = 2
	// emojiMaxDrawScale is the maximum transform scale at which an atlas bitmap
	// is blitted rather than falling back to vector DrawTextLayout.
	emojiMaxDrawScale = 1.25
)

// emojiAtlasKey uniquely identifies a rasterized color emoji tile at a given
// font configuration, foreground color, and DPI scale. Layout width and text
// alignment are intentionally excluded so the same emoji rendered in cells of
// different widths shares one tile.
type emojiAtlasKey struct {
	text      string
	family    string
	language  string
	weight    driver.FontWeight
	italic    bool
	axes      string
	features  string
	sizeBits  uint32
	color     driver.Color
	scaleBits uint32
}

func makeEmojiAtlasKey(text string, f driver.Font, color driver.Color, scale float32) emojiAtlasKey {
	lang := f.Language
	if f.Family == "" {
		// System color emoji glyphs do not vary by BCP 47 locale tag.
		lang = ""
	}
	size := max(float32(f.Size), 0.1)
	return emojiAtlasKey{
		text:      text,
		family:    f.Family,
		language:  lang,
		weight:    f.Weight,
		italic:    f.Italic,
		axes:      driver.FontAxesKey(f),
		features:  driver.FontFeaturesKey(f),
		sizeBits:  math.Float32bits(size),
		color:     color,
		scaleBits: math.Float32bits(scale),
	}
}

// emojiAtlasSlot describes one cached emoji tile inside an atlas page.
type emojiAtlasSlot struct {
	page            int
	x, y, w, h      uint32
	padLeft, padTop float32
}

// emojiTilePlan holds the pixel size and DIP padding for baking an emoji layout
// relative to its (m.left, m.top) logical origin.
type emojiTilePlan struct {
	padLeft, padTop float32
	w, h            uint32
}

// planEmojiTile computes the atlas tile dimensions and DIP margins relative to
// (mLeft, mTop) so that all glyph ink (including overhangs) fits without
// clipping.
func planEmojiTile(mLeft, mTop, mWidth, mHeight, layoutW, layoutH, ovLeft, ovTop, ovRight, ovBottom, fontSize, scale float32) (emojiTilePlan, bool) {
	if mWidth <= 0 || mHeight <= 0 || scale <= 0 || math.IsNaN(float64(scale)) || math.IsInf(float64(scale), 0) {
		return emojiTilePlan{}, false
	}
	basePad := max(float32(2), fontSize*0.15)

	padLeft := basePad
	if inkLeft := -ovLeft; inkLeft < mLeft {
		padLeft = max(padLeft, mLeft-inkLeft+1)
	}
	padTop := basePad
	if inkTop := -ovTop; inkTop < mTop {
		padTop = max(padTop, mTop-inkTop+1)
	}
	padRight := basePad
	if layoutW < 1e5 {
		if inkRight := layoutW + ovRight; inkRight > mLeft+mWidth {
			padRight = max(padRight, inkRight-(mLeft+mWidth)+1)
		}
	}
	padBottom := max(basePad, fontSize*0.25)
	if layoutH < 1e5 {
		if inkBottom := layoutH + ovBottom; inkBottom > mTop+mHeight {
			padBottom = max(padBottom, inkBottom-(mTop+mHeight)+1)
		}
	}

	// Snap left/top padding to whole device pixels so the logical origin aligns
	// cleanly inside the tile.
	padLeft = float32(math.Ceil(float64(padLeft*scale))) / scale
	padTop = float32(math.Ceil(float64(padTop*scale))) / scale

	wPx := math.Ceil(float64((mWidth + padLeft + padRight) * scale))
	hPx := math.Ceil(float64((mHeight + padTop + padBottom) * scale))
	if wPx <= 0 || hPx <= 0 || wPx > emojiAtlasMaxTile || hPx > emojiAtlasMaxTile {
		return emojiTilePlan{}, false
	}
	return emojiTilePlan{
		padLeft: padLeft,
		padTop:  padTop,
		w:       uint32(wPx),
		h:       uint32(hPx),
	}, true
}

// decideEmojiBake reports whether a cache miss should synchronously bake a
// COLRv1 tile on the current frame rather than drawing fast COLRv0 and
// deferring the COLRv1 bake to a later resting frame.
func decideEmojiBake(scrolling bool, budget, used time.Duration) bool {
	if budget <= 0 {
		return true
	}
	if scrolling {
		return false
	}
	return used < budget
}

// emojiAtlasPageMeta tracks shelf-packing state and LRU metadata for one page.
type emojiAtlasPageMeta struct {
	scale   float32
	nextX   uint32
	nextY   uint32
	rowH    uint32
	lastUse uint64
	keys    []emojiAtlasKey
}

func (p *emojiAtlasPageMeta) tryPack(w, h, pageSize, gutter uint32) (x, y uint32, ok bool) {
	pw, ph := w+gutter, h+gutter
	if pw > pageSize || ph > pageSize {
		return 0, 0, false
	}
	if p.nextX+pw > pageSize {
		p.nextX = 0
		p.nextY += p.rowH
		p.rowH = 0
	}
	if p.nextY+ph > pageSize {
		return 0, 0, false
	}
	x, y = p.nextX, p.nextY
	p.nextX += pw
	if ph > p.rowH {
		p.rowH = ph
	}
	return x, y, true
}

func (p *emojiAtlasPageMeta) reset(scale float32) {
	p.scale = scale
	p.nextX = 0
	p.nextY = 0
	p.rowH = 0
	p.keys = p.keys[:0]
}

// emojiAtlasIndex manages shelf packing and page-level LRU eviction across
// bounded atlas pages without any platform dependencies.
type emojiAtlasIndex struct {
	pageSize uint32
	maxPages int
	gutter   uint32
	tick     uint64
	entries  map[emojiAtlasKey]emojiAtlasSlot
	pages    []emojiAtlasPageMeta
}

func newEmojiAtlasIndex(pageSize uint32, maxPages int, gutter uint32) emojiAtlasIndex {
	return emojiAtlasIndex{
		pageSize: pageSize,
		maxPages: maxPages,
		gutter:   gutter,
		entries:  map[emojiAtlasKey]emojiAtlasSlot{},
	}
}

func (idx *emojiAtlasIndex) lookup(key emojiAtlasKey) (emojiAtlasSlot, bool) {
	slot, ok := idx.entries[key]
	if ok && slot.page >= 0 && slot.page < len(idx.pages) {
		idx.tick++
		idx.pages[slot.page].lastUse = idx.tick
	}
	return slot, ok
}

// emojiAtlasAlloc describes the storage action the GPU layer must take for a
// newly allocated tile slot.
type emojiAtlasAlloc struct {
	slot        emojiAtlasSlot
	createPage  bool // allocate a brand-new GPU bitmap for slot.page
	clearPage   bool // reuse existing GPU bitmap for slot.page after clearing it
	recreateBMP bool // existing GPU bitmap had a different DPI scale
}

func (idx *emojiAtlasIndex) allocate(key emojiAtlasKey, scale float32, plan emojiTilePlan) (emojiAtlasAlloc, bool) {
	if plan.w == 0 || plan.h == 0 || plan.w+idx.gutter > idx.pageSize || plan.h+idx.gutter > idx.pageSize {
		return emojiAtlasAlloc{}, false
	}
	if slot, ok := idx.lookup(key); ok {
		return emojiAtlasAlloc{slot: slot}, true
	}
	// Try existing pages matching scale, preferring the most recently added page.
	for i := len(idx.pages) - 1; i >= 0; i-- {
		if idx.pages[i].scale != scale {
			continue
		}
		if x, y, ok := idx.pages[i].tryPack(plan.w, plan.h, idx.pageSize, idx.gutter); ok {
			idx.tick++
			idx.pages[i].lastUse = idx.tick
			idx.pages[i].keys = append(idx.pages[i].keys, key)
			slot := emojiAtlasSlot{page: i, x: x, y: y, w: plan.w, h: plan.h, padLeft: plan.padLeft, padTop: plan.padTop}
			idx.entries[key] = slot
			return emojiAtlasAlloc{slot: slot}, true
		}
	}
	// Allocate a new page if below maxPages.
	if len(idx.pages) < idx.maxPages {
		i := len(idx.pages)
		idx.pages = append(idx.pages, emojiAtlasPageMeta{scale: scale})
		x, y, ok := idx.pages[i].tryPack(plan.w, plan.h, idx.pageSize, idx.gutter)
		if !ok {
			idx.pages = idx.pages[:i]
			return emojiAtlasAlloc{}, false
		}
		idx.tick++
		idx.pages[i].lastUse = idx.tick
		idx.pages[i].keys = append(idx.pages[i].keys, key)
		slot := emojiAtlasSlot{page: i, x: x, y: y, w: plan.w, h: plan.h, padLeft: plan.padLeft, padTop: plan.padTop}
		idx.entries[key] = slot
		return emojiAtlasAlloc{slot: slot, createPage: true}, true
	}
	// Evict the least-recently-used page and reuse its slot.
	victim := 0
	for i := 1; i < len(idx.pages); i++ {
		if idx.pages[i].lastUse < idx.pages[victim].lastUse {
			victim = i
		}
	}
	oldScale := idx.pages[victim].scale
	for _, oldKey := range idx.pages[victim].keys {
		delete(idx.entries, oldKey)
	}
	idx.pages[victim].reset(scale)
	x, y, ok := idx.pages[victim].tryPack(plan.w, plan.h, idx.pageSize, idx.gutter)
	if !ok {
		return emojiAtlasAlloc{}, false
	}
	idx.tick++
	idx.pages[victim].lastUse = idx.tick
	idx.pages[victim].keys = append(idx.pages[victim].keys, key)
	slot := emojiAtlasSlot{page: victim, x: x, y: y, w: plan.w, h: plan.h, padLeft: plan.padLeft, padTop: plan.padTop}
	idx.entries[key] = slot
	return emojiAtlasAlloc{
		slot:        slot,
		clearPage:   oldScale == scale,
		recreateBMP: oldScale != scale,
	}, true
}

func (idx *emojiAtlasIndex) reset() {
	clear(idx.entries)
	idx.pages = idx.pages[:0]
	idx.tick = 0
}
