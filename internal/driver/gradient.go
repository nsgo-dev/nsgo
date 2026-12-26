package driver

import (
	"hash/maphash"
	"math"
	"slices"

	"github.com/nsgo-dev/nsgo/internal/geometry"
)

// Gradient is a gradient image, as CSS's linear-gradient(),
// radial-gradient() and conic-gradient() and their repeating forms. A
// view draws its Gradients over its Background, the first on top.
type Gradient struct {
	Kind GradientKind
	// Angle points a linear gradient, in degrees clockwise from up, as
	// CSS's angles: 90 runs left to right, 180 top to bottom. ToCorner,
	// when set, points it at a corner instead, along the angle that
	// depends on the box's shape. A conic gradient starts at Angle.
	Angle    float32
	ToCorner GradientCorner
	// Circle makes a radial gradient a circle rather than an ellipse of
	// the box's proportions; Extent is how far it reaches.
	Circle bool
	Extent GradientExtent
	// Center is where radial and conic gradients start; its zero value is
	// the box's center, and its percentages are of the box's size.
	Center ObjectPosition
	// Stops are the colors, at least one, in order.
	Stops []ColorStop
	// Repeating repeats the stops past the last, as repeating-*-gradient().
	Repeating bool
	// Space is where colors mix between stops.
	Space ColorSpace
}

// GradientKind is a gradient's geometry.
type GradientKind uint8

const (
	// GradientLinear runs along a line through the box's center.
	GradientLinear GradientKind = iota
	// GradientRadial spreads out from Center to its Extent.
	GradientRadial
	// GradientConic turns around Center, the stops at fractions of a turn.
	GradientConic
)

// GradientCorner points a linear gradient at a corner: CSS's "to top
// right".
type GradientCorner uint8

const (
	ToTopLeft GradientCorner = iota + 1
	ToTopRight
	ToBottomRight
	ToBottomLeft
)

// GradientExtent is how far a radial gradient's last stop reaches.
type GradientExtent uint8

const (
	// ExtentFarthestCorner, the zero value, reaches the farthest corner,
	// as CSS's default.
	ExtentFarthestCorner GradientExtent = iota
	ExtentClosestSide
	ExtentClosestCorner
	ExtentFarthestSide
)

// ColorStop is a color at a place along a gradient: a percentage of its
// line (of a turn for a conic gradient) or a length from its start. An
// auto At, the zero value, spreads the stop evenly between its neighbors.
type ColorStop struct {
	Color Color
	At    Length
}

// Equal reports whether s and o describe the same color stop.
func (s ColorStop) Equal(o ColorStop) bool {
	return s == o
}

// WriteHash writes a structural hash of s into h.
func (s ColorStop) WriteHash(h *maphash.Hash) {
	maphash.WriteComparable(h, s.Color)
	maphash.WriteComparable(h, s.At)
}

// GradientPaint is a gradient resolved against a box, what platforms
// draw. Its geometry is in fractions of the box's width and height, so it
// stretches with the box, and its stops run from 0 to 1, sorted, repeats
// laid out and mixed so that platforms can blend each pair of stops
// channel by channel in sRGB, unpremultiplied, and pad past the ends.
type GradientPaint struct {
	Kind GradientKind
	// X0, Y0 to X1, Y1 is a linear gradient's line, from its first stop to
	// its last.
	X0, Y0, X1, Y1 float32
	// CX, CY is the center of radial and conic gradients; RX and RY are a
	// radial gradient's radii, where its last stop is.
	CX, CY, RX, RY float32
	// Angle is where a conic gradient's first stop is, in degrees
	// clockwise from up.
	Angle float32
	Stops []GradientStop
}

// maxStops bounds the stops a repeating gradient lays out.
const maxStops = 512

// Paint resolves g against a box of size: what platforms draw. It
// reports false when g has no stops.
func (g *Gradient) Paint(size Size) (GradientPaint, bool) {
	if len(g.Stops) == 0 {
		return GradientPaint{}, false
	}
	w, h := float64(size.Width), float64(size.Height)
	p := GradientPaint{Kind: g.Kind}
	var line float64 // what lengths of stops are fractions of
	// reach is how far, in units of the gradient line, the box goes.
	reach := 1.0
	switch g.Kind {
	case GradientLinear:
		angle := float64(g.Angle) * math.Pi / 180
		if g.ToCorner != 0 {
			angle = cornerAngle(g.ToCorner, w, h)
		}
		s, c := math.Sincos(angle)
		line = math.Abs(w*s) + math.Abs(h*c)
		dx, dy := s*line/2, -c*line/2
		p.X0, p.Y0 = fraction(w/2-dx, w), fraction(h/2-dy, h)
		p.X1, p.Y1 = fraction(w/2+dx, w), fraction(h/2+dy, h)
	case GradientRadial:
		at := g.Center.Place(size, Size{})
		cx, cy := float64(at.X), float64(at.Y)
		rx, ry := radialRadii(g.Circle, g.Extent, cx, cy, w, h)
		line = rx
		p.CX, p.CY = fraction(cx, w), fraction(cy, h)
		p.RX, p.RY = fraction(rx, w), fraction(ry, h)
		if rx > 0 && ry > 0 {
			for _, corner := range [4][2]float64{{0, 0}, {w, 0}, {w, h}, {0, h}} {
				reach = max(reach, math.Hypot((corner[0]-cx)/rx, (corner[1]-cy)/ry))
			}
		}
	case GradientConic:
		at := g.Center.Place(size, Size{})
		p.CX, p.CY = fraction(float64(at.X), w), fraction(float64(at.Y), h)
		p.Angle = g.Angle
	}
	stops := resolveStops(g.Stops, line)
	first, last := stops[0].Offset, stops[len(stops)-1].Offset
	if period := last - first; g.Repeating && period > 0 {
		stops = repeatStops(stops, period, float32(reach))
	}
	if g.Kind == GradientRadial {
		// Stops past the ending shape reach further out: the radii grow
		// to the last one, inside the box.
		end := min(max(stops[len(stops)-1].Offset, 1), float32(reach))
		p.RX, p.RY = p.RX*end, p.RY*end
		for i := range stops {
			stops[i].Offset /= end
		}
	}
	p.Stops = mixStops(clipStops(stops), g.Space)
	return p, true
}

// fraction is v as a fraction of side, 0 for an empty side.
func fraction(v, side float64) float32 {
	if side <= 0 {
		return 0
	}
	return float32(v / side)
}

// cornerAngle is the angle of a gradient to a corner of a w by h box:
// into the corner's quadrant, perpendicular to the line through the two
// corners beside it, so that both lie halfway along it.
func cornerAngle(c GradientCorner, w, h float64) float64 {
	a := math.Atan(max(h, 1e-6) / max(w, 1e-6))
	switch c {
	case ToTopRight:
		return a
	case ToBottomRight:
		return math.Pi - a
	case ToBottomLeft:
		return math.Pi + a
	}
	return 2*math.Pi - a
}

// radialRadii returns the radii of a radial gradient's ending shape
// centered at cx, cy in a w by h box.
func radialRadii(circle bool, extent GradientExtent, cx, cy, w, h float64) (float64, float64) {
	nearX, nearY := math.Abs(min(cx, w-cx)), math.Abs(min(cy, h-cy))
	farX, farY := math.Abs(max(cx, w-cx)), math.Abs(max(cy, h-cy))
	if circle {
		var r float64
		switch extent {
		case ExtentClosestSide:
			r = min(nearX, nearY)
		case ExtentFarthestSide:
			r = max(farX, farY)
		case ExtentClosestCorner:
			r = math.Hypot(nearX, nearY)
		default:
			r = math.Hypot(farX, farY)
		}
		return r, r
	}
	// An ellipse to a corner keeps the proportions of the one to its sides.
	switch extent {
	case ExtentClosestSide:
		return nearX, nearY
	case ExtentFarthestSide:
		return farX, farY
	case ExtentClosestCorner:
		return nearX * math.Sqrt2, nearY * math.Sqrt2
	}
	return farX * math.Sqrt2, farY * math.Sqrt2
}

// resolveStops places stops as CSS does: lengths against line, the first
// and last at the ends when auto, each at least the one before it, the
// rest spread evenly between their neighbors.
func resolveStops(in []ColorStop, line float64) []GradientStop {
	out := make([]GradientStop, len(in), len(in)+1)
	nan := float32(math.NaN())
	for i, s := range in {
		out[i] = GradientStop{Color: s.Color, Offset: nan}
		if pct, ok := s.At.Percent(); ok {
			out[i].Offset = pct / 100
		} else if pt, ok := s.At.Points(); ok {
			switch {
			case line > 0:
				out[i].Offset = float32(float64(pt) / line)
			case pt > 0:
				out[i].Offset = 1
			default:
				out[i].Offset = 0
			}
		}
	}
	n := len(out)
	if out[0].Offset != out[0].Offset {
		out[0].Offset = 0
	}
	if out[n-1].Offset != out[n-1].Offset {
		out[n-1].Offset = 1
	}
	most := float32(math.Inf(-1))
	for i := range out {
		if out[i].Offset == out[i].Offset {
			most = max(most, out[i].Offset)
			out[i].Offset = most
		}
	}
	for i := 1; i < n; {
		if out[i].Offset == out[i].Offset {
			i++
			continue
		}
		start, end := i-1, i
		for out[end].Offset != out[end].Offset {
			end++
		}
		a, b := out[start].Offset, out[end].Offset
		for k := i; k < end; k++ {
			out[k].Offset = a + (b-a)*float32(k-start)/float32(end-start)
		}
		i = end
	}
	if n == 1 {
		out = append(out, GradientStop{Color: out[0].Color, Offset: 1})
		out[0].Offset = 0
	}
	return out
}

// repeatStops lays out copies of stops, period apart, from at most 0 to
// at least reach.
func repeatStops(stops []GradientStop, period, reach float32) []GradientStop {
	first := stops[0].Offset
	k := float32(math.Floor(float64(first / period)))
	// Rounded before the subtraction, so arm64 cannot fuse the two and the stops match amd64's (#6079).
	start := first - float32(k*period)
	if start > 0 {
		start -= period
	}
	var out []GradientStop
	for offset := start - first; offset+first < reach && len(out) < maxStops; offset += period {
		for _, s := range stops {
			out = append(out, GradientStop{Color: s.Color, Offset: s.Offset + offset})
		}
	}
	return out
}

// clipStops cuts stops to the gradient from 0 to 1, with the colors
// there in place of what lies outside.
func clipStops(stops []GradientStop) []GradientStop {
	if withinEnds(stops) {
		return stops
	}
	out := stops[:0:0]
	for i, s := range stops {
		if i > 0 {
			prev := stops[i-1]
			for _, edge := range [2]float32{0, 1} {
				if prev.Offset < edge && s.Offset > edge {
					t := (edge - prev.Offset) / (s.Offset - prev.Offset)
					out = append(out, GradientStop{Color: MixColors(prev.Color, s.Color, t, ColorSpaceSRGB), Offset: edge})
				}
			}
		}
		if s.Offset >= 0 && s.Offset <= 1 {
			out = append(out, s)
		}
	}
	if len(out) == 0 {
		// Every stop is on one side: the gradient is that side's color.
		c := stops[len(stops)-1].Color
		if stops[0].Offset > 1 {
			c = stops[0].Color
		}
		return []GradientStop{{0, c}, {1, c}}
	}
	if out[0].Offset > 0 {
		out = append([]GradientStop{{0, out[0].Color}}, out...)
	}
	if out[len(out)-1].Offset < 1 {
		out = append(out, GradientStop{1, out[len(out)-1].Color})
	}
	return out
}

// mixStops adds stops between each pair, so that blending them channel
// by channel follows space within about one 8-bit step: bisected where
// the curve strays, at most 32 per pair. It returns stops itself when
// none is needed.
func mixStops(stops []GradientStop, space ColorSpace) []GradientStop {
	var scratch [64]GradientStop
	out := scratch[:0]
	for i, s := range stops {
		if i > 0 {
			prev := stops[i-1]
			if prev.Color != s.Color && s.Offset > prev.Offset && !blendsExactly(prev.Color, s.Color, space) {
				mixer := geometry.NewPairMixer(prev.Color, s.Color, space)
				budget := 32
				out = bisect(out, &mixer, prev.Offset, s.Offset, 0, 1, mixer.At(0), mixer.At(1), &budget)
			}
		}
		out = append(out, s)
	}
	if len(out) == len(stops) {
		return stops
	}
	return slices.Clone(out)
}

// blendsExactly reports whether bisecting a and b cannot add a stop,
// because blending their channels already matches mixing them in space.
// A pair with one transparent end is not such a pair: its mix at that end
// is 0, black, which the samples beside it stray from.
func blendsExactly(a, b Color, space ColorSpace) bool {
	if a.IsDeferred() || b.IsDeferred() {
		return false
	}
	aa, ba := uint8(a), uint8(b)
	if aa == 0 || ba == 0 {
		return aa == ba
	}
	return a>>8 == b>>8 || space == ColorSpaceSRGB && aa == ba
}

// bisect appends the stops strictly between t0 and t1, whose colors are
// c0 and c1, of the pair from offset from to offset to that sampling the
// mixer needs.
func bisect(out []GradientStop, mixer *geometry.PairMixer, from, to, t0, t1 float32, c0, c1 Color, budget *int) []GradientStop {
	if *budget <= 0 {
		return out
	}
	mid := (t0 + t1) / 2
	want := mixer.At(mid)
	if colorDistance(want, MixColors(c0, c1, 0.5, blendChannels)) <= 1 {
		return out
	}
	*budget--
	out = bisect(out, mixer, from, to, t0, mid, c0, want, budget)
	out = append(out, GradientStop{Color: want, Offset: from + float32((to-from)*mid)})
	return bisect(out, mixer, from, to, mid, t1, want, c1, budget)
}

// withinEnds reports whether stops already run from 0 to 1 with none
// outside, so that clipping leaves them as they are.
func withinEnds(stops []GradientStop) bool {
	if len(stops) < 2 || stops[0].Offset != 0 || stops[len(stops)-1].Offset != 1 {
		return false
	}
	for _, s := range stops {
		if !(s.Offset >= 0 && s.Offset <= 1) {
			return false
		}
	}
	return true
}

// colorDistance is the largest difference between two colors' channels,
// in 8-bit steps.
func colorDistance(a, b Color) int {
	d := 0
	for shift := 0; shift < 32; shift += 8 {
		x, y := int(a>>shift&0xff), int(b>>shift&0xff)
		d = max(d, x-y, y-x)
	}
	return d
}

// ColorAt returns the gradient's color at fraction t of its line, as
// platforms blend it: for those that draw a gradient pixel by pixel.
func (p *GradientPaint) ColorAt(t float32) Color {
	s := p.Stops
	if len(s) == 0 {
		return 0
	}
	if t <= s[0].Offset {
		return s[0].Color
	}
	for i := 1; i < len(s); i++ {
		if t <= s[i].Offset {
			a, b := s[i-1], s[i]
			if b.Offset <= a.Offset {
				return b.Color
			}
			return MixColors(a.Color, b.Color, (t-a.Offset)/(b.Offset-a.Offset), blendChannels)
		}
	}
	return s[len(s)-1].Color
}

// Equal reports whether two paints draw the same.
func (p *GradientPaint) Equal(o *GradientPaint) bool {
	if p == o {
		return true
	}
	if p == nil || o == nil || len(p.Stops) != len(o.Stops) {
		return false
	}
	a, b := *p, *o
	a.Stops, b.Stops = nil, nil
	if a.Kind != b.Kind || a.X0 != b.X0 || a.Y0 != b.Y0 || a.X1 != b.X1 || a.Y1 != b.Y1 ||
		a.CX != b.CX || a.CY != b.CY || a.RX != b.RX || a.RY != b.RY || a.Angle != b.Angle {
		return false
	}
	for i := range p.Stops {
		if p.Stops[i] != o.Stops[i] {
			return false
		}
	}
	return true
}
