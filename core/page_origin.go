package core

import "slices"

// pageOrigin caches one node's accumulated surface origin for one tree epoch.
// epoch == 0 means uncached (Tree.pageEpoch starts at 1).
type pageOrigin struct {
	epoch  uint64
	origin Point
}

// invalidatePageOrigins advances the page-origin cache epoch so subsequent
// surfaceBounds queries recompute affected ancestors lazily.
func (t *Tree) invalidatePageOrigins() {
	t.pageEpoch++
	if t.pageEpoch == 0 {
		// Wraparound safety: clear epochs so 0 remains the uncached sentinel.
		clear(t.pageOrigins)
		t.pageEpoch = 1
	}
}

// surfaceBounds returns n's frame in surface points: its native ancestors'
// frames added, their visible scroll offsets taken off. Origins are cached per
// node epoch so repeated queries under shared ancestors run in O(1).
func (t *Tree) surfaceBounds(n *node) Bounds {
	if n == nil {
		return Bounds{}
	}
	if t.pageEpoch == 0 {
		t.pageEpoch = 1
	}
	epoch := t.pageEpoch
	if n.id > 0 && int(n.id) < len(t.pageOrigins) && t.pageOrigins[n.id].epoch == epoch {
		return Bounds{Origin: t.pageOrigins[n.id].origin, Size: n.frame.Size}
	}
	walk := t.pageOriginWalk[:0]
	maxID := n.id
	for cur := n; cur != nil; cur = cur.nativeParent() {
		if cur.id > 0 && int(cur.id) < len(t.pageOrigins) && t.pageOrigins[cur.id].epoch == epoch {
			break
		}
		walk = append(walk, cur)
		if cur.id > maxID {
			maxID = cur.id
		}
	}
	if int(maxID) >= len(t.pageOrigins) {
		need := int(maxID) + 1
		if cap(t.pageOrigins) >= need {
			t.pageOrigins = t.pageOrigins[:need]
		} else {
			grown := make([]pageOrigin, need, max(need, len(t.pageOrigins)*2))
			copy(grown, t.pageOrigins)
			t.pageOrigins = grown
		}
	}
	var orig Point
	for i, cur := range slices.Backward(walk) {
		orig = Point{}
		if p := cur.nativeParent(); p != nil {
			if p.id > 0 && int(p.id) < len(t.pageOrigins) && t.pageOrigins[p.id].epoch == epoch {
				orig = t.pageOrigins[p.id].origin
			} else if i+1 < len(walk) {
				// Region parent with id == 0: orig was just computed at i+1.
				orig = t.surfaceBoundsUncached(p).Origin
			}
			if p.scroll != nil {
				offset := t.visibleScrollOffset(p)
				orig.X -= offset.X
				orig.Y -= offset.Y
			}
		}
		orig.X += cur.frame.Origin.X
		orig.Y += cur.frame.Origin.Y
		if cur.id > 0 {
			t.pageOrigins[cur.id] = pageOrigin{epoch: epoch, origin: orig}
		}
	}
	clear(walk)
	t.pageOriginWalk = walk[:0]
	return Bounds{Origin: orig, Size: n.frame.Size}
}

// surfaceBoundsUncached computes surfaceBounds by walking native ancestors
// without reading or populating the page-origin cache (used by tests to verify
// cache parity after mutations).
func (t *Tree) surfaceBoundsUncached(n *node) Bounds {
	if n == nil {
		return Bounds{}
	}
	b := n.frame
	for p := n.nativeParent(); p != nil; p = p.nativeParent() {
		b.Origin.X += p.frame.Origin.X
		b.Origin.Y += p.frame.Origin.Y
		if p.scroll != nil {
			offset := t.visibleScrollOffset(p)
			b.Origin.X -= offset.X
			b.Origin.Y -= offset.Y
		}
	}
	return b
}
