package ios

import (
	"strings"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// This file builds on every system so tests check header bar button badge
// classification, SF Symbol fallback naming, in-place reuse, and VoiceOver
// dot announcements on any host without UIKit.

const (
	// headerBadgeDotGlyph is a black circle drawn in systemRedColor on a clear
	// badge, matching UIKit's 7 pt dot at headerBadgeDotFontSize.
	headerBadgeDotGlyph    = "\u25CF"
	headerBadgeDotFontSize = 9.0
)

type headerBadgeKind uint8

const (
	headerBadgeNone headerBadgeKind = iota
	headerBadgeDot
	headerBadgeText
)

func classifyHeaderBadge(sym driver.HeaderSymbol) headerBadgeKind {
	if !sym.HasBadge {
		return headerBadgeNone
	}
	if sym.Badge == "" {
		return headerBadgeDot
	}
	return headerBadgeText
}

// badgeSymbolName returns the SF Symbol badge variant for name on iOS versions
// before iOS 26 (where UIBarButtonItem has no native badge): ".badge" goes
// before a trailing ".fill" ("bell" -> "bell.badge", "bell.fill" ->
// "bell.badge.fill").
func badgeSymbolName(name string) string {
	if base, ok := strings.CutSuffix(name, ".fill"); ok {
		return base + ".badge.fill"
	}
	return name + ".badge"
}

// sameHeaderSymbolButtons reports whether existing UIBarButtonItem instances
// can be updated in place for next without rebuilding the bar's item array.
func sameHeaderSymbolButtons(prev, next []driver.HeaderSymbol) bool {
	return len(prev) == len(next)
}

// headerDotAccessibilityValue returns the spoken accessibilityValue for a
// header bar button with a dot badge (so VoiceOver does not read the circle
// glyph literally), or "" for text badges and unbadged buttons (letting UIKit
// word text badges itself).
func headerDotAccessibilityValue(sym driver.HeaderSymbol, newItems string) string {
	if classifyHeaderBadge(sym) == headerBadgeDot {
		return newItems
	}
	return ""
}
