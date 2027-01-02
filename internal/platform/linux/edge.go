//go:build linux && !android

package linux

import (
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/scrollbar"
)

// fadingEdgeMask returns the linear-gradient alpha mask for scroll view v's
// non-opaque EdgeEffects (driver.FadeStops) and Behavior.FadingEdge at its
// current offset, or nil when nothing fades the content.
func fadingEdgeMask(v *view) *driver.GradientPaint {
	if v.kind != driver.KindScroll {
		return nil
	}
	return scrollbar.ContentFadeMask(v.scrollConfig(), v.frame.Size, v.size, v.offset, v.zoomScale())
}

func isPinnedSticky(cells []driver.StickyCell, id driver.NodeID) bool {
	for _, c := range cells {
		if c.Cell == id && c.Pinned {
			return true
		}
	}
	return false
}

// snapshotEdges draws scroll view v's edge effects over its children, scaled
// by driver.EdgeStrength so each side shows only as far as content has
// scrolled under its bars. GTK draws nothing of what is behind a widget, so
// over an opaque background the content fades into the tint; over a non-opaque
// background the content fades via fadingEdgeMask (driver.FadeStops) in place
// of the tint, while hard edges still draw their hairline.
func snapshotEdges(v *view, snap uintptr) {
	cfg := v.scrollConfig()
	k := scrollbar.EdgeStrengths(cfg, v.frame.Size, v.size, v.offset, v.zoomScale())
	for side := range cfg.Edges {
		e := &cfg.Edges[side]
		band := e.Band()
		if band <= 0 || k[side] <= 0 {
			continue
		}
		r := driver.BandRect(driver.Side(side), v.frame.Size, band)
		x, y, w, h := float32(r.Origin.X), float32(r.Origin.Y), float32(r.Size.Width), float32(r.Size.Height)
		box := grapheneRect{x, y, w, h}
		if e.Drawn() == driver.EdgeEffectSoft {
			if e.FadesContent() {
				continue
			}
			x0, y0, x1, y1 := driver.EdgeLine(driver.Side(side))
			start, end := graphenePoint{x + x0*w, y + y0*h}, graphenePoint{x + x1*w, y + y1*h}
			var stops []gskColorStop
			for _, st := range e.SoftTint(driver.UnblurredSoftTint * k[side]) {
				stops = append(stops, gskColorStop{st.Offset, rgba(st.Color)})
			}
			gtkSnapshotAppendLinear(snap, &box, &start, &end, &stops[0], uintptr(len(stops)))
			continue
		}
		if !e.FadesContent() {
			fill := rgba(e.Tint.Faded(driver.UnblurredHardTint * k[side]))
			gtkSnapshotAppendColor(snap, &fill, &box)
		}
		if lineColor := e.Line.Faded(k[side]); lineColor&0xff != 0 {
			l := driver.HairlineRect(driver.Side(side), r.Size)
			line := grapheneRect{x + float32(l.Origin.X), y + float32(l.Origin.Y), float32(l.Size.Width), float32(l.Size.Height)}
			color := rgba(lineColor)
			gtkSnapshotAppendColor(snap, &color, &line)
		}
	}
}
