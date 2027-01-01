package ios

import (
	"math"
	"slices"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// This file builds on every system, so tests check tab bar sizing and
// deduplication decisions on any host.

const (
	defaultTabBarWidth  = 390.0
	defaultTabBarHeight = 49.0
	tabBarHeightEpsilon = 0.01
)

// tabBarSizing tracks the natural height last reported for a UITabBar and
// decides when and at what width to measure it. Before attachment it measures
// once at defaultTabBarWidth without guessing a window's bottom safe area;
// once attached it re-measures whenever UIKit attaches, lays out, or updates
// the bar's safe area or traits, skipping collapsed frames (such as
// DisplayNone or the pre-layout frame before the initial size takes effect)
// and deduplicating unchanged heights.
type tabBarSizing struct {
	reported    driver.Points
	hasReported bool
}

// measureWidth returns the width to pass to UITabBar's sizeThatFits: and
// whether a measurement should run now.
func (s *tabBarSizing) measureWidth(attached bool, boundsWidth, boundsHeight float64) (float64, bool) {
	if !attached {
		if s.hasReported {
			return 0, false
		}
		return defaultTabBarWidth, true
	}
	if boundsWidth <= 0 || boundsHeight <= 0 {
		return 0, false
	}
	return boundsWidth, true
}

// update normalizes UIKit's fitted height and reports whether it differs
// meaningfully from the last reported natural height.
func (s *tabBarSizing) update(fitHeight float64) (driver.Points, bool) {
	if !(fitHeight > 0) || math.IsInf(fitHeight, 0) {
		fitHeight = defaultTabBarHeight
	}
	h := driver.Points(fitHeight)
	if s.hasReported && math.Abs(float64(h-s.reported)) < tabBarHeightEpsilon {
		return s.reported, false
	}
	s.reported = h
	s.hasReported = true
	return h, true
}

// What a bar in the regular size class keeps around its items, and an item around its title, the 24 points of its icon included. UIKit names neither.
const (
	tabBarSideMargins     = 42.0
	tabBarInlineItemExtra = 56.0
)

// tabBarInlineFits reports whether a bar of width holds its items with each title beside its icon, as UIKit lays them out in the regular horizontal size class. UIKit gives every item the same share and goes by the class of the window, not by the width of the bar: in a column of a wide window the items cover each other.
func tabBarInlineFits(width float64, titles []float64) bool {
	if len(titles) == 0 {
		return true
	}
	return float64(len(titles))*(slices.Max(titles)+tabBarInlineItemExtra)+tabBarSideMargins <= width
}
