package driver

import "math"

// ScrollHandoff shares one drag along an axis between an inner scroll view and
// an outer scroll view around it, for toolkits such as UIKit that keep a drag
// on the inner view once its pan begins.
//
// The inner view moves while it can; a drag that starts at or reaches its edge
// moves the outer view by the excess. Turning back returns the outer view to
// where the drag began first, then moves the inner view away from its edge.
// Without room in the outer view in that direction, the inner view keeps the
// drag and rubber-bands. On release, Release computes where the outer view
// glides using ScrollBehavior.SnapTarget so pages and snap points hold.
//
// Offsets and deltas (innerBy, outerBy) are expressed in each view's own offset
// coordinates (positive grows the offset). When one view is mirrored against
// the other, innerBy and outerBy have opposite signs.

const scrollHandoffEpsilon float32 = 0.01

// ScrollRange is the valid offset interval along one axis of a scroll view.
type ScrollRange struct {
	Min Points
	Max Points
}

// NewScrollRange returns [min, max], collapsing to [min, min] when max < min
// (content shorter than the viewport).
func NewScrollRange(minVal, maxVal Points) ScrollRange {
	if maxVal < minVal {
		maxVal = minVal
	}
	return ScrollRange{Min: minVal, Max: maxVal}
}

// Clamp returns at bounded to r.
func (r ScrollRange) Clamp(at Points) Points {
	return Points(r.limit(float32(at)))
}

func (r ScrollRange) limit(at float32) float32 {
	if at < float32(r.Min) {
		return float32(r.Min)
	}
	if at > float32(r.Max) {
		return float32(r.Max)
	}
	return at
}

func (r ScrollRange) room(at, by float32) bool {
	return (by > 0 && at < float32(r.Max)-scrollHandoffEpsilon) ||
		(by < 0 && at > float32(r.Min)+scrollHandoffEpsilon)
}

// ScrollHandoffMove is the pair of offsets a backend applies when the outer
// view participates in a drag step.
type ScrollHandoffMove struct {
	Inner      Points
	Outer      Points
	OuterBegan bool
}

// ScrollHandoff tracks one nested drag from begin through release.
type ScrollHandoff struct {
	anchor     float32
	innerAt    float32
	held       bool
	heldEdge   float32
	heldOuter  float32
	movedOuter bool
}

// NewScrollHandoff starts tracking a nested drag with the views at innerAt and
// outerAt along their shared axis.
func NewScrollHandoff(innerAt, outerAt Points) ScrollHandoff {
	return ScrollHandoff{
		anchor:  float32(outerAt),
		innerAt: float32(innerAt),
	}
}

// MovedOuter reports whether the outer scroll view moved during this drag.
func (h *ScrollHandoff) MovedOuter() bool { return h.movedOuter }

// HoldsOuter reports whether the outer scroll view currently owns the drag
// while the inner scroll view is held at its edge.
func (h *ScrollHandoff) HoldsOuter() bool { return h.held }

// Moved advances the drag by innerBy / outerBy. innerNow is where the toolkit
// moved the inner view for this step; outerAt is the outer view's current
// offset (ignored while HoldsOuter is true, since the last handoff offset wins
// over any toolkit rubber-band bleed). Returns (move, true) when the backend
// should override both offsets, or (zero, false) to leave the toolkit's move.
func (h *ScrollHandoff) Moved(
	innerNow, innerBy, outerBy Points,
	inner ScrollRange,
	outerAt Points,
	outer ScrollRange,
) (ScrollHandoffMove, bool) {
	inNext, outNext, ok := h.step(float32(innerBy), float32(outerBy), inner, float32(outerAt), outer)
	if !ok {
		h.innerAt = float32(innerNow)
		return ScrollHandoffMove{}, false
	}
	h.innerAt = inNext
	began := !h.movedOuter && float32(math.Abs(float64(outNext-h.anchor))) > scrollHandoffEpsilon
	if began {
		h.movedOuter = true
	}
	return ScrollHandoffMove{
		Inner:      Points(inNext),
		Outer:      Points(outNext),
		OuterBegan: began,
	}, true
}

func (h *ScrollHandoff) step(
	innerBy, outerBy float32,
	inner ScrollRange,
	outerAt float32,
	outer ScrollRange,
) (float32, float32, bool) {
	if h.held {
		shift := h.heldOuter - h.anchor
		to := h.heldOuter + outerBy
		if (to-h.anchor)*shift > 0 {
			to = outer.limit(to)
			h.heldOuter = to
			return h.heldEdge, to, true
		}
		// Returned past where the outer view began: apply the excess to the inner view.
		edge := h.heldEdge
		h.held = false
		var rest float32
		if float32(math.Abs(float64(outerBy))) > scrollHandoffEpsilon {
			rest = (to - h.anchor) * innerBy / outerBy
		}
		return inner.limit(edge + rest), h.anchor, true
	}
	// If already past an edge (e.g. still rubber-banding from a prior fling),
	// any movement further out is excess; moving back inside stays with the toolkit.
	from := h.innerAt
	to := from + innerBy
	var edge, past float32
	switch {
	case innerBy > 0 && to > float32(inner.Max):
		edge = float32(inner.Max)
		past = to - max(float32(inner.Max), from)
	case innerBy < 0 && to < float32(inner.Min):
		edge = float32(inner.Min)
		past = to - min(float32(inner.Min), from)
	default:
		return 0, 0, false
	}
	var outerPart float32
	if float32(math.Abs(float64(innerBy))) > scrollHandoffEpsilon {
		outerPart = past * outerBy / innerBy
	}
	if !outer.room(outerAt, outerPart) {
		return 0, 0, false
	}
	outerNext := outer.limit(outerAt + outerPart)
	h.held = true
	h.heldEdge = edge
	h.heldOuter = outerNext
	return edge, outerNext, true
}

// Release returns the resting offset for the outer scroll view when the finger
// lifts at outerAt with velocity (points per millisecond along its offset).
func (h *ScrollHandoff) Release(
	outerAt Points,
	velocity float32,
	outer ScrollRange,
	behavior *ScrollBehavior,
	viewport, content Points,
) Points {
	if behavior == nil {
		behavior = &ScrollBehavior{}
	}
	projected := Projected(outerAt, velocity, behavior.Deceleration())
	target, ok := behavior.SnapTarget(outerAt, projected, velocity, viewport, content)
	if !ok {
		target = projected
	}
	return outer.Clamp(target)
}
