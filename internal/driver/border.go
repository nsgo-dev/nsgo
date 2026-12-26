package driver

import "math"

// SnapBorders returns vs with its border and outline widths in whole pixels at scale pixels a point, as CSS snaps them: down to the pixel below, but never under one. It returns vs itself when they are.
func (vs *ViewStyle) SnapBorders(scale float64) *ViewStyle {
	if scale <= 0 {
		return vs
	}
	snap := func(p Points) Points {
		// The pixels counted apart from the rounding of p, which may hold 3/2.625.
		px := float64(p) * scale
		if whole := math.Round(px); p <= 0 || whole > 0 && math.Abs(px-whole) < 1e-3 {
			return p
		}
		return Points(max(math.Floor(px), 1) / scale)
	}
	width, outline := snap(vs.BorderWidth), snap(vs.Outline.Width)
	b := vs.Borders
	sides := Edges{Top: snap(b.Top), Right: snap(b.Right), Bottom: snap(b.Bottom), Left: snap(b.Left)}
	if width == vs.BorderWidth && outline == vs.Outline.Width && sides == b {
		return vs
	}
	out := *vs
	out.BorderWidth, out.Borders, out.Outline.Width = width, sides, outline
	return &out
}

// Dashed reports whether the style draws dashes or dots.
func (s BorderStyle) Dashed() bool { return s == BorderDashed || s == BorderDotted }

// BorderSide is one side of a border drawn as a line: Line runs along its middle, both its corners included, and Part is the side's share of the box, split from its neighbors along the lines through the corners, as CSS joins sides that differ. A side without a width or a visible color has no Line.
type BorderSide struct {
	Width Points
	Color Color
	Line  []Segment
	Part  [4][2]float64
}

// DashedSides returns the sides, clockwise from the top, of vs's dashed or dotted border on a box of size: each is Line stroked Width wide, cut to Part. It returns nil when every side is the same, which one stroke around the box draws.
func (vs *ViewStyle) DashedSides(size Size) []BorderSide {
	b, c := vs.Borders, vs.BorderColors
	if !vs.BorderStyle.Dashed() || b == (Edges{}) || b == All(b.Top) && c == AllColors(c.Top) || size.Width <= 0 || size.Height <= 0 {
		return nil
	}
	w, h := float64(size.Width), float64(size.Height)
	widths, colors := [4]Points{b.Top, b.Right, b.Bottom, b.Left}, [4]Color{c.Top, c.Right, c.Bottom, c.Left}
	top, right, bottom, left := float64(b.Top), float64(b.Right), float64(b.Bottom), float64(b.Left)
	radii := InnerRadii(vs.Radii(size), Edges{Top: b.Top / 2, Right: b.Right / 2, Bottom: b.Bottom / 2, Left: b.Left / 2})
	// The middle line's corners, clockwise from the top left: the point each is entered at and the curves through it.
	var corners [4][]Segment
	at := 0
	for _, s := range EllipticRect(nil, left/2, top/2, max(w-(left+right)/2, 0), max(h-(top+bottom)/2, 0), radii, vs.ContinuousCorners, false) {
		switch s.Kind {
		case SegmentMove, SegmentLine:
			at = (at + 1) % 4 // the outline starts at the top right corner
			corners[at] = append(corners[at], Segment{Kind: SegmentMove, P: s.P})
		case SegmentCubic:
			corners[at] = append(corners[at], s)
		}
	}
	parts := BorderParts(w, h, b)
	outer := [4][2]float64{{0, 0}, {w, 0}, {w, h}, {0, h}}
	along := [4][2]float64{{1, 0}, {0, 1}, {-1, 0}, {0, -1}}
	sides := make([]BorderSide, 4)
	for i := range sides {
		sides[i] = BorderSide{Width: widths[i], Color: colors[i], Part: parts[i]}
		if widths[i] <= 0 || colors[i]&0xff == 0 {
			continue
		}
		// A square corner's dash starts at the box's edge and its dot touches it.
		end := func(corner int, dir float64) []Segment {
			if len(corners[corner]) > 1 {
				return corners[corner]
			}
			in := 0.0
			if vs.BorderStyle == BorderDotted {
				in = float64(widths[i]) / 2
			}
			p, u := corners[corner][0].P[0], along[i]
			for k := range p {
				if u[k] != 0 {
					p[k] = outer[corner][k] + u[k]*dir*in
				}
			}
			return []Segment{{Kind: SegmentMove, P: [3][2]float64{p}}}
		}
		line := append([]Segment(nil), end(i, 1)...)
		for j, s := range end((i+1)%4, -1) {
			if j == 0 {
				s.Kind = SegmentLine
			}
			line = append(line, s)
		}
		sides[i].Line = line
	}
	return sides
}

// BorderRing returns the outline of the area vs's border fills on a box of size, for an even-odd fill: the box's edge, and its padding box's where the border leaves one.
func (vs *ViewStyle) BorderRing(size Size) []Segment {
	x, y, w, h, inner := vs.ClipBox(size)
	segs := RoundedRect(nil, 0, 0, float64(size.Width), float64(size.Height), vs.Radii(size), vs.ContinuousCorners, false)
	if w > 0 && h > 0 {
		segs = EllipticRect(segs, x, y, w, h, inner, vs.ContinuousCorners, false)
	}
	return segs
}

// BorderParts returns each side's part of a w by h box inside borders of widths, clockwise from the top: its outer corners, then the points where the lines from them through the inner corners meet the box's middle.
func BorderParts(w, h float64, widths Edges) [4][4][2]float64 {
	top, right, bottom, left := float64(widths.Top), float64(widths.Right), float64(widths.Bottom), float64(widths.Left)
	end := func(x, y, dx, dy float64) [2]float64 {
		if dx == 0 && dy == 0 {
			dx, dy = math.Copysign(1, w/2-x), math.Copysign(1, h/2-y)
		}
		k := math.Inf(1)
		if dx != 0 {
			k = w / 2 / math.Abs(dx)
		}
		if dy != 0 {
			k = min(k, h/2/math.Abs(dy))
		}
		return [2]float64{x + dx*k, y + dy*k}
	}
	tl, tr := end(0, 0, left, top), end(w, 0, -right, top)
	br, bl := end(w, h, -right, -bottom), end(0, h, left, -bottom)
	return [4][4][2]float64{
		{{0, 0}, {w, 0}, tr, tl},
		{{w, 0}, {w, h}, br, tr},
		{{w, h}, {0, h}, bl, br},
		{{0, h}, {0, 0}, tl, bl},
	}
}
