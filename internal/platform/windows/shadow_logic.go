package windows

import (
	"math"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

const (
	// shadowMaxBake caps a baked shadow bitmap's side in pixels; larger shadows
	// bake at a lower scale, since a blur has no fine detail to lose.
	shadowMaxBake float32 = 4096

	// outerShadowCacheMaxBytes bounds the shared baked outer-shadow bitmap cache
	// on gfx so large dynamic shadow sets never grow GPU memory unbounded.
	outerShadowCacheMaxBytes = 16 << 20
	outerShadowCacheMaxCount = 128
)

// shadowSpan is one source-to-destination slice along a single axis, in points
// from the baked bitmap's origin.
type shadowSpan struct {
	src0, src1 float32
	dst0, dst1 float32
}

// outerShadowReach returns how many points from an edge an outer shadow's
// corners, blur (3 sigma), spread, and axis offset can vary along that axis.
// Past this reach from both edges, every column (or row) of a rounded box's
// outer shadow is identical and can be stretched when drawn nine-sliced.
func outerShadowReach(radii driver.Corners, continuous bool, blur, spread, offset float32) float32 {
	grown := radii.Inset(-driver.Points(spread))
	rArr, gArr := radii.Array(), grown.Array()
	var corner float32
	for i := range rArr {
		corner = max(corner, float32(rArr[i]), float32(gArr[i]))
	}
	if continuous {
		corner *= float32(1 + driver.Smoothing)
	}
	extra := float32(math.Ceil(float64(3*blur/2))) + float32(math.Abs(float64(spread))) + 2 + corner
	return extra + float32(math.Abs(float64(offset)))
}

// compactShadowSide returns the side, at most side, of a box an outer shadow
// is baked for: a little wider than 2*reach holds every distinct column (row),
// and the difference side - compact is whole pixels at scale so both boxes
// snap identically on pixel edges.
func compactShadowSide(side, reach, scale float32) float32 {
	want := 2*reach + 4
	if side <= want+8 || scale <= 0 {
		return side
	}
	return side - float32(math.Floor(float64((side-want)*scale)))/scale
}

// shadowBakeScale returns the pixel density to bake a shadow region of width
// w by height h points, capped so neither bitmap dimension exceeds shadowMaxBake.
func shadowBakeScale(w, h, scale float32) float32 {
	if scale <= 0 {
		return 1
	}
	return min(scale, shadowMaxBake/max(w, 1), shadowMaxBake/max(h, 1))
}

// snapShadowRegion snaps the rectangle (x, y, w, h) outwards to whole pixels
// at scale, returning its origin and size in points.
func snapShadowRegion(x, y, w, h, scale float32) (rx, ry, rw, rh float32) {
	if scale <= 0 {
		return x, y, w, h
	}
	x0 := float32(math.Floor(float64(x*scale))) / scale
	y0 := float32(math.Floor(float64(y*scale))) / scale
	x1 := float32(math.Ceil(float64((x+w)*scale))) / scale
	y1 := float32(math.Ceil(float64((y+h)*scale))) / scale
	return x0, y0, x1 - x0, y1 - y0
}

// shadowSliceSpans splits a baked bitmap axis of length points (baked for a
// compact box side compact, drawn for a full box side full) into 1 span when
// uncompacted or 3 spans whose middle 1-pixel strip stretches over full-compact.
func shadowSliceSpans(length, compact, full, scale float32) ([3]shadowSpan, int) {
	var out [3]shadowSpan
	grow := full - compact
	if grow <= 0 || scale <= 0 {
		out[0] = shadowSpan{0, length, 0, length}
		return out, 1
	}
	mid := float32(math.Floor(float64((length/2)*scale))) / scale
	one := 1 / scale
	if mid <= 0 || mid+one >= length {
		out[0] = shadowSpan{0, length, 0, length + grow}
		return out, 1
	}
	out[0] = shadowSpan{0, mid, 0, mid}
	out[1] = shadowSpan{mid, mid + one, mid, mid + one + grow}
	out[2] = shadowSpan{mid + one, length, mid + one + grow, length + grow}
	return out, 3
}

// outerShadowPlan holds the compact box size, snapped bake region, and bake
// scale for an outer box shadow.
type outerShadowPlan struct {
	cw, ch     float32
	rx, ry     float32
	rw, rh     float32
	bakeScale  float32
	pxW, pxH   uint32
	nineSliced bool
	ok         bool
}

// planOuterShadow computes the compact bake geometry for an outer box shadow
// of a fw×fh box. ok is false when the shadow shape collapses to empty.
func planOuterShadow(fw, fh float32, radii driver.Corners, continuous bool, sh driver.BoxShadow, scale float32) outerShadowPlan {
	dx, dy := float32(sh.Offset.X), float32(sh.Offset.Y)
	blur := max(float32(sh.Blur), 0)
	spread := float32(sh.Spread)
	reachX := outerShadowReach(radii, continuous, blur, spread, dx)
	reachY := outerShadowReach(radii, continuous, blur, spread, dy)
	cw := compactShadowSide(fw, reachX, scale)
	ch := compactShadowSide(fh, reachY, scale)
	shapeW := cw + 2*spread
	shapeH := ch + 2*spread
	if shapeW <= 0 || shapeH <= 0 {
		return outerShadowPlan{}
	}
	sigma := blur / 2
	e := float32(math.Ceil(float64(3 * sigma)))
	rx0, ry0 := dx-spread-e, dy-spread-e
	rw0, rh0 := shapeW+2*e, shapeH+2*e
	bs := shadowBakeScale(rw0, rh0, scale)
	rx, ry, rw, rh := snapShadowRegion(rx0, ry0, rw0, rh0, bs)
	pxW := uint32(max(math.Round(float64(rw*bs)), 1))
	pxH := uint32(max(math.Round(float64(rh*bs)), 1))
	return outerShadowPlan{
		cw:         cw,
		ch:         ch,
		rx:         rx,
		ry:         ry,
		rw:         rw,
		rh:         rh,
		bakeScale:  bs,
		pxW:        pxW,
		pxH:        pxH,
		nineSliced: cw != fw || ch != fh,
		ok:         true,
	}
}
