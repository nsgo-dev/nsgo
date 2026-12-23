package macos

import "slices"

// keyLoopEdge overrides one forward link (prev -> next) and its reverse
// (next -> prev) in a transient key view loop without mutating AppKit's own
// nextKeyView / previousKeyView pointers.
type keyLoopEdge[T comparable] struct {
	prev, next T
}

// keyLoop joins AppKit's per-window key view loops (and repositions in-window
// overlays) at each overlay's TabAfter predecessor for the duration of one Tab
// or Shift+Tab traversal.
type keyLoop[T comparable] struct {
	links   []keyLoopEdge[T]
	rawNext func(at T, backward bool) (T, bool)
}

func (k *keyLoop[T]) next(at T, backward bool) (T, bool) {
	for _, e := range slices.Backward(k.links) {
		if backward {
			if e.next == at {
				return e.prev, true
			}
		} else {
			if e.prev == at {
				return e.next, true
			}
		}
	}
	return k.rawNext(at, backward)
}

// spliceDisjoint inserts a separate circular loop (such as an overlay NSPanel's
// key view loop) immediately after after.
func (k *keyLoop[T]) spliceDisjoint(after, first T) {
	next, ok := k.next(after, false)
	if !ok {
		return
	}
	last, ok := k.next(first, true)
	if !ok {
		return
	}
	k.links = append(k.links,
		keyLoopEdge[T]{prev: after, next: first},
		keyLoopEdge[T]{prev: last, next: next},
	)
}

// spliceSameLoop moves the contiguous span [first..last] from its current place
// in the loop to immediately after after. Callers must ensure after does not
// lie inside [first..last].
func (k *keyLoop[T]) spliceSameLoop(after, first, last T) {
	nextAfter, ok := k.next(after, false)
	if !ok || nextAfter == first {
		return
	}
	beforeFirst, ok := k.next(first, true)
	if !ok || beforeFirst == last {
		return
	}
	afterLast, ok := k.next(last, false)
	if !ok || afterLast == first {
		return
	}
	k.links = append(k.links,
		keyLoopEdge[T]{prev: beforeFirst, next: afterLast},
		keyLoopEdge[T]{prev: after, next: first},
		keyLoopEdge[T]{prev: last, next: nextAfter},
	)
}
