package canvastest

import (
	"fmt"
	"image"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// Pair is two drawings that must make the same pixels.
type Pair struct {
	Name          string
	Width, Height int // points
	Want, Got     *driver.Drawing
	// Tolerance is how far a channel may differ, as players flatten a
	// curve they dash or a curve split apart a little differently along
	// its edges. Slack is the pixels that may differ further: where a
	// dash ends a little apart from a trim, about two columns of pixels
	// across the line at each end, or where a player draws its own
	// curves for an arc.
	Tolerance uint8
	Slack     int
}

// PathPairs returns drawings of what Path measures: a part of a path
// trimmed and stroked, against the path stroked with a dash over the
// same part, and a path rebuilt from its segments, against the path.
// Dashes start afresh on each subpath, so each trimmed path has one.
func PathPairs(text driver.TextEngine) []Pair {
	curve := driver.MustParsePath("M 10 80 C 40 10 65 10 95 80 Q 110 110 120 70 L 150 20")
	circle := (&driver.Path{}).Ellipse(60, 50, 40, 30)
	rect := (&driver.Path{}).RoundRect(20, 20, 120, 60, 12)
	stroke := func() *driver.Drawing {
		d := driver.NewDrawing(text)
		d.SetStrokeColor(driver.RGB(0x1144aa)).SetLineWidth(6).SetLineCap(driver.CapButt)
		return d
	}
	var pairs []Pair
	trim := func(name string, p *driver.Path, from, to float32) {
		total := p.Length()
		// One dash over [from, to], or, wrapping, over [0, to] and from
		// from on.
		want := stroke()
		if from <= to {
			want.SetLineDash(to-from, 2*total+1).SetLineDashOffset(2*total + 1 + to - 2*from)
		} else {
			want.SetLineDash(to, from-to, total-from+1)
		}
		pairs = append(pairs, Pair{
			Name: fmt.Sprintf("trim-%s-%.0f-%.0f", name, from, to), Width: 160, Height: 100,
			Want: want.StrokePath(p), Got: stroke().StrokePath(p.Trim(from, to)), Tolerance: 24, Slack: 48,
		})
	}
	trim("curve", curve, 0, curve.Length())
	trim("curve", curve, 20, 90)
	trim("curve", curve, curve.Length()/3, curve.Length()*0.9)
	trim("circle", circle, 30, 150)
	trim("circle", circle, circle.Length()*0.8, circle.Length()*0.3)
	trim("rect", rect, 50, 300)

	all := driver.MustParsePath("M 10 10 h 30 q 10 0 10 10 c 0 20 -20 30 -40 10 z l 10 30 a 12 6 30 0 1 20 0")
	all.Ellipse(110, 30, 20, 12).RoundRectCorners(70, 55, 60, 35, 2, 6, 10, 14).Arc(30, 75, 12, 0.5, 4, true).
		Rect(140, 60, 12, 30)
	draw := func(p *driver.Path) *driver.Drawing {
		d := driver.NewDrawing(text)
		d.SetFillColor(driver.RGB(0xcc2222)).FillPath(p, driver.EvenOdd)
		return d.SetStrokeColor(driver.RGB(0x1144aa)).SetLineWidth(3).StrokePath(p)
	}
	return append(pairs, Pair{Name: "segments", Width: 160, Height: 100, Want: draw(all), Got: draw(Rebuild(all)), Tolerance: 3, Slack: 8})
}

// Compare returns what is wrong with got, drawn at Scale on white,
// against want, or "".
func (p *Pair) Compare(want, got *image.RGBA) string {
	if n, at := DifferBy(want, got, p.Tolerance); n > p.Slack {
		return fmt.Sprintf("%d pixels differ, the first at %v", n, at)
	}
	return ""
}

// Rebuild makes a path of p's segments.
func Rebuild(p *driver.Path) *driver.Path {
	q := &driver.Path{}
	for s := range p.Segments() {
		switch s.Kind {
		case driver.PathMoveTo:
			q.MoveTo(s.X, s.Y)
		case driver.PathLineTo:
			q.LineTo(s.X, s.Y)
		case driver.PathQuadTo:
			q.QuadTo(s.X1, s.Y1, s.X, s.Y)
		case driver.PathCubicTo:
			q.CubicTo(s.X1, s.Y1, s.X2, s.Y2, s.X, s.Y)
		case driver.PathClose:
			q.ClosePath()
		}
	}
	return q
}
