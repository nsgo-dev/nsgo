package apple

import (
	"math"
	"slices"
	"time"
)

const (
	// shadowMaxElements caps path complexity: longer paths blur directly.
	shadowMaxElements = 256
	// shadowMaxEntries and shadowMaxPixels bound cached blurred shadow masks.
	shadowMaxEntries = 128
	shadowMaxPixels  = 8 << 20
	// shadowMaxExact and shadowMaxExactPixels bound exact-length expanded masks.
	shadowMaxExact       = 512
	shadowMaxExactPixels = 8 << 20
	// shadowMaxSide caps the shortened shadow image side in device pixels.
	shadowMaxSide = 1024.0
	// shadowWholePixelBlur is the blur radius in device pixels from which
	// masks snap to whole pixels instead of quarter pixels.
	shadowWholePixelBlur = 24.0
	// shadowInUse protects recently drawn masks from eviction.
	shadowInUse = 250 * time.Millisecond
	// shadowIdle is how long an unused mask stays before SweepCanvasShadows drops it.
	shadowIdle = time.Second
	// shadowSweepEvery throttles SweepCanvasShadows checks.
	shadowSweepEvery = 250 * time.Millisecond
	// shadowUnit quantizes path coordinates in 1/64 device pixels.
	shadowUnit = 64.0
)

// Core Graphics CGPathElementType values.
const (
	shadowPathMoveTo  int32 = 0
	shadowPathLineTo  int32 = 1
	shadowPathQuadTo  int32 = 2
	shadowPathCurveTo int32 = 3
	shadowPathClose   int32 = 4
)

type shadowPoint struct {
	X, Y float64
}

type shadowElement struct {
	Kind   int32
	Points [3]shadowPoint
}

func (e shadowElement) pointCount() int {
	switch e.Kind {
	case shadowPathMoveTo, shadowPathLineTo:
		return 1
	case shadowPathQuadTo:
		return 2
	case shadowPathCurveTo:
		return 3
	default:
		return 0
	}
}

type shadowBand struct {
	Start   int32
	End     int32
	Len     int32
	Shift   int32
	Removed uint32
}

type shadowMeta struct {
	evenOdd bool
	blur    int32
	quarter [2]uint8
	banded  [2]bool
}

type shadowShape struct {
	origin  [2]float64
	size    [2]float64
	blur    int32
	margin  float64
	quarter [2]uint8
	at      [2]float64
	bands   [2]shadowBand
	hasBand [2]bool
}

func (s *shadowShape) quarterAt(axis int) float64 {
	return float64(s.quarter[axis]) / 4.0
}

func (s *shadowShape) canonical(p shadowPoint) shadowPoint {
	var out [2]float64
	coords := [2]float64{p.X, p.Y}
	for axis := range 2 {
		v := coords[axis]
		if s.hasBand[axis] {
			b := s.bands[axis]
			u := shadowUnits(v, s.origin[axis])
			if u >= b.End {
				v -= float64(b.Shift) / shadowUnit
			} else if u > b.Start {
				v = s.origin[axis] + float64(b.Start)/shadowUnit
			}
		}
		out[axis] = v
	}
	return shadowPoint{X: out[0], Y: out[1]}
}

type shadowSegment struct {
	lo, hi    int32
	straight  bool
	across    int32
	direction int32
}

type shadowCrossing struct {
	across    int32
	direction int32
}

type shadowBandScratch struct {
	values   []int32
	segments []shadowSegment
	crossing []shadowCrossing
	previous []shadowCrossing
}

type shadowScratch struct {
	elements []shadowElement
	band     shadowBandScratch
	key      []int32
}

func shadowMargin(blur float64) float64 {
	return math.Ceil(blur*1.5) + 2.0
}

// shadowPhase snaps at to the nearest 1/steps of a pixel, returning the
// integer pixel floor and quarter-pixel phase (0..3).
func shadowPhase(at, steps float64) (float64, uint8) {
	snapped := math.Round(at*steps) / steps
	pixel := math.Floor(snapped)
	q := uint8(math.Round((snapped - pixel) * 4.0))
	if q >= 4 {
		pixel += 1.0
		q = 0
	}
	return pixel, q
}

func shadowCoord(p shadowPoint, axis int) float64 {
	if axis == 0 {
		return p.X
	}
	return p.Y
}

func shadowUnits(v, origin float64) int32 {
	return int32(math.Round((v - origin) * shadowUnit))
}

func shadowShifted(v int32, b shadowBand, has bool) int32 {
	if !has {
		return v
	}
	if v >= b.End {
		return v - b.Shift
	}
	if v > b.Start {
		return b.Start
	}
	return v
}

func shadowSignum(v int32) int32 {
	if v > 0 {
		return 1
	}
	if v < 0 {
		return -1
	}
	return 0
}

func shadowDivEuclid(a, b int32) int32 {
	q := a / b
	r := a % b
	if r < 0 {
		if b > 0 {
			q--
		} else {
			q++
		}
	}
	return q
}

// shadowShorten shortens a straight-sided band [start, end] (in 1/64 px) to
// minLen plus a whole number of steps (steps per pixel, rounded half to even)
// so the far end lands within half a step of its true place, counting errUnits.
func shadowShorten(start, end, minLen, errUnits, steps int32) (shadowBand, bool) {
	const unit = int32(shadowUnit)
	excess := end - start - minLen
	target := excess + errUnits
	removed := shadowDivEuclid(target, unit)
	scaled := (target - removed*unit) * steps
	kept, rest := scaled/unit, scaled%unit
	if rest*2 > unit || (rest*2 == unit && kept%2 == 1) {
		kept++
	}
	if kept >= steps {
		removed++
		kept = 0
	}
	keptUnits := kept * unit / steps
	if removed < 1 {
		return shadowBand{}, false
	}
	return shadowBand{
		Start:   start,
		End:     end,
		Len:     minLen + keptUnits,
		Shift:   excess - keptUnits,
		Removed: uint32(removed),
	}, true
}

func shadowVisitSegments(elements []shadowElement, visit func(line bool, pts []shadowPoint) bool) {
	var start, current shadowPoint
	open := false
	var buf [4]shadowPoint
	for _, e := range elements {
		buf[0] = current
		switch e.Kind {
		case shadowPathMoveTo:
			if open {
				buf[1] = start
				if !visit(true, buf[:2]) {
					return
				}
			}
			open = false
			start = e.Points[0]
			current = start
		case shadowPathClose:
			buf[1] = start
			if !visit(true, buf[:2]) {
				return
			}
			open = false
			current = start
		default:
			n := e.pointCount()
			if n == 0 {
				continue
			}
			copy(buf[1:1+n], e.Points[:n])
			line := e.Kind == shadowPathLineTo
			if !visit(line, buf[:1+n]) {
				return
			}
			open = true
			current = e.Points[n-1]
		}
	}
	if open {
		buf[0], buf[1] = current, start
		visit(true, buf[:2])
	}
}

// shadowFindBand finds the longest stretch along axis (>= minLen in 1/64 px)
// crossed only by straight lines parallel to axis, joining neighboring gaps
// that share the exact same crossing lines with no non-straight touch between.
func shadowFindBand(elements []shadowElement, origin [2]float64, axis int, minLen int32, sc *shadowBandScratch) (int32, int32, bool) {
	other := 1 - axis
	values := sc.values[:0]
	add := func(v int32) {
		idx, found := slices.BinarySearch(values, v)
		if !found {
			values = slices.Insert(values, idx, v)
		}
	}
	for _, e := range elements {
		if e.Kind == shadowPathMoveTo {
			add(shadowUnits(shadowCoord(e.Points[0], axis), origin[axis]))
		}
	}
	segs := sc.segments[:0]
	shadowVisitSegments(elements, func(line bool, pts []shadowPoint) bool {
		lo, hi := int32(math.MaxInt32), int32(math.MinInt32)
		for _, p := range pts {
			u := shadowUnits(shadowCoord(p, axis), origin[axis])
			if u < lo {
				lo = u
			}
			if u > hi {
				hi = u
			}
		}
		across0 := shadowUnits(shadowCoord(pts[0], other), origin[other])
		across1 := shadowUnits(shadowCoord(pts[1], other), origin[other])
		along0 := shadowUnits(shadowCoord(pts[0], axis), origin[axis])
		along1 := shadowUnits(shadowCoord(pts[1], axis), origin[axis])
		straight := line && across0 == across1
		add(lo)
		add(hi)
		segs = append(segs, shadowSegment{
			lo:        lo,
			hi:        hi,
			straight:  straight,
			across:    across0,
			direction: shadowSignum(along1 - along0),
		})
		return true
	})
	sc.values = values
	sc.segments = segs
	if len(values) < 2 || values[len(values)-1]-values[0] < minLen {
		return 0, 0, false
	}
	var bestStart, bestEnd int32
	hasBest := false
	var runStart int32
	hasRun := false
	crossing := sc.crossing[:0]
	previous := sc.previous[:0]
	for i := 0; i+1 < len(values); i++ {
		start, end := values[i], values[i+1]
		crossing = crossing[:0]
		straight := true
		for _, g := range segs {
			if g.lo <= start && g.hi >= end {
				if !g.straight {
					straight = false
					break
				}
				crossing = append(crossing, shadowCrossing{across: g.across, direction: g.direction})
			}
		}
		if !straight {
			hasRun = false
			continue
		}
		slices.SortFunc(crossing, func(a, b shadowCrossing) int {
			if a.across != b.across {
				if a.across < b.across {
					return -1
				}
				return 1
			}
			if a.direction < b.direction {
				return -1
			}
			if a.direction > b.direction {
				return 1
			}
			return 0
		})
		touched := false
		if hasRun && slices.Equal(crossing, previous) {
			for _, g := range segs {
				if !g.straight && g.lo <= start && g.hi >= start {
					touched = true
					break
				}
			}
		}
		if !hasRun || !slices.Equal(crossing, previous) || touched {
			runStart = start
			hasRun = true
		}
		crossing, previous = previous, crossing
		if end-runStart >= minLen && (!hasBest || end-runStart > bestEnd-bestStart) {
			bestStart, bestEnd, hasBest = runStart, end, true
		}
	}
	sc.crossing = crossing
	sc.previous = previous
	return bestStart, bestEnd, hasBest
}

// shadowBuildShape computes the canonical shape and quantized path key for
// sc.elements (already transformed into device pixels).
func shadowBuildShape(sc *shadowScratch, offsetX, offsetY, blur float64, allowBands bool) (shadowShape, bool) {
	elements := sc.elements
	if len(elements) == 0 {
		return shadowShape{}, false
	}
	lo := [2]float64{math.Inf(1), math.Inf(1)}
	hi := [2]float64{math.Inf(-1), math.Inf(-1)}
	for _, e := range elements {
		for _, p := range e.Points[:e.pointCount()] {
			if p.X < lo[0] {
				lo[0] = p.X
			}
			if p.Y < lo[1] {
				lo[1] = p.Y
			}
			if p.X > hi[0] {
				hi[0] = p.X
			}
			if p.Y > hi[1] {
				hi[1] = p.Y
			}
		}
	}
	if math.IsInf(lo[0], 0) || math.IsNaN(lo[0]) || math.IsInf(lo[1], 0) || math.IsNaN(lo[1]) ||
		math.IsInf(hi[0], 0) || math.IsNaN(hi[0]) || math.IsInf(hi[1], 0) || math.IsNaN(hi[1]) {
		return shadowShape{}, false
	}
	blurQ := int32(math.Round(blur * 16.0))
	margin := shadowMargin(float64(blurQ) / 16.0)
	steps := 4.0
	if blur >= shadowWholePixelBlur {
		steps = 1.0
	}
	pad := margin - 1.0
	minLen := int32((2.0*pad + 1.0) * shadowUnit)
	var quarter [2]uint8
	var at [2]float64
	var bands [2]shadowBand
	var hasBand [2]bool
	var size [2]float64
	shadowAt := [2]float64{lo[0] + offsetX, lo[1] + offsetY}
	for axis := range 2 {
		pixel, q := shadowPhase(shadowAt[axis], steps)
		quarter[axis] = q
		at[axis] = pixel - margin
		var errUnits int32
		if steps == 4.0 {
			errUnits = int32(math.Round((shadowAt[axis] - pixel - float64(q)/4.0) * shadowUnit))
		}
		if allowBands && (hi[axis]-lo[axis])*shadowUnit >= float64(minLen) {
			if bs, be, ok := shadowFindBand(elements, lo, axis, minLen, &sc.band); ok {
				if b, shortened := shadowShorten(bs, be, minLen, errUnits, int32(steps)); shortened {
					bands[axis] = b
					hasBand[axis] = true
				}
			}
		}
		shift := 0.0
		if hasBand[axis] {
			shift = float64(bands[axis].Shift) / shadowUnit
		}
		size[axis] = hi[axis] - lo[axis] - shift
		if size[axis]+2.0*margin+1.0 > shadowMaxSide {
			return shadowShape{}, false
		}
	}
	key := sc.key[:0]
	for _, e := range elements {
		key = append(key, e.Kind)
		for _, p := range e.Points[:e.pointCount()] {
			for axis := range 2 {
				key = append(key, shadowShifted(shadowUnits(shadowCoord(p, axis), lo[axis]), bands[axis], hasBand[axis]))
			}
		}
	}
	sc.key = key
	return shadowShape{
		origin:  lo,
		size:    size,
		blur:    blurQ,
		margin:  margin,
		quarter: quarter,
		at:      at,
		bands:   bands,
		hasBand: hasBand,
	}, true
}

// shadowSpans returns the 1 or 3 spans [srcStart, srcLen, dstStart, dstLen]
// for an image axis of length pixels cut at cut (< 0 for uncut) with removed
// pixels re-inserted at the cut.
func shadowSpans(length uint32, cut int32, removed uint32) ([3][4]uint32, int) {
	if cut < 0 {
		return [3][4]uint32{{0, length, 0, length}}, 1
	}
	c := uint32(cut)
	return [3][4]uint32{
		{0, c, 0, c},
		{c, 1, c, 1 + removed},
		{c + 1, length - c - 1, c + 1 + removed, length - c - 1},
	}, 3
}

// shadowStretchMaskBytes copies an 8-bit coverage mask (w x h, top row first),
// repeating column cut[0] removed[0] times and bottom-origin row cut[1]
// removed[1] times.
func shadowStretchMaskBytes(src []byte, w, h int, cut [2]int32, removed [2]uint32) []byte {
	if len(src) != w*h {
		return nil
	}
	dstW := w + int(removed[0])
	dstH := h + int(removed[1])
	out := make([]byte, 0, dstW*dstH)
	from := func(at int, c int32, rem uint32) int {
		if c < 0 {
			return at
		}
		cu, r := int(c), int(rem)
		if at > cu+r {
			return at - r
		}
		if at > cu {
			return cu
		}
		return at
	}
	for top := range dstH {
		rowIdx := h - 1 - from(dstH-1-top, cut[1], removed[1])
		row := src[rowIdx*w : rowIdx*w+w]
		if cut[0] >= 0 {
			c := int(cut[0])
			out = append(out, row[:c+1]...)
			v := row[c]
			for range removed[0] {
				out = append(out, v)
			}
			out = append(out, row[c+1:]...)
		} else {
			out = append(out, row...)
		}
	}
	return out
}

type shadowCacheAge struct {
	pixels int
	used   uint64
	usedAt time.Time
}

// shadowCacheAdmits reports whether an entry of pixels may join a cache of
// items (holding total pixels) within maxCount/maxPixels without evicting any
// entry drawn within shadowInUse.
func shadowCacheAdmits(items []shadowCacheAge, total, maxCount, maxPixels, pixels int, now time.Time) bool {
	count := len(items) + 1
	sum := total + pixels
	if count <= maxCount && sum <= maxPixels {
		return true
	}
	order := slices.Clone(items)
	slices.SortFunc(order, func(a, b shadowCacheAge) int {
		if a.used < b.used {
			return -1
		}
		if a.used > b.used {
			return 1
		}
		return 0
	})
	for _, e := range order {
		if now.Sub(e.usedAt) < shadowInUse {
			return false
		}
		count--
		sum -= e.pixels
		if count <= maxCount && sum <= maxPixels {
			return true
		}
	}
	return false
}

func shadowHashKey(path []int32, meta shadowMeta) uint64 {
	const (
		offset64 = 14695981039346656037
		prime64  = 1099511628211
	)
	h := uint64(offset64)
	mix := func(v uint64) {
		h ^= v
		h *= prime64
	}
	for _, v := range path {
		mix(uint64(uint32(v)))
	}
	var flags uint64
	if meta.evenOdd {
		flags |= 1
	}
	if meta.banded[0] {
		flags |= 2
	}
	if meta.banded[1] {
		flags |= 4
	}
	mix(uint64(uint32(meta.blur)))
	mix(uint64(meta.quarter[0]) | uint64(meta.quarter[1])<<8 | flags<<16)
	return h
}
