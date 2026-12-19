package driver

import "hash/maphash"

// ClipPath is CSS's clip-path inset(): the view, what it holds and the
// pointer's reach are cut to a rectangle inside its border box, with
// rounded corners. Its edges are resolved against the view's size where
// it is drawn, so a transition between a length and a percentage moves
// through their sum, as CSS's calc() does.
type ClipPath struct {
	// Insets is how far each edge moves in, in points; a negative inset
	// moves it out.
	Insets Edges
	// Fractions is how far each edge moves in as a fraction of the box's
	// height (top and bottom) or width (left and right), besides Insets.
	Fractions Edges
	// Radii round the rectangle's corners, fitted as a border's are.
	Radii Corners
}

// ClipPath returns the clip path s cuts its view to, nil for none.
func (s *ViewStyle) ClipPath() *ClipPath {
	if s == nil || s.Effects == nil {
		return nil
	}
	return s.Effects.ClipPath
}

// Rect returns the rectangle p clips a box of size to, in the box's
// coordinates, and its corners fitted to it. A rectangle whose edges
// cross is empty.
func (p *ClipPath) Rect(size Size) (Bounds, Corners) {
	top := p.Insets.Top + p.Fractions.Top*size.Height
	right := p.Insets.Right + p.Fractions.Right*size.Width
	bottom := p.Insets.Bottom + p.Fractions.Bottom*size.Height
	left := p.Insets.Left + p.Fractions.Left*size.Width
	w, h := max(size.Width-left-right, 0), max(size.Height-top-bottom, 0)
	r := Bounds{Origin: Point{X: left, Y: top}, Size: Size{Width: w, Height: h}}
	return r, p.Radii.Fit(r.Size)
}

// Contains reports whether pt, in the box's coordinates, is inside what
// p leaves of a box of size, its rounded corners included.
func (p *ClipPath) Contains(size Size, pt Point) bool {
	r, c := p.Rect(size)
	x, y := pt.X-r.Origin.X, pt.Y-r.Origin.Y
	if x < 0 || y < 0 || x > r.Size.Width || y > r.Size.Height {
		return false
	}
	inCorner := func(rad, dx, dy Points) bool {
		if rad <= 0 || dx >= rad || dy >= rad {
			return true
		}
		ex, ey := rad-dx, rad-dy
		return ex*ex+ey*ey <= rad*rad
	}
	w, h := r.Size.Width, r.Size.Height
	return inCorner(c.TopLeft, x, y) && inCorner(c.TopRight, w-x, y) &&
		inCorner(c.BottomRight, w-x, h-y) && inCorner(c.BottomLeft, x, h-y)
}

// Equal reports whether p and o clip alike, nil being no clip.
func (p *ClipPath) Equal(o *ClipPath) bool {
	if p == nil || o == nil {
		return p == o
	}
	return *p == *o
}

// WriteHash writes a structural hash of p into h.
func (p *ClipPath) WriteHash(h *maphash.Hash) {
	if p == nil {
		h.WriteByte(0)
		return
	}
	h.WriteByte(1)
	maphash.WriteComparable(h, *p)
}

// MixClipPaths returns the clip path t of the way from a to b, edge by
// edge and corner by corner; b at once when either is nil, as CSS
// changes a clip path to or from none.
func MixClipPaths(a, b *ClipPath, t float64) *ClipPath {
	if a == nil || b == nil || *a == *b {
		return b
	}
	return &ClipPath{
		Insets:    mixEdges(a.Insets, b.Insets, t),
		Fractions: mixEdges(a.Fractions, b.Fractions, t),
		Radii: Corners{max(mixPoints(a.Radii.TopLeft, b.Radii.TopLeft, t), 0), max(mixPoints(a.Radii.TopRight, b.Radii.TopRight, t), 0),
			max(mixPoints(a.Radii.BottomRight, b.Radii.BottomRight, t), 0), max(mixPoints(a.Radii.BottomLeft, b.Radii.BottomLeft, t), 0)},
	}
}

// LoneBlur returns the radius of filters that are one Blur or none, and
// false for any other list: only such a list transitions, its radius
// moving from one to the other, as NSH's does.
func LoneBlur(filters []Filter) (Points, bool) {
	switch {
	case len(filters) == 0:
		return 0, true
	case len(filters) == 1 && filters[0].Kind == FilterBlur:
		return Points(max(filters[0].Amount, 0)), true
	}
	return 0, false
}

// MixFilters returns the filters t of the way from a to b: a blur's
// radius when each is one Blur or none, else b at once.
func MixFilters(a, b []Filter, t float64) []Filter {
	ra, okA := LoneBlur(a)
	rb, okB := LoneBlur(b)
	if !okA || !okB || ra == rb {
		return b
	}
	r := max(mixPoints(ra, rb, t), 0)
	if r <= 0 {
		return nil
	}
	return []Filter{{Kind: FilterBlur, Amount: float32(r)}}
}
