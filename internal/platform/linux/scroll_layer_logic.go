package linux

import (
	"math"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// This file builds on every system so unit tests can verify Linux's scroll
// content layer eligibility, sticky-cell suffix partitioning and allocation
// sizing on any host.

const maxScrollLayerDim = 1 << 24

// scrollLayerEligibility holds the properties of a view that determine whether
// it can host its non-sticky direct children inside a reusable scroll content
// container widget translated on offset changes.
type scrollLayerEligibility struct {
	kind             driver.ViewKind
	hasChildPersp    bool // style or active transition has ChildPerspective > 0
	hasEffect        bool // fx != nil || fxArea != 0
	hasHostedOrParts bool // hosted native widgets or canvas accessibility parts
	hasOverlayPopups bool // root view while BeyondWindow popups are active
	blendingChildren int  // direct children with BlendMode != BlendNormal
}

// eligible reports whether the scroll view itself satisfies the requirements
// for a reusable scroll content container (independent of sticky ordering).
func (e scrollLayerEligibility) eligible() bool {
	return e.kind == driver.KindScroll &&
		!e.hasChildPersp &&
		!e.hasEffect &&
		!e.hasHostedOrParts &&
		!e.hasOverlayPopups &&
		e.blendingChildren == 0
}

// isStickyCellID reports whether id is listed in sticky.
func isStickyCellID(sticky []driver.StickyCell, id driver.NodeID) bool {
	for i := range sticky {
		if sticky[i].Cell == id {
			return true
		}
	}
	return false
}

// trailingStickySuffix reports how many trailing children in a scroll view's
// direct children list are direct sticky cells. It returns (suffix, true) when
// every direct sticky cell lies in the trailing suffix (including 0 when none
// of the sticky cells are direct children, e.g. nested sticky descendants), or
// (0, false) when a non-sticky direct child follows a direct sticky child so a
// single content container cannot preserve z-order.
func trailingStickySuffix(
	childCount int,
	childIDAt func(int) driver.NodeID,
	sticky []driver.StickyCell,
	isDirect func(driver.NodeID) bool,
) (suffix int, ok bool) {
	if len(sticky) == 0 {
		return 0, true
	}
	hasDirect := false
	for i := range sticky {
		if isDirect(sticky[i].Cell) {
			hasDirect = true
			break
		}
	}
	if !hasDirect {
		return 0, true
	}
	for i := childCount - 1; i >= 0; i-- {
		if !isStickyCellID(sticky, childIDAt(i)) {
			break
		}
		suffix++
	}
	start := childCount - suffix
	for i := range sticky {
		id := sticky[i].Cell
		if !isDirect(id) {
			continue
		}
		found := false
		for j := start; j < childCount; j++ {
			if childIDAt(j) == id {
				found = true
				break
			}
		}
		if !found {
			return 0, false
		}
	}
	return suffix, true
}

// planScrollLayer decides whether a scroll view should use a reusable content
// container widget and how many leading direct children belong in it.
// Trailing direct sticky children (such as custom scrollbar hosts or List
// sticky headers) stay directly parented to the scroll view widget above the
// content container so moving them does not invalidate the content container.
func planScrollLayer(
	el scrollLayerEligibility,
	childCount int,
	childIDAt func(int) driver.NodeID,
	sticky []driver.StickyCell,
	isDirect func(driver.NodeID) bool,
) (useLayer bool, split int) {
	if !el.eligible() || childCount == 0 {
		return false, 0
	}
	suffix, ok := trailingStickySuffix(childCount, childIDAt, sticky, isDirect)
	if !ok {
		return false, 0
	}
	split = childCount - suffix
	if split == 0 {
		return false, 0
	}
	return true, split
}

// scrollLayerSize computes the GTK allocation size for a scroll view's content
// container widget. It covers at least the viewport and content extents
// (minimum 1x1 so GTK treats the container as allocated) and remains constant
// across offset-only scrolls so GTK skips re-allocating and re-snapshotting
// its children.
func scrollLayerSize(viewport, content driver.Size) (int32, int32) {
	w := max(math.Ceil(max(float64(viewport.Width), float64(content.Width))), 1)
	h := max(math.Ceil(max(float64(viewport.Height), float64(content.Height))), 1)
	return int32(min(w, maxScrollLayerDim)), int32(min(h, maxScrollLayerDim))
}
