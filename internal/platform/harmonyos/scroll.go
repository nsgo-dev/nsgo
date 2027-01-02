package harmonyos

import (
	"math"

	"github.com/nsgo-dev/nsgo/internal/driver"
	batch "github.com/nsgo-dev/nsgo/internal/platform/ops"
)

// defaultArkUIFriction is ArkUI Scroll's default friction coefficient for
// non-wearable devices since API 12.
const defaultArkUIFriction = 0.75

// harmonyFriction maps ScrollBehavior's deceleration rate (velocity kept per
// millisecond) onto ArkUI Scroll.friction, scaling linearly with -ln(rate) from
// DecelerationNormal -> defaultArkUIFriction. It returns 0 when the platform
// default applies so ArkUI keeps its own device-appropriate default.
func harmonyFriction(b *driver.ScrollBehavior) float64 {
	if b == nil {
		return 0
	}
	if (b.DecelerationRate <= 0 || b.DecelerationRate >= 1) && !b.Snaps() {
		return 0
	}
	r := float64(b.Deceleration())
	if r <= 0 || r >= 1 {
		return 0
	}
	return defaultArkUIFriction * math.Log(r) / math.Log(float64(driver.DecelerationNormal))
}

// harmonyPaging reports whether ArkUI's native enablePaging handles paging
// (whole-viewport paging without custom SnapToInterval or SnapToOffsets).
func harmonyPaging(c *driver.ScrollConfig) bool {
	if c == nil {
		return false
	}
	b := &c.Behavior
	return b.Paging && b.SnapToInterval <= 0 && len(b.SnapToOffsets) == 0
}

// harmonyCustomSnaps reports whether c uses custom snap intervals or offsets
// (as opposed to whole-viewport paging).
func harmonyCustomSnaps(c *driver.ScrollConfig) bool {
	if c == nil {
		return false
	}
	b := &c.Behavior
	return b.SnapToInterval > 0 || len(b.SnapToOffsets) > 0
}

// harmonySnapPoints returns the strictly monotonically increasing ArkUI scroll
// coordinates (shifted past the leading ContentInset) for custom snapping using
// the shared ScrollBehavior.SnapPoints rule. It returns nil for zooming scroll
// views, non-snapping scroll views, pure viewport paging (handled by
// enablePaging), or scroll views not yet sized.
func harmonySnapPoints(c *driver.ScrollConfig, viewport, content driver.Size) []driver.Points {
	if c == nil || c.Zooms() || !harmonyCustomSnaps(c) {
		return nil
	}
	b := &c.Behavior
	var vp, length, lead driver.Points
	if c.Horizontal {
		vp = viewport.Width
		length = content.Width + b.ContentInset.Right
		lead = b.ContentInset.Left
	} else {
		vp = viewport.Height
		length = content.Height + b.ContentInset.Bottom
		lead = b.ContentInset.Top
	}
	if vp <= 0 {
		return nil
	}
	raw := b.SnapPoints(vp, length)
	if len(raw) == 0 {
		return nil
	}
	out := make([]driver.Points, 0, len(raw))
	for _, p := range raw {
		at := max(p+lead, 0)
		if len(out) > 0 && at <= out[len(out)-1]+0.01 {
			continue
		}
		out = append(out, at)
	}
	return out
}

// harmonySnapPointsJSON encodes harmonySnapPoints as a JSON array of numbers,
// or "" when custom snapping is inactive.
func harmonySnapPointsJSON(c *driver.ScrollConfig, viewport, content driver.Size) string {
	pts := harmonySnapPoints(c, viewport, content)
	if len(pts) == 0 {
		return ""
	}
	buf := []byte{'['}
	for i, p := range pts {
		if i > 0 {
			buf = append(buf, ',')
		}
		buf = batch.AppendNum(buf, float64(p))
	}
	return string(append(buf, ']'))
}

// shouldDismissKeyboardOnTap reports whether a tap on leaf should dismiss the
// software keyboard according to the innermost enclosing scroll view's
// KeyboardShouldPersistTaps setting, matching iOS and Android semantics.
func shouldDismissKeyboardOnTap(leaf *touchNode) bool {
	if leaf == nil {
		return false
	}
	var scroll *touchNode
	for n := leaf; n != nil; n = n.parent {
		if n.kind == driver.KindScroll {
			scroll = n
			break
		}
		if n.kind == driver.KindModal {
			return false
		}
	}
	if scroll == nil {
		return false
	}
	handled := false
	for n := leaf; n != nil && n != scroll; n = n.parent {
		if n.kind == driver.KindInput {
			return false
		}
		if n.events.Pressable() || n.viewProps().TouchResponder {
			handled = true
		}
	}
	switch scroll.keyboardShouldPersistTaps() {
	case driver.KeyboardTapsAlways:
		return false
	case driver.KeyboardTapsHandled:
		return !handled
	}
	return true
}
