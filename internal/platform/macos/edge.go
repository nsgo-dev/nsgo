//go:build darwin && !ios

package macos

import (
	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

// A scroll view's edge effect is drawn as AppKit draws its own
// (NSScrollPocket): a Core Animation backdrop layer over the container,
// under the scroll bar, blurring what is under it, with the tint and a
// hard edge's hairline over it (apple.ScrollEdge). A soft edge's blur is
// Core Animation's variable blur, whose radius follows a mask image's
// alpha, from the side to nothing at the band's end; a hard edge's is an
// even Gaussian blur. As AppKit's, each shows only as far as the content
// has scrolled under it (driver.EdgeStrength), and over a background that
// is not opaque, such as a window's material, the content fades into it
// through a mask on the container (apple.FadeHolder) in place of the
// tint. CABackdropLayer and CAFilter are private, but
// NSVisualEffectView's blur cannot vary across it. AppKit's own edge
// effect, from macOS 26.1, reaches only NSScrollViews under a window's
// title bar accessories, which the app's scroll views are not.

const viewAbove = 1 // NSWindowAbove

// edgeView is one side's effect: a holder the mouse goes through, whose
// layer holds the backdrop and, over it, the tint and hairline.
type edgeView struct {
	holder, backdrop objc.ID
	// blur is the effect the backdrop's filter draws, soft or hard, and
	// shown the strength it shows at (driver.EdgeStrength), -1 for none
	// set yet.
	blur  driver.EdgeEffect
	shown float32
	paint apple.ScrollEdge
}

// placeEdges shows the scroll view's edge effects, at its size.
func (v *view) placeEdges() {
	s := v.sc
	for side := range s.edges {
		e := &s.config.Edges[side]
		ev := &s.edges[side]
		band := e.Band()
		if band <= 0 {
			if ev.holder != 0 {
				ev.release()
			}
			continue
		}
		if ev.holder == 0 {
			ev.holder = ffi.GetID(objc.ID(classOverlay), selNew)
			ffi.SendBool(ev.holder, selSetWantsLayer, true)
			ffi.SendIDIntID(v.native, selAddSubviewPositioned, ev.holder, viewAbove, v.content)
			ffi.Send(ev.holder, selRelease)
			ev.backdrop = ffi.GetID(objc.ID(apple.Class("CABackdropLayer")), selNew)
			ffi.SendID(ffi.GetID(ev.holder, selLayer), sel("addSublayer:"), ev.backdrop)
			ffi.Send(ev.backdrop, selRelease)
		}
		r := driver.BandRect(driver.Side(side), v.frame.Size, band)
		w, h := float64(r.Size.Width), float64(r.Size.Height)
		apple.WithoutAnimation(func() {
			ffi.SendRect(ev.holder, selSetFrame, apple.Rect(float64(r.Origin.X), float64(r.Origin.Y), w, h))
			ffi.SendRect(ev.backdrop, selSetFrame, apple.Rect(0, 0, w, h))
			if d := e.Drawn(); d != ev.blur {
				ffi.SendID(ev.backdrop, sel("setFilters:"), apple.EdgeBlur(driver.Side(side), d))
				ev.blur, ev.shown = d, -1
			}
			fresh := ev.paint.Tint == 0
			ev.paint.Paint(e, driver.Side(side), w, h)
			if fresh {
				layer := ffi.GetID(ev.holder, selLayer)
				ffi.SendID(layer, sel("addSublayer:"), ev.paint.Tint)
				ffi.SendID(layer, sel("addSublayer:"), ev.paint.Line)
				ev.shown = -1
			}
		})
	}
	v.showEdges()
	v.fadeContent()
}

// edgeUnder returns how far the content has scrolled under side's bars
// past where it rests: along the cross axis of a view that does not zoom,
// which does not move, the content stays under them.
func (v *view) edgeUnder(side driver.Side) driver.Points {
	s := v.sc
	horizontal := side == driver.SideLeft || side == driver.SideRight
	if horizontal != s.config.Horizontal && !v.zooms() {
		return driver.SoftEdgeTail
	}
	lo, hi := v.axisLimits(horizontal, s.zoom)
	at := s.at.Y
	if horizontal {
		at = s.at.X
	}
	if side == driver.SideTop || side == driver.SideLeft {
		return at - lo
	}
	return hi - at
}

// showEdges shows each side's effect as far as the content has scrolled
// under it, as AppKit shows its own only over content beneath the bars,
// and reports whether any changed.
func (v *view) showEdges() bool {
	s := v.sc
	changed := false
	for side := range s.edges {
		ev := &s.edges[side]
		if ev.holder == 0 {
			continue
		}
		k := driver.EdgeStrength(v.edgeUnder(driver.Side(side)))
		if k == ev.shown {
			continue
		}
		ev.shown, changed = k, true
		apple.WithoutAnimation(func() {
			ffi.SendBool(ev.holder, selSetHidden, k == 0)
			apple.SetEdgeBlur(ev.backdrop, ev.blur, k)
			ev.paint.Show(k)
		})
	}
	return changed
}

// fadeContent fades the content where the effects shown fade it, over the
// viewport (fadeBounds): where the background it scrolls over is not
// opaque, so no tint can match it.
func (v *view) fadeContent() {
	s := v.sc
	var k [4]float32
	for side := range s.edges {
		k[side] = max(s.edges[side].shown, 0)
	}
	length := v.frame.Size.Height
	if s.config.Horizontal {
		length = v.frame.Size.Width
	}
	stops := driver.FadeStops(&s.config.Edges, k, length, s.config.Horizontal)
	apple.FadeHolder(ffi.GetID(v.content, selLayer), stops, s.config.Horizontal, v.fadeBounds())
}

// fadeBounds is where the content's fade goes in the container's layer to
// lie over the viewport: the bounds, less the translation that shows a
// moving offset until the bounds take it (applyOffset), as the layer's
// sublayerTransform moves its mask too.
func (v *view) fadeBounds() apple.CGRect {
	b := v.contentBounds()
	b.Origin.X -= float64(v.sc.shift.X)
	b.Origin.Y -= float64(v.sc.shift.Y)
	return b
}

// release takes the side's effect away.
func (ev *edgeView) release() {
	ev.paint.Release()
	ffi.Send(ev.holder, sel("removeFromSuperview"))
	*ev = edgeView{}
}
