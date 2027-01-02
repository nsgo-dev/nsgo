package macos

import "slices"

// This file builds on every system so host tests check NSSplitViewController
// visibility, thickness, divider, and compact-mode mapping without AppKit.

// AppKit NSSplitViewItem constants.
const (
	// splitItemUnspecified is NSSplitViewItemUnspecifiedDimension (-1).
	splitItemUnspecified = -1.0

	// AppKit's default column thicknesses in points when the app leaves
	// bounds unset: sidebar matches NSSplitViewItem(sidebarWithViewController:),
	// content matches NSSplitViewItem(contentListWithViewController:), and the
	// default ideals match base.SplitSidebarWidth / base.SplitContentWidth.
	splitDefaultSidebarMin   = 144.0
	splitDefaultSidebarIdeal = 200.0
	splitDefaultContentMin   = 200.0
	splitDefaultContentIdeal = 320.0

	// NSSplitViewDividerStyleThin.
	splitDividerStyleThin = 2
	// NSSplitViewItemBehaviorSidebar.
	splitItemBehaviorSidebar = 1
)

// The visibilities, as base.ColumnVisibility orders them, and their names
// in the component's props and events.
const (
	splitAll = iota
	splitDouble
	splitDetailOnly
)

var (
	splitNames       = []string{"all", "doubleColumn", "detailOnly"}
	splitColumnNames = []string{"sidebar", "content", "detail"}
)

// splitColumnsShown returns the column indices present in a double or triple split.
func splitColumnsShown(triple bool) []int {
	if triple {
		return []int{0, 1, 2}
	}
	return []int{0, 2}
}

// splitCollapseForVisibility returns whether the sidebar and content items
// should be collapsed for visibility. With two columns, DoubleColumn shows
// both columns just like AllColumns.
func splitCollapseForVisibility(visibility int, triple bool) (sidebarCollapsed, contentCollapsed bool) {
	switch visibility {
	case splitDetailOnly:
		return true, triple
	case splitDouble:
		if triple {
			return true, false
		}
		return false, false
	default:
		return false, false
	}
}

// splitVisibilityFromCollapse maps the sidebar and content items' collapsed
// states back to a ColumnVisibility index.
func splitVisibilityFromCollapse(sidebarCollapsed, contentCollapsed, triple bool) int {
	if !triple {
		if sidebarCollapsed {
			return splitDetailOnly
		}
		return splitAll
	}
	switch {
	case !sidebarCollapsed:
		return splitAll
	case !contentCollapsed:
		return splitDouble
	default:
		return splitDetailOnly
	}
}

// splitToggleVisibility returns the next visibility and target collapsed flags
// when the user toggles the sidebar.
func splitToggleVisibility(sidebarCollapsed, triple bool) (nextVisibility int, wantSidebar, wantContent bool) {
	if sidebarCollapsed {
		return splitAll, false, false
	}
	if triple {
		return splitDouble, true, false
	}
	return splitDetailOnly, true, false
}

// splitCompactColumn returns the single column shown in compact mode for
// visibility: the first column visibility shows.
func splitCompactColumn(visibility int, triple bool) int {
	switch visibility {
	case splitDetailOnly:
		return 2
	case splitDouble:
		if triple {
			return 1
		}
		return 0
	default:
		return 0
	}
}

// splitCompactPrevColumn returns the previous column to step back to in
// compact mode, and whether one exists.
func splitCompactPrevColumn(column int, triple bool) (int, bool) {
	switch {
	case column >= 2:
		if triple {
			return 1, true
		}
		return 0, true
	case column == 1 && triple:
		return 0, true
	default:
		return -1, false
	}
}

// splitColumnThickness resolves base.SplitColumnWidth's native slice
// {min, ideal, max} (0 for unset, or nil) into NSSplitViewItem minimum,
// preferred (ideal), and maximum thicknesses. An unset maximum returns
// splitItemUnspecified (-1).
func splitColumnThickness(bounds []float64, defaultMin, defaultIdeal float64) (minT, idealT, maxT float64) {
	var lo, ideal, hi float64
	if len(bounds) == 3 {
		lo, ideal, hi = bounds[0], bounds[1], bounds[2]
	}
	if hi > 0 {
		maxT = hi
	} else {
		maxT = splitItemUnspecified
	}
	if ideal > 0 {
		idealT = ideal
	} else {
		idealT = defaultIdeal
	}
	if lo > 0 {
		minT = lo
	} else {
		minT = defaultMin
		if ideal > 0 && ideal < minT {
			minT = ideal
		}
		if maxT > 0 && maxT < minT {
			minT = maxT
		}
	}
	if maxT > 0 && minT > maxT {
		minT = maxT
	}
	if idealT < minT {
		idealT = minT
	}
	if maxT > 0 && idealT > maxT {
		idealT = maxT
	}
	return minT, idealT, maxT
}

// splitDividerPositions computes NSSplitView setPosition:ofDividerAtIndex:
// positions for divider 0 (sidebar | next) and divider 1 (content | detail).
// Collapsed items are left alone so positioning does not uncollapse them.
func splitDividerPositions(totalWidth, dividerThickness, sidebarIdeal, contentIdeal float64,
	triple, sidebarCollapsed, contentCollapsed, rtl bool) (pos0, pos1 float64, set0, set1 bool) {
	if totalWidth <= 0 {
		return 0, 0, false, false
	}
	if !triple {
		if sidebarCollapsed || sidebarIdeal <= 0 {
			return 0, 0, false, false
		}
		pos0 = sidebarIdeal
		if rtl {
			pos0 = max(totalWidth-sidebarIdeal-dividerThickness, 0)
		}
		return pos0, 0, true, false
	}
	if !sidebarCollapsed && sidebarIdeal > 0 {
		set0 = true
		if rtl {
			pos0 = max(totalWidth-sidebarIdeal-dividerThickness, 0)
		} else {
			pos0 = sidebarIdeal
		}
	}
	if !contentCollapsed && contentIdeal > 0 {
		set1 = true
		if rtl {
			rightUsed := 0.0
			if !sidebarCollapsed {
				rightUsed = sidebarIdeal + dividerThickness
			}
			pos1 = max(totalWidth-rightUsed-contentIdeal-dividerThickness, 0)
		} else {
			leftUsed := 0.0
			if !sidebarCollapsed {
				leftUsed = sidebarIdeal + dividerThickness
			}
			pos1 = leftUsed + contentIdeal
		}
	}
	return pos0, pos1, set0, set1
}

// splitFramesEqual reports whether two reported layout frame maps match.
func splitFramesEqual(a, b map[string][]float64) bool {
	if len(a) != len(b) {
		return false
	}
	for k, f := range a {
		if !slices.Equal(f, b[k]) {
			return false
		}
	}
	return true
}
