//go:build darwin && !ios

package macos

import (
	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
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
			ev.holder = objc.ID(classOverlay).Send(selNew)
			ev.holder.Send(selSetWantsLayer, true)
			v.native.Send(selAddSubviewPositioned, ev.holder, viewAbove, v.content)
			ev.holder.Send(selRelease)
			ev.backdrop = objc.ID(apple.Class("CABackdropLayer")).Send(selNew)
			ev.holder.Send(selLayer).Send(sel("addSublayer:"), ev.backdrop)
			ev.backdrop.Send(selRelease)
		}
		r := driver.BandRect(driver.Side(side), v.frame.Size, band)
		w, h := float64(r.Size.Width), float64(r.Size.Height)
		apple.WithoutAnimation(func() {
			ev.holder.Send(selSetFrame, apple.Rect(float64(r.Origin.X), float64(r.Origin.Y), w, h))
			ev.backdrop.Send(selSetFrame, apple.Rect(0, 0, w, h))
			if d := e.Drawn(); d != ev.blur {
				ev.backdrop.Send(sel("setFilters:"), apple.EdgeBlur(driver.Side(side), d))
				ev.blur, ev.shown = d, -1
			}
			fresh := ev.paint.Tint == 0
			ev.paint.Paint(e, driver.Side(side), w, h)
			if fresh {
				layer := ev.holder.Send(selLayer)
				layer.Send(sel("addSublayer:"), ev.paint.Tint)
				layer.Send(sel("addSublayer:"), ev.paint.Line)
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
			ev.holder.Send(selSetHidden, k == 0)
			apple.SetEdgeBlur(ev.backdrop, ev.blur, k)
			ev.paint.Show(k)
		})
	}
	return changed
}

// fadeContent fades the content where EdgeEffects or Behavior.FadingEdge
// fade it, over the viewport (fadeBounds).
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
	edgeStops := driver.FadeStops(&s.config.Edges, k, length, s.config.Horizontal)
	var fadingStops []driver.GradientStop
	if !s.config.Behavior.FadingEdge.IsNone() && length > 0 {
		in := s.config.Behavior.ContentInset
		z := driver.Points(s.zoom)
		if z <= 0 {
			z = 1
		}
		var total, offset driver.Points
		if s.config.Horizontal {
			total = s.content.Width*z + in.Left + in.Right
			offset = s.at.X + in.Left
		} else {
			total = s.content.Height*z + in.Top + in.Bottom
			offset = s.at.Y + in.Top
		}
		start, end := driver.FadingEdges(s.config.Behavior.FadingEdge, length, total, offset)
		fadingStops = driver.FadingEdgeStops(start, end, length)
	}
	stops := driver.CombineFadeStops(edgeStops, fadingStops)
	apple.FadeHolder(objc.ID(apple.Msg(v.content, selLayer)), stops, s.config.Horizontal, v.fadeBounds())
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
	ev.holder.Send(sel("removeFromSuperview"))
	*ev = edgeView{}
}
