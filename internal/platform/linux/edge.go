//go:build linux && !android

package linux

import "github.com/nsgo-dev/nsgo/internal/driver"

// fadingEdgeMask returns the linear-gradient alpha mask for scroll view v's
// Behavior.FadingEdge at its current offset, or nil when no edge fades.
func fadingEdgeMask(v *view) *driver.GradientPaint {
	if v.kind != driver.KindScroll {
		return nil
	}
	cfg := v.scrollConfig()
	if cfg.Behavior.FadingEdge.IsNone() {
		return nil
	}
	size := v.frame.Size
	in := cfg.Behavior.ContentInset
	z := driver.Points(v.zoomScale())
	if z <= 0 {
		z = 1
	}
	var viewport, total, offset driver.Points
	if cfg.Horizontal {
		viewport = size.Width
		total = v.size.Width*z + in.Left + in.Right
		offset = v.offset.X + in.Left
	} else {
		viewport = size.Height
		total = v.size.Height*z + in.Top + in.Bottom
		offset = v.offset.Y + in.Top
	}
	start, end := driver.FadingEdges(cfg.Behavior.FadingEdge, viewport, total, offset)
	stops := driver.FadingEdgeStops(start, end, viewport)
	if len(stops) == 0 {
		return nil
	}
	if cfg.Horizontal {
		return &driver.GradientPaint{X0: 0, Y0: 0.5, X1: 1, Y1: 0.5, Stops: stops}
	}
	return &driver.GradientPaint{X0: 0.5, Y0: 0, X1: 0.5, Y1: 1, Stops: stops}
}

func isPinnedSticky(cells []driver.StickyCell, id driver.NodeID) bool {
	for _, c := range cells {
		if c.Cell == id && c.Pinned {
			return true
		}
	}
	return false
}

// snapshotEdges draws scroll view v's edge effects over its children.
// GTK draws nothing of what is behind a widget, so the content fades into
// the background it scrolls over instead of blurring: toward a soft
// edge's side, and evenly under a hard edge's bars, with the hairline.
func snapshotEdges(v *view, snap uintptr) {
	for side := range v.scrollConfig().Edges {
		e := &v.scrollConfig().Edges[side]
		band := e.Band()
		if band <= 0 {
			continue
		}
		r := driver.BandRect(driver.Side(side), v.frame.Size, band)
		x, y, w, h := float32(r.Origin.X), float32(r.Origin.Y), float32(r.Size.Width), float32(r.Size.Height)
		box := grapheneRect{x, y, w, h}
		if e.Drawn() == driver.EdgeEffectSoft {
			x0, y0, x1, y1 := driver.EdgeLine(driver.Side(side))
			start, end := graphenePoint{x + x0*w, y + y0*h}, graphenePoint{x + x1*w, y + y1*h}
			var stops []gskColorStop
			for _, st := range e.SoftTint(driver.UnblurredSoftTint) {
				stops = append(stops, gskColorStop{st.Offset, rgba(st.Color)})
			}
			gtkSnapshotAppendLinear(snap, &box, &start, &end, &stops[0], uintptr(len(stops)))
			continue
		}
		fill := rgba(e.Tint.Faded(driver.UnblurredHardTint))
		gtkSnapshotAppendColor(snap, &fill, &box)
		l := driver.HairlineRect(driver.Side(side), r.Size)
		line := grapheneRect{x + float32(l.Origin.X), y + float32(l.Origin.Y), float32(l.Size.Width), float32(l.Size.Height)}
		color := rgba(e.Line)
		gtkSnapshotAppendColor(snap, &color, &line)
	}
}
