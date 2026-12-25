package driver

import "math"

// BackdropShareSlack is the maximum ratio of a shared backdrop picture's pixel
// area to the sum of its member readers' pixel areas, matching NSH's SHARE_SLACK.
const BackdropShareSlack = 2.0

// BackdropRect is an axis-aligned rectangle in a surface root's point space.
type BackdropRect struct {
	X, Y, W, H float64
}

// BackdropArea pairs a backdrop reader's rectangle in root points with its
// picture dimensions in pixels.
type BackdropArea struct {
	Rect   BackdropRect
	PW, PH int
}

// BackdropCut is the shared union picture's bounds and each member's pixel
// origin inside that picture.
type BackdropCut struct {
	Union   BackdropRect
	Offsets [][2]int
	PW, PH  int
}

// BackdropRectFinite reports whether every coordinate of r is finite.
func BackdropRectFinite(r BackdropRect) bool {
	return !math.IsNaN(r.X) && !math.IsInf(r.X, 0) &&
		!math.IsNaN(r.Y) && !math.IsInf(r.Y, 0) &&
		!math.IsNaN(r.W) && !math.IsInf(r.W, 0) &&
		!math.IsNaN(r.H) && !math.IsInf(r.H, 0)
}

// BackdropRectUnion returns the bounding box of a and b.
func BackdropRectUnion(a, b BackdropRect) BackdropRect {
	x0 := min(a.X, b.X)
	y0 := min(a.Y, b.Y)
	x1 := max(a.X+a.W, b.X+b.W)
	y1 := max(a.Y+a.H, b.Y+b.H)
	return BackdropRect{X: x0, Y: y0, W: x1 - x0, H: y1 - y0}
}

// BackdropRectIntersection returns the overlap of a and b, or false when empty.
func BackdropRectIntersection(a, b BackdropRect) (BackdropRect, bool) {
	x0 := max(a.X, b.X)
	y0 := max(a.Y, b.Y)
	x1 := min(a.X+a.W, b.X+b.W)
	y1 := min(a.Y+a.H, b.Y+b.H)
	if x1 <= x0 || y1 <= y0 {
		return BackdropRect{}, false
	}
	return BackdropRect{X: x0, Y: y0, W: x1 - x0, H: y1 - y0}, true
}

// BackdropRectsMeet reports whether a and b have a non-empty intersection.
func BackdropRectsMeet(a, b BackdropRect) bool {
	_, ok := BackdropRectIntersection(a, b)
	return ok
}

// BackdropRectGrow expands r by by on each side.
func BackdropRectGrow(r BackdropRect, by float64) BackdropRect {
	return BackdropRect{X: r.X - by, Y: r.Y - by, W: r.W + 2*by, H: r.H + 2*by}
}

func wholePixel(v float64) bool {
	return math.Abs(v-math.Round(v)) < 1e-3
}

// CutBackdrops computes the union rectangle, per-member pixel offsets and total
// pixel size for areas at scale. It returns false if areas is empty, any area
// does not align on a whole pixel relative to the union origin, or the total
// pixel size exceeds maxSide (when maxSide > 0).
func CutBackdrops(areas []BackdropArea, scale float64, maxSide int) (BackdropCut, bool) {
	if len(areas) == 0 || scale <= 0 {
		return BackdropCut{}, false
	}
	union := areas[0].Rect
	if !BackdropRectFinite(union) {
		return BackdropCut{}, false
	}
	for _, a := range areas[1:] {
		if !BackdropRectFinite(a.Rect) {
			return BackdropCut{}, false
		}
		union = BackdropRectUnion(union, a.Rect)
	}
	offsets := make([][2]int, len(areas))
	var totalW, totalH int
	for i, a := range areas {
		if a.PW <= 0 || a.PH <= 0 {
			return BackdropCut{}, false
		}
		dx := (a.Rect.X - union.X) * scale
		dy := (a.Rect.Y - union.Y) * scale
		if !wholePixel(dx) || !wholePixel(dy) || dx < -1e-3 || dy < -1e-3 {
			return BackdropCut{}, false
		}
		ox, oy := int(math.Round(dx)), int(math.Round(dy))
		offsets[i] = [2]int{ox, oy}
		totalW = max(totalW, ox+a.PW)
		totalH = max(totalH, oy+a.PH)
	}
	if totalW <= 0 || totalH <= 0 {
		return BackdropCut{}, false
	}
	if maxSide > 0 && (totalW > maxSide || totalH > maxSide) {
		return BackdropCut{}, false
	}
	return BackdropCut{Union: union, Offsets: offsets, PW: totalW, PH: totalH}, true
}

// FitsBackdropSlack reports whether a shared picture of pw by ph pixels stays
// within BackdropShareSlack times the combined pixel area of areas.
func FitsBackdropSlack(areas []BackdropArea, pw, ph int) bool {
	var own float64
	for _, a := range areas {
		own += float64(a.PW) * float64(a.PH)
	}
	return own > 0 && float64(pw)*float64(ph) <= BackdropShareSlack*own
}

// ClusterBackdrops greedily groups backdrop reader areas (in root points with
// their picture pixel sizes at scale) into sets of 2 or more readers that can
// share one backdrop picture: each member aligns on a whole pixel of the set's
// union, the union fits within maxSide (when maxSide > 0), and the union covers
// at most BackdropShareSlack (2x) the sum of its members' pixels.
// Returned slices hold indices into areas.
func ClusterBackdrops(areas []BackdropArea, scale float64, maxSide int) [][]int {
	if len(areas) < 2 || scale <= 0 {
		return nil
	}
	type clusterSet struct {
		members []int
		x, y    float64
		w, h    int
		own     float64
	}
	var sets []clusterSet
	for i, a := range areas {
		if a.PW <= 0 || a.PH <= 0 || !BackdropRectFinite(a.Rect) {
			continue
		}
		px := float64(a.PW) * float64(a.PH)
		joined := false
		for s := range sets {
			set := &sets[s]
			dx := (a.Rect.X - set.x) * scale
			dy := (a.Rect.Y - set.y) * scale
			if !wholePixel(dx) || !wholePixel(dy) {
				continue
			}
			var nx float64
			var nw int
			if dx < 0 {
				nx = a.Rect.X
				nw = max(set.w+int(math.Round(-dx)), a.PW)
			} else {
				nx = set.x
				nw = max(set.w, int(math.Round(dx))+a.PW)
			}
			var ny float64
			var nh int
			if dy < 0 {
				ny = a.Rect.Y
				nh = max(set.h+int(math.Round(-dy)), a.PH)
			} else {
				ny = set.y
				nh = max(set.h, int(math.Round(dy))+a.PH)
			}
			if maxSide > 0 && (nw > maxSide || nh > maxSide) {
				continue
			}
			nown := set.own + px
			if float64(nw)*float64(nh) > BackdropShareSlack*nown {
				continue
			}
			set.x, set.y = nx, ny
			set.w, set.h = nw, nh
			set.own = nown
			set.members = append(set.members, i)
			joined = true
			break
		}
		if !joined {
			sets = append(sets, clusterSet{
				members: []int{i},
				x:       a.Rect.X,
				y:       a.Rect.Y,
				w:       a.PW,
				h:       a.PH,
				own:     px,
			})
		}
	}
	var out [][]int
	for _, set := range sets {
		if len(set.members) > 1 {
			out = append(out, set.members)
		}
	}
	return out
}
