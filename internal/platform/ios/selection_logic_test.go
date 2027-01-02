package ios

import (
	"math"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/textselect"
)

func almostEqual(a, b, tol float64) bool {
	return math.Abs(a-b) <= tol
}

func TestSelectionCaretGeometry(t *testing.T) {
	t.Run("upright scaled", func(t *testing.T) {
		c, ok := newSelectionCaret(driver.Point{X: 120, Y: 70}, driver.Point{X: 120, Y: 110})
		if !ok {
			t.Fatal("expected valid caret")
		}
		if mid := c.mid(); mid != (driver.Point{X: 120, Y: 90}) {
			t.Fatalf("mid = %v, want (120, 90)", mid)
		}
		if !almostEqual(c.length(), 40, 1e-6) {
			t.Fatalf("length = %v, want 40", c.length())
		}
		if !almostEqual(c.angle(), 0, 1e-6) {
			t.Fatalf("angle = %v, want 0", c.angle())
		}
		lr := c.loupeRect(2)
		if lr != (driver.Bounds{Origin: driver.Point{X: 119, Y: 70}, Size: driver.Size{Width: 2, Height: 40}}) {
			t.Fatalf("loupeRect = %v", lr)
		}
	})

	t.Run("rotated 90 clockwise", func(t *testing.T) {
		// Vertical caret (0, 20) rotated +90 deg CW becomes (-20, 0).
		c, ok := newSelectionCaret(driver.Point{X: 200, Y: 150}, driver.Point{X: 180, Y: 150})
		if !ok {
			t.Fatal("expected valid caret")
		}
		if mid := c.mid(); mid != (driver.Point{X: 190, Y: 150}) {
			t.Fatalf("mid = %v, want (190, 150)", mid)
		}
		if !almostEqual(c.length(), 20, 1e-6) {
			t.Fatalf("length = %v, want 20", c.length())
		}
		if !almostEqual(c.angle(), math.Pi/2, 1e-6) {
			t.Fatalf("angle = %v, want pi/2", c.angle())
		}
		lr := c.loupeRect(2)
		if lr != (driver.Bounds{Origin: driver.Point{X: 180, Y: 149}, Size: driver.Size{Width: 20, Height: 2}}) {
			t.Fatalf("loupeRect = %v", lr)
		}
	})

	t.Run("rotated 30 clockwise", func(t *testing.T) {
		rad := 30 * math.Pi / 180
		dx, dy := -20*math.Sin(rad), 20*math.Cos(rad)
		c, ok := newSelectionCaret(driver.Point{X: 100, Y: 100}, driver.Point{X: driver.Points(100 + dx), Y: driver.Points(100 + dy)})
		if !ok {
			t.Fatal("expected valid caret")
		}
		if !almostEqual(c.length(), 20, 1e-3) {
			t.Fatalf("length = %v, want 20", c.length())
		}
		if !almostEqual(c.angle(), rad, 1e-3) {
			t.Fatalf("angle = %v, want %v", c.angle(), rad)
		}
		lr := c.loupeRect(2)
		if lr.Size.Width < 9 || lr.Size.Height < 17 {
			t.Fatalf("loupeRect = %v, expected tilted bounding box", lr)
		}
	})

	t.Run("collapsed or non-finite rejected", func(t *testing.T) {
		if _, ok := newSelectionCaret(driver.Point{X: 10, Y: 10}, driver.Point{X: 10, Y: 10}); ok {
			t.Fatal("collapsed caret should be rejected")
		}
		inf := driver.Points(math.Inf(1))
		if _, ok := newSelectionCaret(driver.Point{X: inf, Y: 0}, driver.Point{X: 0, Y: 20}); ok {
			t.Fatal("infinite caret should be rejected")
		}
		nan := driver.Points(math.NaN())
		if _, ok := newSelectionCaret(driver.Point{X: nan, Y: 0}, driver.Point{X: 0, Y: 20}); ok {
			t.Fatal("NaN caret should be rejected")
		}
	})
}

func TestPlaneHelpers(t *testing.T) {
	if !planeInvertible(driver.Point{}, driver.Point{X: 2, Y: 0}, driver.Point{X: 0, Y: 2}) {
		t.Fatal("scaled plane should be invertible")
	}
	if !planeInvertible(driver.Point{X: 10, Y: 20}, driver.Point{X: 10, Y: 21}, driver.Point{X: 9, Y: 20}) {
		t.Fatal("rotated plane should be invertible")
	}
	if planeInvertible(driver.Point{X: 5, Y: 5}, driver.Point{X: 5, Y: 5}, driver.Point{X: 5, Y: 5}) {
		t.Fatal("zero-scaled plane should not be invertible")
	}
	if planeInvertible(driver.Point{X: 0, Y: 0}, driver.Point{X: 0, Y: 0}, driver.Point{X: 0, Y: 1}) {
		t.Fatal("edge-on plane should not be invertible")
	}

	r := untransformedLayoutRect(driver.Point{X: 230, Y: 130}, driver.Size{Width: 160, Height: 60}, driver.Point{X: 0.5, Y: 0.5})
	if r != (driver.Bounds{Origin: driver.Point{X: 150, Y: 100}, Size: driver.Size{Width: 160, Height: 60}}) {
		t.Fatalf("untransformedLayoutRect = %v", r)
	}

	zOrigin := zoomPlaneOrigin(driver.Point{X: 20, Y: 30}, driver.Point{X: 100, Y: 50}, 2.5)
	if zOrigin != (driver.Point{X: -20, Y: 10}) {
		t.Fatalf("zoomPlaneOrigin = %v, want (-20, 10)", zOrigin)
	}

	u, ok := unionSelectionRects([]driver.Bounds{
		{Origin: driver.Point{X: 10, Y: 20}, Size: driver.Size{Width: 30, Height: 10}},
		{Origin: driver.Point{X: driver.Points(math.NaN()), Y: 0}, Size: driver.Size{Width: 5, Height: 5}},
		{Origin: driver.Point{X: 25, Y: 40}, Size: driver.Size{Width: 50, Height: 20}},
	})
	if !ok || u != (driver.Bounds{Origin: driver.Point{X: 10, Y: 20}, Size: driver.Size{Width: 65, Height: 40}}) {
		t.Fatalf("unionSelectionRects = %v, %v", u, ok)
	}
}

// fakeMonoTexts simulates iOS's selection model over transformed/zoomed planes
// using monospace 10x20 glyph metrics.
type fakeMonoTexts struct {
	texts  []string
	frames []driver.Bounds
	planes []*textselect.Plane
}

func (f *fakeMonoTexts) Len() int                  { return len(f.texts) }
func (f *fakeMonoTexts) Content(i int) string      { return f.texts[i] }
func (f *fakeMonoTexts) Frame(i int) driver.Bounds { return f.frames[i] }
func (f *fakeMonoTexts) Key(i int) uint64          { return uint64(i + 1) }
func (f *fakeMonoTexts) OffsetAt(i int, p driver.Point) int {
	x := float64(p.X - f.frames[i].Origin.X)
	if x <= 0 {
		return 0
	}
	n := len(f.texts[i])
	o := int(math.Round(x / 10))
	return min(max(o, 0), n)
}
func (f *fakeMonoTexts) RangeRects(i, start, end int, out []driver.Bounds) []driver.Bounds {
	if end <= start {
		return out
	}
	return append(out, driver.Bounds{
		Origin: driver.Point{X: driver.Points(start * 10), Y: 0},
		Size:   driver.Size{Width: driver.Points((end - start) * 10), Height: 20},
	})
}

func (f *fakeMonoTexts) layoutPoint(drawn driver.Point) driver.Point {
	return textselect.LayoutPoint(drawn, len(f.texts), func(i int) (*textselect.Plane, driver.Bounds) {
		return f.planes[i], f.frames[i]
	})
}

func (f *fakeMonoTexts) caret(m *driver.SelectionModel, h driver.SelectionHandle) (selectionCaret, bool) {
	start, end, ok := m.Bounds()
	if !ok {
		return selectionCaret{}, false
	}
	pos := start
	if h == driver.HandleEnd {
		pos = end
	}
	box := f.frames[pos.Text]
	p0 := driver.Point{X: box.Origin.X + driver.Points(pos.Offset*10), Y: box.Origin.Y}
	p1 := driver.Point{X: p0.X, Y: p0.Y + 20}
	if pl := f.planes[pos.Text]; pl != nil {
		p0 = pl.Out(driver.Point{X: p0.X - pl.Origin.X, Y: p0.Y - pl.Origin.Y})
		p1 = pl.Out(driver.Point{X: p1.X - pl.Origin.X, Y: p1.Y - pl.Origin.Y})
	}
	return newSelectionCaret(p0, p1)
}

func TestTransformedSelectionModelMapping(t *testing.T) {
	// Container laid out at (150, 100), size (160, 60), scaled 2x around center (230, 130).
	// Local (x, y) draws at (70 + 2*x, 70 + 2*y).
	scaledPlane := &textselect.Plane{
		Origin: driver.Point{X: 150, Y: 100},
		Into: func(p driver.Point) driver.Point {
			return driver.Point{X: (p.X - 70) / 2, Y: (p.Y - 70) / 2}
		},
		Out: func(p driver.Point) driver.Point {
			return driver.Point{X: 70 + p.X*2, Y: 70 + p.Y*2}
		},
	}

	// Container laid out at (150, 150), size (160, 60), rotated +90 deg CW around center (230, 180).
	// Local (x, y) relative to center (80, 30) -> (-dy, dx) + (230, 180) = (260 - y, 100 + x).
	rot90Plane := &textselect.Plane{
		Origin: driver.Point{X: 150, Y: 150},
		Into: func(p driver.Point) driver.Point {
			return driver.Point{X: p.Y - 100, Y: 260 - p.X}
		},
		Out: func(p driver.Point) driver.Point {
			return driver.Point{X: 260 - p.Y, Y: 100 + p.X}
		},
	}

	// Zoomed scroll viewport at (20, 20), zoomed 2.5x, scrolled by (50, 0) in zoomed points.
	// Local (x, y) draws at (20 + 2.5*x - 50, 20 + 2.5*y) = (-30 + 2.5*x, 20 + 2.5*y).
	zoomOrigin := zoomPlaneOrigin(driver.Point{X: 20, Y: 20}, driver.Point{X: 50, Y: 0}, 2.5)
	zoomPlane := &textselect.Plane{
		Origin: zoomOrigin,
		Into: func(p driver.Point) driver.Point {
			return driver.Point{X: (p.X + 30) / 2.5, Y: (p.Y - 20) / 2.5}
		},
		Out: func(p driver.Point) driver.Point {
			return driver.Point{X: -30 + p.X*2.5, Y: 20 + p.Y*2.5}
		},
	}

	for _, tc := range []struct {
		name      string
		plane     *textselect.Plane
		origin    driver.Point
		wantLen   float64
		wantAngle float64
	}{
		{"scaled 2x", scaledPlane, driver.Point{X: 150, Y: 100}, 40, 0},
		{"rotated 90", rot90Plane, driver.Point{X: 150, Y: 150}, 20, math.Pi / 2},
		{"zoomed 2.5x scrolled", zoomPlane, zoomOrigin, 50, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ft := &fakeMonoTexts{
				texts: []string{"alpha beta gamma", "delta epsilon zeta"},
				frames: []driver.Bounds{
					{Origin: tc.origin, Size: driver.Size{Width: 160, Height: 20}},
					{Origin: driver.Point{X: tc.origin.X, Y: tc.origin.Y + 20}, Size: driver.Size{Width: 180, Height: 20}},
				},
				planes: []*textselect.Plane{tc.plane, tc.plane},
			}
			var model driver.SelectionModel

			// Long-press on drawn "beta" (local x=75, y=10 -> middle of "beta").
			betaDrawn := tc.plane.Out(driver.Point{X: 75, Y: 10})
			model.SelectWordAt(ft, ft.layoutPoint(betaDrawn))
			if got := model.Text(ft); got != "beta" {
				t.Fatalf("SelectWordAt(beta) = %q, want beta", got)
			}

			// Verify end handle caret stands at the drawn end of "beta" (local x=100, y=0..20).
			endCaret, ok := ft.caret(&model, driver.HandleEnd)
			if !ok {
				t.Fatal("missing end caret")
			}
			wantTop := tc.plane.Out(driver.Point{X: 100, Y: 0})
			wantBot := tc.plane.Out(driver.Point{X: 100, Y: 20})
			if !almostEqual(float64(endCaret.top.X), float64(wantTop.X), 1e-3) ||
				!almostEqual(float64(endCaret.top.Y), float64(wantTop.Y), 1e-3) ||
				!almostEqual(float64(endCaret.bottom.X), float64(wantBot.X), 1e-3) ||
				!almostEqual(float64(endCaret.bottom.Y), float64(wantBot.Y), 1e-3) {
				t.Fatalf("end caret = (%v -> %v), want (%v -> %v)", endCaret.top, endCaret.bottom, wantTop, wantBot)
			}
			if !almostEqual(endCaret.length(), tc.wantLen, 1e-3) {
				t.Fatalf("end caret length = %v, want %v", endCaret.length(), tc.wantLen)
			}
			if !almostEqual(endCaret.angle(), tc.wantAngle, 1e-3) {
				t.Fatalf("end caret angle = %v, want %v", endCaret.angle(), tc.wantAngle)
			}

			// Drag end handle with a grab offset of (+4, +12) in drawn space to drawn end of "gamma" (local x=160, y=10).
			grab := driver.Point{X: 4, Y: 12}
			gammaEndDrawn := tc.plane.Out(driver.Point{X: 160, Y: 10})
			finger := driver.Point{X: gammaEndDrawn.X + grab.X, Y: gammaEndDrawn.Y + grab.Y}
			target := driver.Point{X: finger.X - grab.X, Y: finger.Y - grab.Y}
			model.MoveHandle(ft, driver.HandleEnd, ft.layoutPoint(target))
			if got := model.Text(ft); got != "beta gamma" {
				t.Fatalf("MoveHandle(end -> gamma) = %q, want %q", got, "beta gamma")
			}

			// Long-press sweep from "alpha" on line 0 to "epsilon" on line 1.
			alphaDrawn := tc.plane.Out(driver.Point{X: 25, Y: 10})
			epsilonDrawn := tc.plane.Out(driver.Point{X: 95, Y: 30})
			model.SelectWordAt(ft, ft.layoutPoint(alphaDrawn))
			model.Drag(ft, ft.layoutPoint(epsilonDrawn))
			if got := model.Text(ft); got != "alpha beta gamma\ndelta epsilon" {
				t.Fatalf("sweep(alpha -> epsilon) = %q", got)
			}
		})
	}
}
