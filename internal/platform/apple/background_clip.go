//go:build darwin

package apple

import (
	"math"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// GlyphPath returns a new path of the outlines of l's shown glyphs in
// top-down view coordinates, its text drawn in box: hidden runs and color
// glyphs without outlines add nothing. The caller releases it.
func (l *Layout) GlyphPath(box CGRect) uintptr {
	path := cgPathCreateMutable()
	if l == nil || l.empty() {
		return path
	}
	lines, baselines, _ := l.placed()
	var glyphs []uint16
	var positions []CGPoint
	for i, line := range lines {
		o := baselines[i]
		clip := math.Inf(1)
		if line == l.truncated && l.clip > 0 {
			clip = l.clip
		}
		runs := ctLineGetGlyphRuns(line)
		for k := range cfArrayGetCount(runs) {
			run := cfArrayGetValueAtIndex(runs, k)
			attrs := ctRunGetAttributes(run)
			if cfDictionaryGetValue(attrs, attrHidden) != 0 {
				continue
			}
			font := cfDictionaryGetValue(attrs, attrFont)
			if font == 0 {
				continue
			}
			n := ctRunGetGlyphCount(run)
			if n <= 0 {
				continue
			}
			glyphs = growSlice(glyphs, n)
			positions = growSlice(positions, n)
			ctRunGetGlyphs(run, cfRange{}, &glyphs[0])
			ctRunGetPositions(run, cfRange{}, &positions[0])
			for j, glyph := range glyphs {
				x := float64(o.X) + float64(positions[j].X)
				if x >= clip {
					continue
				}
				// Glyphs stand upright in top-down view coordinates.
				m := affine{A: 1, D: -1, X: float64(box.Origin.X) + x, Y: float64(box.Origin.Y) + float64(o.Y) - float64(positions[j].Y)}
				if outline := ctFontCreatePathForGlyph(font, glyph, &m); outline != 0 {
					cgPathAddPath(path, outline)
					cgPathRelease(outline)
				}
			}
		}
	}
	return path
}

func growSlice[T any](s []T, n int) []T {
	if cap(s) < n {
		return make([]T, n)
	}
	return s[:n]
}

// PaintClippedBackground draws background and gradients, the first on top,
// over a width by height box, only inside the glyphs of l's text laid out
// in box in top-down view coordinates.
func PaintClippedBackground(ctx uintptr, l *Layout, box CGRect, background driver.Color, gradients []driver.GradientPaint, width, height float64) {
	if ctx == 0 || l == nil || width <= 0 || height <= 0 || background&0xff == 0 && len(gradients) == 0 {
		return
	}
	ensureCanvas()
	path := l.GlyphPath(box)
	defer cgPathRelease(path)
	cgContextSaveGState(ctx)
	defer cgContextRestoreGState(ctx)
	cgContextBeginPath(ctx)
	cgContextAddPath(ctx, path)
	if cgContextIsPathEmpty(ctx) {
		return
	}
	cgContextClip(ctx)
	if background&0xff != 0 {
		c := CGColor(background)
		cgContextSetFillColor(ctx, c)
		Release(c)
		cgContextFillRect(ctx, Rect(0, 0, width, height))
	}
	for i := len(gradients) - 1; i >= 0; i-- {
		paintTextGradient(ctx, &gradients[i], width, height)
	}
}

// paintTextGradient draws gradient p in a top-down context over a width by
// height box.
func paintTextGradient(ctx uintptr, p *driver.GradientPaint, width, height float64) {
	grad := cgGradient(p.Stops)
	if grad == 0 {
		return
	}
	defer Release(grad)
	switch p.Kind {
	case driver.GradientLinear:
		cgContextDrawLinearGradient(ctx, grad, float64(p.X0)*width, float64(p.Y0)*height,
			float64(p.X1)*width, float64(p.Y1)*height, padEnds)
	case driver.GradientRadial:
		rx, ry := float64(p.RX)*width, float64(p.RY)*height
		if rx <= 0 || ry <= 0 {
			return
		}
		cgContextSaveGState(ctx)
		cgContextTranslateCTM(ctx, float64(p.CX)*width, float64(p.CY)*height)
		cgContextScaleCTM(ctx, rx, ry)
		cgContextDrawRadialGradient(ctx, grad, 0, 0, 0, 0, 0, 1, padEnds)
		cgContextRestoreGState(ctx)
	case driver.GradientConic:
		cx, cy := float64(p.CX)*width, float64(p.CY)*height
		// CSS starts the angle up and turns clockwise; this context is flipped.
		start := float64(p.Angle)*math.Pi/180 - math.Pi/2
		if cgContextDrawConicGradient != nil {
			cgContextDrawConicGradient(ctx, grad, cx, cy, start)
			return
		}
		const wedges = 360
		r := 2 * math.Hypot(width, height)
		for i := range wedges {
			a0 := start + 2*math.Pi*float64(i)/wedges
			a1 := start + 2*math.Pi*float64(i+1)/wedges + 0.01
			c := CGColor(p.ColorAt((float32(i) + 0.5) / wedges))
			cgContextSetFillColor(ctx, c)
			Release(c)
			cgContextBeginPath(ctx)
			cgContextMoveToPoint(ctx, cx, cy)
			cgContextAddArc(ctx, cx, cy, r, a0, a1, 0)
			cgContextClosePath(ctx)
			cgContextFillPath(ctx)
		}
	}
}
