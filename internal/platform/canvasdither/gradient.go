package canvasdither

import (
	"image"
	"math"
	"slices"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// Gradient draws a canvas gradient's pixels.
type Gradient struct {
	// m maps the target's pixels to the gradient's own space.
	m      [6]float64
	alpha  float64
	spread driver.GradientSpread
	spans  []span
	at     func(x, y float64) (t float64, ok bool)
}

// span is the colors between two stops: each channel, straight and from 0 to
// 1, is k[i]*t + b[i], in the order blue, green, red, alpha. It ends before
// t.
type span struct {
	end  float64
	k, b [4]float64
}

// NewGradient returns g under alpha for a target whose pixels m maps to the
// canvas's points: (x, y) to (m[0]*x + m[2]*y + m[4], m[1]*x + m[3]*y + m[5]).
// It returns nil for a gradient that is one color or has no direction, which
// has no steps to hide.
func NewGradient(g *driver.CanvasGradient, m [6]float64, alpha float64) *Gradient {
	f := func(v float32) float64 { return float64(v) }
	stops := slices.Clone(g.Stops)
	for i := range stops {
		stops[i].Offset = min(max(stops[i].Offset, 0), 1)
	}
	slices.SortStableFunc(stops, func(a, b driver.GradientStop) int {
		return int(math.Copysign(1, f(a.Offset-b.Offset))) * b2i(a.Offset != b.Offset)
	})
	flat := !slices.ContainsFunc(stops, func(s driver.GradientStop) bool { return s.Color != stops[0].Color })
	if flat || !(alpha > 0) {
		return nil
	}
	if own := g.Matrix(); own != [6]float32{1, 0, 0, 1, 0, 0} {
		a, b, c, d, e, ff := f(own[0]), f(own[1]), f(own[2]), f(own[3]), f(own[4]), f(own[5])
		det := a*d - b*c
		if det == 0 || math.IsNaN(det) {
			return nil
		}
		m = compose([6]float64{d / det, -b / det, -c / det, a / det, (c*ff - d*e) / det, (b*e - a*ff) / det}, m)
	}
	d := &Gradient{m: m, alpha: min(alpha, 1), spread: g.Spread, spans: spans(stops)}
	switch {
	case g.Conic:
		d.spread = driver.SpreadPad
		cx, cy, from := f(g.X1), f(g.Y1), f(g.Angle)
		d.at = func(x, y float64) (float64, bool) {
			t := (math.Atan2(y-cy, x-cx) - from) / (2 * math.Pi)
			return t - math.Floor(t), true
		}
	case g.Radial:
		d.at = radial(f(g.X1), f(g.Y1), max(f(g.R1), 0), f(g.X2), f(g.Y2), max(f(g.R2), 0))
	default:
		dx, dy := f(g.X2)-f(g.X1), f(g.Y2)-f(g.Y1)
		if l := dx*dx + dy*dy; l > 0 {
			kx, ky, k0 := dx/l, dy/l, -(f(g.X1)*dx+f(g.Y1)*dy)/l
			d.at = func(x, y float64) (float64, bool) { return kx*x + ky*y + k0, true }
		}
	}
	if d.at == nil {
		return nil
	}
	return d
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

// compose returns the matrix that applies n, then m.
func compose(m, n [6]float64) [6]float64 {
	return [6]float64{
		m[0]*n[0] + m[2]*n[1], m[1]*n[0] + m[3]*n[1],
		m[0]*n[2] + m[2]*n[3], m[1]*n[2] + m[3]*n[3],
		m[0]*n[4] + m[2]*n[5] + m[4], m[1]*n[4] + m[3]*n[5] + m[5],
	}
}

// spans returns the colors between stops, which are in order, and past them.
func spans(stops []driver.GradientStop) []span {
	channels := func(c driver.Color) [4]float64 {
		r, g, b, a := c.Components()
		return [4]float64{b, g, r, a}
	}
	first, last := stops[0], stops[len(stops)-1]
	out := []span{{end: float64(first.Offset), b: channels(first.Color)}}
	for i := 1; i < len(stops); i++ {
		t0, t1 := float64(stops[i-1].Offset), float64(stops[i].Offset)
		if t1 <= t0 {
			continue
		}
		s := span{end: t1}
		c0, c1 := channels(stops[i-1].Color), channels(stops[i].Color)
		for j := range c0 {
			s.k[j] = (c1[j] - c0[j]) / (t1 - t0)
			s.b[j] = c0[j] - s.k[j]*t0
		}
		out = append(out, s)
	}
	return append(out, span{end: math.Inf(1), b: channels(last.Color)})
}

// radial returns where a point lies between two circles, as the web's
// createRadialGradient: the largest t whose circle, its radius not negative,
// passes through it. It is nil for circles that are the same or both points.
func radial(x0, y0, r0, x1, y1, r1 float64) func(x, y float64) (float64, bool) {
	dx, dy, dr := x1-x0, y1-y0, r1-r0
	if dr == 0 && (r0 == 0 || dx == 0 && dy == 0) {
		return nil
	}
	a := dx*dx + dy*dy - dr*dr
	return func(x, y float64) (float64, bool) {
		px, py := x-x0, y-y0
		b, c := px*dx+py*dy+r0*dr, px*px+py*py-r0*r0
		if a == 0 {
			if b == 0 {
				return 0, false
			}
			t := c / (2 * b)
			return t, r0+t*dr >= 0
		}
		disc := b*b - a*c
		if disc < 0 {
			return 0, false
		}
		root := math.Sqrt(disc)
		t, u := (b+root)/a, (b-root)/a
		if t < u {
			t, u = u, t
		}
		if r0+t*dr >= 0 {
			return t, true
		}
		return u, r0+u*dr >= 0
	}
}

// Draw writes the gradient over r, pixels of the target, dithered, to pix, zero
// so far, as premultiplied BGRA in rows of stride bytes. The pixels do not
// depend on r.
func (g *Gradient) Draw(pix []byte, stride int, r image.Rectangle) {
	w := r.Dx()
	split(r.Dy(), w*r.Dy(), func(from, to int) {
		var s *span
		start := math.Inf(1)
		for y := from; y < to; y++ {
			py := float64(r.Min.Y+y) + 0.5
			ex, ey := g.m[2]*py+g.m[4], g.m[3]*py+g.m[5]
			rises := &pattern[(r.Min.Y+y)&(Side-1)]
			out := pix[stride*y:][:4*w]
			for x := range w {
				px := float64(r.Min.X+x) + 0.5
				t, ok := g.at(g.m[0]*px+ex, g.m[1]*px+ey)
				if !ok || math.IsNaN(t) {
					continue
				}
				switch g.spread {
				case driver.SpreadRepeat:
					t -= math.Floor(t)
				case driver.SpreadReflect:
					if t = math.Mod(math.Abs(t), 2); t > 1 {
						t = 2 - t
					}
				}
				if s == nil || t < start || t >= s.end {
					start = math.Inf(-1)
					for i := range g.spans {
						if s = &g.spans[i]; t < s.end {
							break
						}
						start = s.end
					}
				}
				up := rises[(r.Min.X+x)&(Side-1)]
				a := (s.k[3]*t + s.b[3]) * g.alpha * 255
				o := out[4*x : 4*x+4 : 4*x+4]
				o[3] = byte(a + up)
				o[0] = byte(a*min(s.k[0]*t+s.b[0], 1) + up)
				o[1] = byte(a*min(s.k[1]*t+s.b[1], 1) + up)
				o[2] = byte(a*min(s.k[2]*t+s.b[2], 1) + up)
			}
		}
	})
}
