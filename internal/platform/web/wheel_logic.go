package web

import (
	"math"
	"strings"
)

// wheelNotchesDirectForHost reports whether browsers on the host platform
// move discrete mouse-wheel notches directly without smooth-scroll easing.
// Apple platforms (macOS and iOS/iPadOS) follow AppKit/UIKit's direct stepping;
// Windows and Linux browsers ease mouse-wheel notches.
func wheelNotchesDirectForHost(userAgentDataPlatform, navigatorPlatform, userAgent string) bool {
	if p := strings.TrimSpace(userAgentDataPlatform); p != "" {
		return isAppleHost(p)
	}
	if p := strings.TrimSpace(navigatorPlatform); p != "" {
		return isAppleHost(p)
	}
	return isAppleHost(userAgent)
}

func isAppleHost(s string) bool {
	low := strings.ToLower(s)
	return strings.Contains(low, "mac") ||
		strings.Contains(low, "iphone") ||
		strings.Contains(low, "ipad") ||
		strings.Contains(low, "ipod") ||
		low == "ios"
}

// wheelShouldGlide reports whether a web-driven wheel turn should ease across
// animation frames rather than land immediately. Discrete notches glide only
// where host browsers ease them and reduced motion is off.
func wheelShouldGlide(notch, hostDirect, reducedMotion bool) bool {
	return notch && !hostDirect && !reducedMotion
}

// combineTouchAction intersects a view's own touch-action with the axes
// reserved for View.ScrollTarget touch handoff so the browser does not cancel
// touch drags along the target's scroll axis while keeping perpendicular
// native scrolling intact.
func combineTouchAction(base string, targetHoriz, targetVert bool) string {
	if base == "none" {
		return "none"
	}
	allowX, allowY := true, true
	switch base {
	case "pan-x":
		allowY = false
	case "pan-y":
		allowX = false
	}
	if targetHoriz {
		allowX = false
	}
	if targetVert {
		allowY = false
	}
	switch {
	case allowX && allowY:
		return ""
	case allowX:
		return "pan-x"
	case allowY:
		return "pan-y"
	default:
		return "none"
	}
}

// scrollTargetClaimAxis reports whether a touch translation (dx, dy) has
// passed slop and should claim a ScrollTarget handoff along the available
// target axes (canH, canV).
func scrollTargetClaimAxis(dx, dy, slop float64, canH, canV bool) (horiz, vert, ok bool) {
	ax, ay := math.Abs(dx), math.Abs(dy)
	if max(ax, ay) < slop {
		return false, false, false
	}
	if canH && canV {
		return true, true, true
	}
	switch {
	case ax > ay:
		if canH {
			return true, false, true
		}
	case ay > ax:
		if canV {
			return false, true, true
		}
	default:
		if canV {
			return false, true, true
		}
		if canH {
			return true, false, true
		}
	}
	return false, false, false
}
