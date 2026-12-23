// Package text holds core's internal text measurement cache, per-commit shared
// prepared text cache, cross-commit shared layout cache, and layout-hash
// helpers. It belongs to core's text subsystem and depends only on
// internal/driver, with no package initializers.
package text

import (
	"hash/maphash"
	"math"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

const (
	// MeasureCacheSize is the maximum number of size entries kept in each
	// generation of a MeasureCache.
	MeasureCacheSize = 1024
	// SharedPreparedSize is the maximum number of per-commit shared prepared
	// texts kept in each generation of a MeasureCache.
	SharedPreparedSize = 128
	// LaidCacheSize is the maximum number of cross-commit final text layouts
	// kept in each generation of a MeasureCache.
	LaidCacheSize = 512
)

// PreparedLease ref-counts one driver.PreparedText shared across equal text
// nodes on the single engine goroutine.
type PreparedLease struct {
	p    driver.PreparedText
	refs int
}

// NewPreparedLease wraps p with an initial reference count of 1.
func NewPreparedLease(p driver.PreparedText) *PreparedLease {
	if p == nil {
		return nil
	}
	return &PreparedLease{p: p, refs: 1}
}

// Prepared returns the underlying driver.PreparedText.
func (l *PreparedLease) Prepared() driver.PreparedText {
	if l == nil {
		return nil
	}
	return l.p
}

// Retain increments l's reference count and returns l.
func (l *PreparedLease) Retain() *PreparedLease {
	if l == nil {
		return nil
	}
	l.refs++
	return l
}

// Release decrements l's reference count and releases the underlying
// PreparedText once no owners remain.
func (l *PreparedLease) Release() {
	if l == nil {
		return
	}
	l.refs--
	if l.refs <= 0 && l.p != nil {
		l.p.Release()
		l.p = nil
	}
}

type sharedPreparedEntry struct {
	text  driver.AttributedText
	lease *PreparedLease
}

type laidKey struct {
	hash   uint64
	width  uint32
	height uint32
}

type laidEntry struct {
	text   driver.AttributedText
	layout driver.SharedTextLayout
}

// MeasureCache is what texts measured, per engine, as NSH's MeasureCache:
// sizes keyed by a hash of what lays a text out (its colors left out) and
// the width it wraps at, per-commit shared PreparedTexts (two generations of
// SharedPreparedSize), and cross-commit final TextLayouts (two generations of
// LaidCacheSize).
type MeasureCache struct {
	// Batcher, when the engine is one, measures the words of a text together.
	Batcher driver.TextBatcher

	seed     maphash.Seed
	now, old map[measureKey]driver.Size

	sharedNow, sharedOld map[uint64]sharedPreparedEntry
	laidNow, laidOld     map[laidKey]laidEntry

	// Counters for core.WorkCounts (never reset by Clear).
	Measures     uint64
	Hits         uint64
	Prepares     uint64
	PreparedHits uint64
	LaidShared   uint64

	// Timing controls whether text engine calls accumulate into Typeset
	// for core.CommitPhases.Text.
	Timing  bool
	Typeset time.Duration
}

// RecordTypeset adds d to the accumulated typesetting duration when Timing is enabled.
func (c *MeasureCache) RecordTypeset(d time.Duration) {
	if c.Timing {
		c.Typeset += d
	}
}

// TakeTypeset returns and resets the accumulated typesetting duration.
func (c *MeasureCache) TakeTypeset() time.Duration {
	d := c.Typeset
	c.Typeset = 0
	return d
}

// measureKey is a text's layout hash and a width; Auto is a NaN, which no
// map can key on, so it has a flag of its own.
type measureKey struct {
	text  uint64
	width float32
	auto  bool
}

// NewMeasureCache returns an empty MeasureCache with a fresh hash seed.
func NewMeasureCache() MeasureCache {
	return MeasureCache{
		seed:      maphash.MakeSeed(),
		now:       map[measureKey]driver.Size{},
		old:       map[measureKey]driver.Size{},
		sharedNow: map[uint64]sharedPreparedEntry{},
		sharedOld: map[uint64]sharedPreparedEntry{},
		laidNow:   map[laidKey]laidEntry{},
		laidOld:   map[laidKey]laidEntry{},
	}
}

// Len returns the total number of cached measurements across both generations.
func (c *MeasureCache) Len() int {
	return len(c.now) + len(c.old)
}

// SharedPreparedLen returns the total number of shared prepared texts currently held.
func (c *MeasureCache) SharedPreparedLen() int {
	return len(c.sharedNow) + len(c.sharedOld)
}

// LaidLen returns the total number of cached final text layouts currently held.
func (c *MeasureCache) LaidLen() int {
	return len(c.laidNow) + len(c.laidOld)
}

// Clear drops all cached sizes, shared prepared texts, and kept final layouts,
// releasing all retained references while keeping cumulative counters intact.
func (c *MeasureCache) Clear() {
	clear(c.now)
	clear(c.old)
	c.ClearSharedPrepared()
	c.ClearLaid()
}

// ClearSharedPrepared releases all per-commit shared prepared texts.
func (c *MeasureCache) ClearSharedPrepared() {
	for k, e := range c.sharedNow {
		e.lease.Release()
		delete(c.sharedNow, k)
	}
	for k, e := range c.sharedOld {
		e.lease.Release()
		delete(c.sharedOld, k)
	}
}

// ClearLaid releases all cached cross-commit final text layouts.
func (c *MeasureCache) ClearLaid() {
	for k, e := range c.laidNow {
		e.layout.Release()
		delete(c.laidNow, k)
	}
	for k, e := range c.laidOld {
		e.layout.Release()
		delete(c.laidOld, k)
	}
}

func textsMatch(a, b *driver.AttributedText, colorsFromText bool) bool {
	if colorsFromText {
		return a.SameButColors(b)
	}
	return a.Equal(b)
}

// GetSharedPrepared returns a retained PreparedLease for an equal text cached
// during the current commit, or nil on a miss.
func (c *MeasureCache) GetSharedPrepared(hash uint64, at *driver.AttributedText, colorsFromText bool) *PreparedLease {
	if e, ok := c.sharedNow[hash]; ok {
		if !textsMatch(&e.text, at, colorsFromText) {
			return nil
		}
		c.PreparedHits++
		return e.lease.Retain()
	}
	e, ok := c.sharedOld[hash]
	if !ok {
		return nil
	}
	if !textsMatch(&e.text, at, colorsFromText) {
		return nil
	}
	delete(c.sharedOld, hash)
	c.PreparedHits++
	lease := e.lease.Retain()
	c.insertSharedEntry(hash, e)
	return lease
}

// PutSharedPrepared retains lease in the per-commit shared prepared cache.
func (c *MeasureCache) PutSharedPrepared(hash uint64, at *driver.AttributedText, lease *PreparedLease) {
	if lease == nil {
		return
	}
	c.insertSharedEntry(hash, sharedPreparedEntry{
		text:  *at,
		lease: lease.Retain(),
	})
}

func (c *MeasureCache) insertSharedEntry(hash uint64, entry sharedPreparedEntry) {
	if c.sharedNow == nil {
		c.sharedNow = map[uint64]sharedPreparedEntry{}
		c.sharedOld = map[uint64]sharedPreparedEntry{}
	}
	if prev, exists := c.sharedNow[hash]; exists {
		prev.lease.Release()
		c.sharedNow[hash] = entry
		return
	}
	if len(c.sharedNow) >= SharedPreparedSize {
		for k, e := range c.sharedOld {
			e.lease.Release()
			delete(c.sharedOld, k)
		}
		c.sharedOld, c.sharedNow = c.sharedNow, c.sharedOld
	}
	c.sharedNow[hash] = entry
}

func makeLaidKey(hash uint64, size driver.Size) laidKey {
	return laidKey{
		hash:   hash,
		width:  math.Float32bits(float32(size.Width)),
		height: math.Float32bits(float32(size.Height)),
	}
}

// LaidOut returns a retained SharedTextLayout cached for (hash, size) when the
// stored text matches at (exact equality, or ignoring colors when
// colorsFromText is true; decorations are always compared).
func (c *MeasureCache) LaidOut(hash uint64, size driver.Size, at *driver.AttributedText, colorsFromText bool) driver.SharedTextLayout {
	k := makeLaidKey(hash, size)
	if e, ok := c.laidNow[k]; ok {
		if !textsMatch(&e.text, at, colorsFromText) {
			return nil
		}
		c.LaidShared++
		e.layout.Retain()
		return e.layout
	}
	e, ok := c.laidOld[k]
	if !ok {
		return nil
	}
	if !textsMatch(&e.text, at, colorsFromText) {
		return nil
	}
	delete(c.laidOld, k)
	c.LaidShared++
	e.layout.Retain()
	c.insertLaidEntry(k, e)
	return e.layout
}

// HasLaid reports whether the cross-commit final layout cache already holds a
// layout matching (hash, size, at), without retaining it or incrementing
// LaidShared.
func (c *MeasureCache) HasLaid(hash uint64, size driver.Size, at *driver.AttributedText, colorsFromText bool) bool {
	k := makeLaidKey(hash, size)
	if e, ok := c.laidNow[k]; ok {
		return textsMatch(&e.text, at, colorsFromText)
	}
	if e, ok := c.laidOld[k]; ok {
		return textsMatch(&e.text, at, colorsFromText)
	}
	return false
}

// PutLaid retains layout in the cross-commit final layout cache under (hash, size).
func (c *MeasureCache) PutLaid(hash uint64, size driver.Size, at *driver.AttributedText, layout driver.SharedTextLayout) {
	if layout == nil {
		return
	}
	layout.Retain()
	c.insertLaidEntry(makeLaidKey(hash, size), laidEntry{
		text:   *at,
		layout: layout,
	})
}

func (c *MeasureCache) insertLaidEntry(k laidKey, entry laidEntry) {
	if c.laidNow == nil {
		c.laidNow = map[laidKey]laidEntry{}
		c.laidOld = map[laidKey]laidEntry{}
	}
	// Overwriting an entry already in the current generation does not rotate
	// generations, so ticking tables updating the same keys keep warm entries.
	if prev, exists := c.laidNow[k]; exists {
		prev.layout.Release()
		c.laidNow[k] = entry
		return
	}
	if len(c.laidNow) >= LaidCacheSize {
		for ok, oe := range c.laidOld {
			oe.layout.Release()
			delete(c.laidOld, ok)
		}
		c.laidOld, c.laidNow = c.laidNow, c.laidOld
	}
	c.laidNow[k] = entry
}

// Has reports whether the cache already holds a measurement for (text, width).
func (c *MeasureCache) Has(text uint64, width driver.Points) bool {
	k := measureKey{text: text}
	if width.IsAuto() {
		k.auto = true
	} else {
		k.width = float32(width)
	}
	if _, ok := c.now[k]; ok {
		return true
	}
	_, ok := c.old[k]
	return ok
}

// Put stores a precomputed measurement for (text, width).
func (c *MeasureCache) Put(text uint64, width driver.Points, size driver.Size) {
	k := measureKey{text: text}
	if width.IsAuto() {
		k.auto = true
	} else {
		k.width = float32(width)
	}
	c.put(k, size)
}

// Size returns what p, prepared from a text of layout hash text, measures
// wrapped at width.
func (c *MeasureCache) Size(text uint64, p driver.PreparedText, width driver.Points) driver.Size {
	return c.SizeWith(text, width, func() driver.PreparedText { return p })
}

// SizeWith returns the cached measurement for (text, width), calling prepare
// only on a cache miss so texts whose measurement is already cached avoid
// preparing a fresh PreparedText.
func (c *MeasureCache) SizeWith(text uint64, width driver.Points, prepare func() driver.PreparedText) driver.Size {
	k := measureKey{text: text}
	if width.IsAuto() {
		k.auto = true
	} else {
		k.width = float32(width)
	}
	if s, ok := c.now[k]; ok {
		c.Hits++
		return s
	}
	s, ok := c.old[k]
	if ok {
		c.Hits++
	} else {
		p := prepare()
		if p == nil {
			return driver.Size{}
		}
		c.Measures++
		if c.Timing {
			started := time.Now()
			s = p.Measure(width)
			c.Typeset += time.Since(started)
		} else {
			s = p.Measure(width)
		}
	}
	c.put(k, s)
	return s
}

func (c *MeasureCache) put(k measureKey, s driver.Size) {
	if c.now == nil {
		c.now = map[measureKey]driver.Size{}
		c.old = map[measureKey]driver.Size{}
	}
	if len(c.now) >= MeasureCacheSize {
		if _, exists := c.now[k]; !exists {
			c.old, c.now = c.now, c.old
			clear(c.now)
		}
	}
	c.now[k] = s
}

// Words returns how wide each of words measures unwrapped, asking the Batcher
// for those not in the cache in one batch.
func (c *MeasureCache) Words(engine driver.TextEngine, words []driver.AttributedText) []driver.Points {
	widths := make([]driver.Points, len(words))
	var reqs []driver.TextMeasureRequest
	var asked []int // the word of each request
	hashes := make([]uint64, len(words))
	first := map[uint64]int{}
	for i := range words {
		h := c.Hash(&words[i])
		hashes[i] = h
		if _, ok := first[h]; ok {
			continue
		}
		first[h] = i
		if c.Has(h, driver.Auto) {
			widths[i] = c.Size(h, nil, driver.Auto).Width
			continue
		}
		reqs = append(reqs, driver.TextMeasureRequest{Prepared: engine.Prepare(&words[i]), MaxWidth: driver.Auto})
		asked = append(asked, i)
	}
	if len(reqs) > 0 {
		sizes, completed := c.Batcher.MeasureBatch(reqs)
		for k, r := range reqs {
			i := asked[k]
			if k < completed {
				c.Put(hashes[i], driver.Auto, sizes[k])
				widths[i] = sizes[k].Width
			} else {
				widths[i] = c.Size(hashes[i], r.Prepared, driver.Auto).Width
			}
			r.Prepared.Release()
		}
	}
	for i, h := range hashes {
		widths[i] = widths[first[h]]
	}
	return widths
}

// Word returns how wide at measures unwrapped, preparing it only
// when the cache has not measured it. at is one word of a larger
// text, spans and attachments included, and the hash covers them.
func (c *MeasureCache) Word(engine driver.TextEngine, at *driver.AttributedText) driver.Points {
	h := c.Hash(at)
	k := measureKey{text: h, auto: true}
	if s, ok := c.now[k]; ok {
		c.Hits++
		return s.Width
	}
	s, ok := c.old[k]
	if ok {
		c.Hits++
	} else {
		c.Prepares++
		c.Measures++
		if c.Timing {
			started := time.Now()
			p := engine.Prepare(at)
			s = p.Measure(driver.Auto)
			p.Release()
			c.Typeset += time.Since(started)
		} else {
			p := engine.Prepare(at)
			s = p.Measure(driver.Auto)
			p.Release()
		}
	}
	c.put(k, s)
	return s.Width
}

// Hash is the layout hash of at: what measuring it depends on, which is
// all of it but its colors and shadow.
func (c *MeasureCache) Hash(at *driver.AttributedText) uint64 {
	return Hash(c.seed, at)
}

// Hash is the layout hash of at under seed: what measuring it depends on,
// which is all of it but its colors and shadow.
func Hash(seed maphash.Seed, at *driver.AttributedText) uint64 {
	var h maphash.Hash
	h.SetSeed(seed)
	h.WriteString(at.Text)
	writeStyle(&h, at.Style)
	var b [8]byte
	word := func(v uint64) {
		for i := range b {
			b[i] = byte(v >> (8 * i))
		}
		h.Write(b[:])
	}
	word(uint64(at.MaxLines))
	word(uint64(at.Ellipsize))
	word(uint64(len(at.Spans)))
	for _, sp := range at.Spans {
		word(uint64(sp.Start))
		word(uint64(sp.End))
		writeStyle(&h, sp.Style)
	}
	word(uint64(len(at.Attachments)))
	for _, a := range at.Attachments {
		word(uint64(a.Offset))
		word(uint64(math.Float32bits(float32(a.Size.Width)))<<32 | uint64(math.Float32bits(float32(a.Size.Height))))
		word(uint64(a.Align) | uint64(math.Float32bits(float32(a.Descent)))<<32)
	}
	return h.Sum64()
}

// writeStyle writes what of s lays text out: all of it but its colors.
func writeStyle(h *maphash.Hash, s driver.TextStyle) {
	k := driver.TextStyleKeyOf(s)
	k.Color, k.DecorationColor = 0, 0
	maphash.WriteComparable(h, k)
}
