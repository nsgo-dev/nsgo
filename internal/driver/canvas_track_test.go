package driver

import (
	"math"
	"slices"
	"testing"
)

// shapeCase is a shape op and the plain ops it stands for, as appendEllipseArc and appendRoundRect expand it.
type shapeCase struct {
	name     string
	op       DrawOp
	expanded func(has bool) []DrawOp
}

func shapeCases() []shapeCase {
	return []shapeCase{
		{"arc", DrawOp{Kind: DrawArc, X: 40, Y: 30, R: 25, A0: 0.3, A1: 4.1}, func(has bool) []DrawOp {
			return appendEllipseArc(nil, has, 40, 30, 25, 25, 0, 0.3, 4.1, false)
		}},
		{"arc ccw", DrawOp{Kind: DrawArc, X: 40, Y: 30, R: 25, A0: 0.3, A1: 4.1, CCW: true}, func(has bool) []DrawOp {
			return appendEllipseArc(nil, has, 40, 30, 25, 25, 0, 0.3, 4.1, true)
		}},
		{"full arc", DrawOp{Kind: DrawArc, X: 10, Y: 10, R: 8, A0: 0, A1: 2 * math.Pi}, func(has bool) []DrawOp {
			return appendEllipseArc(nil, has, 10, 10, 8, 8, 0, 0, 2*math.Pi, false)
		}},
		{"ellipse", DrawOp{Kind: DrawEllipse, X: 50, Y: 40, R: 30, RY: 12}, func(bool) []DrawOp {
			ops := []DrawOp{{Kind: DrawMoveTo, X: 80, Y: 40}}
			ops = append(ops, appendEllipseArc(nil, true, 50, 40, 30, 12, 0, 0, 2*math.Pi, false)[1:]...)
			return append(ops, DrawOp{Kind: DrawClosePath})
		}},
		{"round rect", DrawOp{Kind: DrawRoundRect, X: 5, Y: 6, W: 70, H: 40, R: 9}, func(bool) []DrawOp {
			return appendRoundRect(nil, 5, 6, 70, 40, [4]float32{9, 9, 9, 9})
		}},
		{"round rect clamped", DrawOp{Kind: DrawRoundRect, X: 80, Y: 50, W: -30, H: 20, R: 40}, func(bool) []DrawOp {
			return appendRoundRect(nil, 80, 50, -30, 20, [4]float32{40, 40, 40, 40})
		}},
	}
}

// TestTrackedShapesMatchTheirExpansion checks that tracking a shape op gives the same geometry as tracking the plain ops it expands to, with and without a current point and under a transform.
func TestTrackedShapesMatchTheirExpansion(t *testing.T) {
	for _, c := range shapeCases() {
		for _, lead := range []bool{false, true} {
			record := func(d *Drawing, shape []DrawOp) {
				d.Save().Translate(7, -3).Rotate(0.4).Scale(1.5, 0.75)
				d.BeginPath()
				if lead {
					d.MoveTo(-5, -5)
				}
				d.Ops = append(d.Ops, shape...)
				d.LineTo(90, 90)
			}
			got, want := &Drawing{}, &Drawing{}
			record(got, []DrawOp{c.op})
			record(want, c.expanded(lead))
			gt, wt := got.tracked(), want.tracked()
			if !slices.Equal(gt.segs, wt.segs) {
				t.Fatalf("%s (lead %v): segments\n got %v\nwant %v", c.name, lead, gt.segs, wt.segs)
			}
			if gt.cur != wt.cur || gt.start != wt.start || gt.has != wt.has || gt.st != wt.st {
				t.Fatalf("%s (lead %v): state differs: got cur %v start %v has %v, want cur %v start %v has %v", c.name, lead, gt.cur, gt.start, gt.has, wt.cur, wt.start, wt.has)
			}
			for y := float32(-20); y <= 120; y += 7 {
				for x := float32(-20); x <= 120; x += 7 {
					if got.IsPointInPath(x, y, NonZero) != want.IsPointInPath(x, y, NonZero) || got.IsPointInStroke(x, y) != want.IsPointInStroke(x, y) {
						t.Fatalf("%s (lead %v): hit test differs at (%v, %v)", c.name, lead, x, y)
					}
				}
			}
		}
	}
}

// TestPathShapeSegmentsMatchTheirExpansion checks the same for a path's segments and its segments under a drawing's transform.
func TestPathShapeSegmentsMatchTheirExpansion(t *testing.T) {
	for _, c := range shapeCases() {
		for _, lead := range []bool{false, true} {
			got, want := &Path{}, &Path{}
			if lead {
				got.MoveTo(-5, -5)
				want.MoveTo(-5, -5)
			}
			got.op(c.op)
			want.ops = append(want.ops, c.expanded(lead)...)
			if g, w := slices.Collect(got.Segments()), slices.Collect(want.Segments()); !slices.Equal(g, w) {
				t.Fatalf("%s (lead %v): path segments\n got %v\nwant %v", c.name, lead, g, w)
			}
			d := &Drawing{}
			d.Rotate(0.7).Scale(2, 1)
			if g, w := d.pathSegs(got), d.pathSegs(want); !slices.Equal(g, w) {
				t.Fatalf("%s (lead %v): transformed segments\n got %v\nwant %v", c.name, lead, g, w)
			}
		}
	}
}

// drawShapeFrame records a frame of 1,002 arcs, ellipses and round rects, each in a path of its own, and tracks it.
func drawShapeFrame(d *Drawing, frame int) {
	d.Reset()
	shift := float32(frame % 32)
	for i := range 334 {
		x, y := float32(i%20)*24+shift, float32(i/20)*24
		d.BeginPath().Arc(x, y, 10, 0, 5, false).Fill()
		d.BeginPath().Ellipse(x, y, 10, 6).Fill()
		d.BeginPath().RoundRect(x, y, 20, 14, 4).Stroke()
	}
	d.tracked()
}

func TestTrackedShapesZeroAllocInReusedDrawing(t *testing.T) {
	d := NewDrawing(nil)
	drawShapeFrame(d, 0)
	frame := 1
	allocs := testing.AllocsPerRun(20, func() {
		drawShapeFrame(d, frame)
		frame++
	})
	if allocs != 0 {
		t.Fatalf("tracking a reused Drawing's shapes allocated %.2f times per frame, want 0", allocs)
	}
}

func BenchmarkTrackedShapesReused(b *testing.B) {
	d := NewDrawing(nil)
	drawShapeFrame(d, 0)
	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		drawShapeFrame(d, i+1)
	}
}
