// Package viewtree traverses the self-drawn view trees on Windows and Linux.
package viewtree

import (
	"slices"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// Node gives the traversal access to a backend's current view geometry.
type Node[V any] interface {
	comparable
	PointerVisibility() (hidden, transparent bool)
	PointerReach(p driver.Point) (local driver.Point, self, children, inside bool)
	PointerChildren(local driver.Point) (content driver.Point, children []V)
	ScrollbarContains(local driver.Point) bool
	PointerModal() bool
}

// Hit returns the topmost matching view. The point is in the parent's
// content coordinates. An unmatched normal view lets the search continue
// below it, while a modal blocks pointer events from reaching views behind it.
func Hit[V Node[V]](v V, p driver.Point, match func(V) bool) V {
	hit, _ := hitIn(v, p, match)
	return hit
}

func hitIn[V Node[V]](v V, p driver.Point, match func(V) bool) (V, bool) {
	hit, _, blocked := hitInBounds(v, p, match)
	return hit, blocked
}

// hitInBounds returns what hitIn does and whether the hit lies in a view's own
// bounds rather than only in its hit slop, so among siblings one whose own
// bounds hold the point wins over one reached only by its slop.
func hitInBounds[V Node[V]](v V, p driver.Point, match func(V) bool) (V, bool, bool) {
	var none V
	hidden, transparent := v.PointerVisibility()
	if hidden || transparent {
		return none, false, false
	}
	local, self, children, inside := v.PointerReach(p)
	var slopHit V
	var slopBlocked bool
	haveSlop := false
	if children {
		content, kids := v.PointerChildren(local)
		for _, child := range slices.Backward(kids) {
			hit, bounds, blocked := hitInBounds(child, content, match)
			if hit == none && !blocked {
				continue
			}
			if bounds {
				return hit, true, blocked
			}
			if !haveSlop {
				slopHit, slopBlocked, haveSlop = hit, blocked, true
			}
		}
		if haveSlop {
			return slopHit, inside, slopBlocked
		}
	}
	if self && match(v) {
		return v, inside, false
	}
	return none, inside, self && v.PointerModal()
}

// ViewsAt appends matching views along the frontmost pointer path, outermost
// first. It reports whether the subtree takes the pointer, even if none of
// its reachable views match. Hidden and fully transparent views pass through.
func ViewsAt[V Node[V]](v V, p driver.Point, match func(V) bool, out []V) ([]V, bool) {
	out, took, _ := viewsAtBounds(v, p, match, out)
	return out, took
}

func viewsAtBounds[V Node[V]](v V, p driver.Point, match func(V) bool, out []V) ([]V, bool, bool) {
	hidden, transparent := v.PointerVisibility()
	if hidden || transparent {
		return out, false, false
	}
	local, self, children, inside := v.PointerReach(p)
	if self && match(v) {
		out = append(out, v)
	}
	if children {
		content, kids := v.PointerChildren(local)
		base := len(out)
		var slopOut []V
		haveSlop := false
		for _, child := range slices.Backward(kids) {
			var took, bounds bool
			out, took, bounds = viewsAtBounds(child, content, match, out)
			if !took {
				continue
			}
			if bounds {
				return out, true, true
			}
			if !haveSlop {
				if len(out) > base {
					slopOut = append([]V(nil), out[base:]...)
				}
				haveSlop = true
			}
			out = out[:base]
		}
		if haveSlop {
			out = append(out, slopOut...)
			return out, true, inside
		}
	}
	return out, self, inside
}

// ViewAt returns the innermost matching view along the frontmost pointer path
// at p. Unlike Hit, an unmatched frontmost view that takes the pointer stops
// the search instead of letting events punch through to siblings behind it.
func ViewAt[V Node[V]](v V, p driver.Point, match func(V) bool) V {
	hit, _, _ := viewAtIn(v, p, match)
	return hit
}

func viewAtIn[V Node[V]](v V, p driver.Point, match func(V) bool) (V, bool, bool) {
	hit, found, took, _ := viewAtInBounds(v, p, match)
	return hit, found, took
}

// viewAtInBounds returns what viewAtIn does and whether the path lies in a
// view's own bounds rather than only in its hit slop, so among siblings one
// whose own bounds hold the point wins over one reached only by its slop.
func viewAtInBounds[V Node[V]](v V, p driver.Point, match func(V) bool) (V, bool, bool, bool) {
	var none V
	hidden, transparent := v.PointerVisibility()
	if hidden || transparent {
		return none, false, false, false
	}
	local, self, children, inside := v.PointerReach(p)
	var slopHit V
	var slopFound bool
	haveSlop := false
	if children {
		content, kids := v.PointerChildren(local)
		for _, child := range slices.Backward(kids) {
			hit, found, took, bounds := viewAtInBounds(child, content, match)
			if !took {
				continue
			}
			if bounds {
				if found {
					return hit, true, true, true
				}
				if self && match(v) {
					return v, true, true, true
				}
				return none, false, true, true
			}
			if !haveSlop {
				slopHit, slopFound, haveSlop = hit, found, true
			}
		}
		if haveSlop {
			if slopFound {
				return slopHit, true, true, inside
			}
			if self && match(v) {
				return v, true, true, inside
			}
			return none, false, true, inside
		}
	}
	if self && match(v) {
		return v, true, true, inside
	}
	return none, false, self, inside
}

// BarAt returns the innermost reachable scrollbar and the point in its view's
// coordinates. If there is no scrollbar at the point, it returns p unchanged.
func BarAt[V Node[V]](v V, p driver.Point) (V, driver.Point) {
	hit, at, _ := barIn(v, p)
	return hit, at
}

func barIn[V Node[V]](v V, p driver.Point) (V, driver.Point, bool) {
	hit, at, took, _ := barInBounds(v, p)
	return hit, at, took
}

// barInBounds returns what barIn does and whether the hit or pointer path lies
// in a view's own bounds rather than only in its hit slop.
func barInBounds[V Node[V]](v V, p driver.Point) (V, driver.Point, bool, bool) {
	var none V
	hidden, transparent := v.PointerVisibility()
	if hidden || transparent {
		return none, p, false, false
	}
	local, self, children, inside := v.PointerReach(p)
	took := self
	if children {
		content, kids := v.PointerChildren(local)
		var slopHit V
		var slopAt driver.Point
		slopTook := false
		haveSlop := false
		for _, child := range slices.Backward(kids) {
			hit, at, childTook, bounds := barInBounds(child, content)
			if hit != none {
				if bounds {
					return hit, at, true, true
				}
				if !haveSlop {
					slopHit, slopAt, haveSlop = hit, at, true
				}
				continue
			}
			if childTook {
				if bounds {
					took = true
					if self && v.ScrollbarContains(local) {
						return v, local, true, inside
					}
					return none, p, took, true
				}
				if !haveSlop {
					slopTook, haveSlop = true, true
				}
			}
		}
		if haveSlop {
			if slopHit != none {
				return slopHit, slopAt, true, inside
			}
			if self && v.ScrollbarContains(local) {
				return v, local, true, inside
			}
			return none, p, took || slopTook, inside
		}
	}
	if self && v.ScrollbarContains(local) {
		return v, local, true, inside
	}
	return none, p, took, inside
}

// Find returns the first node in v's subtree for which match reports true.
func Find[V Node[V]](v V, match func(V) bool) (V, bool) {
	if match(v) {
		return v, true
	}
	_, kids := v.PointerChildren(driver.Point{})
	for _, child := range kids {
		if found, ok := Find(child, match); ok {
			return found, true
		}
	}
	var none V
	return none, false
}

func scrollViewsAt[V Node[V]](v V, p driver.Point, isScroll func(V) bool, target func(V) (V, bool), out []V) ([]V, bool, bool) {
	out, took, hasTarget, _ := scrollViewsAtBounds(v, p, isScroll, target, out)
	return out, took, hasTarget
}

func scrollViewsAtBounds[V Node[V]](v V, p driver.Point, isScroll func(V) bool, target func(V) (V, bool), out []V) ([]V, bool, bool, bool) {
	hidden, transparent := v.PointerVisibility()
	if hidden || transparent {
		return out, false, false, false
	}
	local, self, children, inside := v.PointerReach(p)
	hasTarget := false
	if self {
		if isScroll(v) {
			out = append(out, v)
		} else if _, ok := target(v); ok {
			out = append(out, v)
			hasTarget = true
		}
	}
	if children {
		content, kids := v.PointerChildren(local)
		base := len(out)
		var slopOut []V
		slopTarget := false
		haveSlop := false
		for _, child := range slices.Backward(kids) {
			var took, childTarget, bounds bool
			out, took, childTarget, bounds = scrollViewsAtBounds(child, content, isScroll, target, out)
			if !took {
				continue
			}
			if bounds {
				return out, true, hasTarget || childTarget, true
			}
			if !haveSlop {
				if len(out) > base {
					slopOut = append([]V(nil), out[base:]...)
				}
				slopTarget, haveSlop = childTarget, true
			}
			out = out[:base]
		}
		if haveSlop {
			out = append(out, slopOut...)
			return out, true, hasTarget || slopTarget, inside
		}
	}
	return out, self, hasTarget, inside
}

// ScrollsAt appends the scroll views along the frontmost pointer path,
// outermost first. When a view on the path names a scroll target through
// target, the ancestor walk redirects to that target, keeping inner scroll
// views ahead of the redirected target.
func ScrollsAt[V Node[V]](v V, p driver.Point, isScroll func(V) bool, target func(V) (V, bool), parent func(V) (V, bool), out []V) []V {
	base := len(out)
	var hasTarget bool
	out, _, hasTarget = scrollViewsAt(v, p, isScroll, target, out)
	if !hasTarget {
		return out
	}
	hit := out[base:]
	var revBuf [8]V
	rev := revBuf[:0]
	if len(hit) > len(revBuf) {
		rev = make([]V, 0, len(hit))
	}
	var seenBuf [16]V
	seenSlice := seenBuf[:0]
	var seenMap map[V]bool
	hasSeen := func(x V) bool {
		if seenMap != nil {
			return seenMap[x]
		}
		return slices.Contains(seenSlice, x)
	}
	markSeen := func(x V) {
		if seenMap != nil {
			seenMap[x] = true
			return
		}
		if len(seenSlice) < len(seenBuf) {
			seenSlice = append(seenSlice, x)
			return
		}
		seenMap = make(map[V]bool, len(seenSlice)+4)
		for _, s := range seenSlice {
			seenMap[s] = true
		}
		seenMap[x] = true
	}
	for _, n := range slices.Backward(hit) {
		if hasSeen(n) {
			continue
		}
		markSeen(n)
		if isScroll(n) {
			rev = append(rev, n)
			continue
		}
		if next, ok := target(n); ok && !hasSeen(next) {
			cur := next
			for !hasSeen(cur) {
				markSeen(cur)
				if isScroll(cur) {
					rev = append(rev, cur)
				} else if chained, ok := target(cur); ok && !hasSeen(chained) {
					cur = chained
					continue
				}
				par, hasParent := parent(cur)
				if !hasParent {
					break
				}
				cur = par
			}
			break
		}
	}
	out = out[:base]
	for _, r := range slices.Backward(rev) {
		out = append(out, r)
	}
	return out
}
