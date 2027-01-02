//go:build windows

package windows

import (
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/scrollbar"
)

// A scroll view's edge effects draw over its children, each side's band
// from one copy of what the target holds (backdrop), scaled by
// driver.EdgeStrength so each side shows only as far as content has
// scrolled under its bars: a soft band draws the copy blurred more toward
// the side, a level a time, each fading in along the band through a
// gradient opacity brush and blurring the copy by its whole blur
// (driver.BlurLevel.Total * k), under the tint fading out; a hard band
// draws it evenly blurred under the tint, with the hairline. Over a
// background that is not opaque, fadingEdgeMask fades the scrolled content
// itself (driver.FadeStops) in place of painting the tint overlay.

// fadingEdgeMask returns the linear-gradient alpha mask for scroll view v's
// non-opaque EdgeEffects (driver.FadeStops) and Behavior.FadingEdge at its
// current offset, or nil when nothing fades the content.
func fadingEdgeMask(v *view) *driver.GradientPaint {
	if v.kind != driver.KindScroll {
		return nil
	}
	return scrollbar.ContentFadeMask(v.scrollConfig(), frameOf(v).Size, v.size, v.offset, v.zoomScale())
}

func isPinnedSticky(cells []driver.StickyCell, id driver.NodeID) bool {
	for _, c := range cells {
		if c.Cell == id && c.Pinned {
			return true
		}
	}
	return false
}

// drawEdges draws scroll view v's edge effects at world.
func (p *painter) drawEdges(v *view, world matrix) {
	var copied *comObject
	var triedBackdrop bool
	defer func() {
		if copied != nil {
			copied.release()
		}
	}()
	size := frameOf(v).Size
	cfg := v.scrollConfig()
	k := scrollbar.EdgeStrengths(cfg, size, v.size, v.offset, v.zoomScale())
	for side := range cfg.Edges {
		e := &cfg.Edges[side]
		band := e.Band()
		if band <= 0 || k[side] <= 0 {
			continue
		}
		if !triedBackdrop {
			triedBackdrop = true
			copied = p.backdrop()
		}
		r := driver.BandRect(driver.Side(side), size, band)
		w, h := float32(r.Size.Width), float32(r.Size.Height)
		at := translation(float64(r.Origin.X), float64(r.Origin.Y)).then(world)
		x0, y0, x1, y1 := driver.EdgeLine(driver.Side(side))
		fade := func(from, to driver.Color, start, end float32) *driver.GradientPaint {
			return &driver.GradientPaint{X0: x0, Y0: y0, X1: x1, Y1: y1,
				Stops: []driver.GradientStop{{Color: from, Offset: start}, {Color: to, Offset: end}}}
		}
		blurred := func(sigma driver.Points, mask *driver.GradientPaint) {
			if copied == nil {
				return
			}
			image, release := p.blurBackdrop(copied, float32(sigma))
			if image == nil {
				return
			}
			defer release()
			p.setTransform(at)
			p.pushClipRect(rectF{0, 0, w, h})
			masked := mask != nil && p.pushMask(mask, w, h)
			p.setTransform(identity)
			p.dc.call(dcDrawImage, image.ptr(), 0, 0, d2dInterpolationLinear, 0)
			if masked {
				p.pop()
			}
			p.pop()
		}
		if e.Drawn() == driver.EdgeEffectSoft {
			for _, l := range driver.SoftEdgeLevels() {
				blurred(l.Total*driver.Points(k[side]), fade(driver.RGB(0), driver.RGBA(0, 0), l.Full, l.Gone))
			}
			if !e.FadesContent() {
				p.setTransform(at)
				if brush := p.gradientBrush(&driver.GradientPaint{X0: x0, Y0: y0, X1: x1, Y1: y1, Stops: e.SoftTint(driver.EdgeTint * k[side])}, w, h); brush != nil {
					rect := rectF{0, 0, w, h}
					p.dc.call(rtFillRectangle, uintptr(unsafe.Pointer(&rect)), brush.ptr())
					brush.release()
				}
			}
			continue
		}
		blurred(driver.HardEdgeBlur*driver.Points(k[side]), nil)
		p.setTransform(at)
		if !e.FadesContent() {
			p.fillRect(rectF{0, 0, w, h}, e.Tint.Faded(driver.EdgeTint*k[side]))
		}
		if lineColor := e.Line.Faded(k[side]); lineColor&0xff != 0 {
			line := driver.HairlineRect(driver.Side(side), r.Size)
			p.fillRect(rectF{float32(line.Origin.X), float32(line.Origin.Y),
				float32(line.Origin.X + line.Size.Width), float32(line.Origin.Y + line.Size.Height)}, lineColor)
		}
	}
	p.setTransform(world)
}

// blurBackdrop returns copied blurred by sigma through Direct2D's
// Gaussian blur, and what releases it.
func (p *painter) blurBackdrop(copied *comObject, sigma float32) (*comObject, func()) {
	var effect, out *comObject
	if failed(p.dc.call(dcCreateEffect, uintptr(unsafe.Pointer(&clsidGaussianBlur)), uintptr(unsafe.Pointer(&effect)))) {
		return nil, nil
	}
	effect.call(effectSetValue, 0, d2dPropertyFloat, uintptr(unsafe.Pointer(&sigma)), 4)
	border := uint32(1) // D2D1_BORDER_MODE_HARD
	effect.call(effectSetValue, 2, d2dPropertyEnum, uintptr(unsafe.Pointer(&border)), 4)
	effect.call(effectSetInput, 0, copied.ptr(), 1)
	effect.call(effectGetOutput, uintptr(unsafe.Pointer(&out)))
	if out == nil {
		effect.release()
		return nil, nil
	}
	return out, func() {
		out.release()
		effect.release()
	}
}
