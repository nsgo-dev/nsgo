package driver

import "testing"

func TestSnapBordersToWholePixels(t *testing.T) {
	for _, c := range []struct{ width, scale, want float64 }{
		{1, 1, 1}, {1.25, 1, 1}, {.5, 1, 1}, {0, 1, 0}, {1, 1.5, 1 / 1.5}, {1, 1.25, .8}, {2, 1.5, 2},
		{.5, 2, .5}, {1.25, 2, 1}, {3 / 2.625, 2.625, 3 / 2.625}, {1, 2.625, 2 / 2.625}, {.1, 3, 1. / 3},
	} {
		vs := &ViewStyle{BorderWidth: Points(c.width), Borders: Edges{Left: Points(c.width)}, Outline: Outline{Width: Points(c.width)}}
		got := vs.SnapBorders(c.scale)
		if w := Points(c.want); got.BorderWidth != w || got.Borders != (Edges{Left: w}) || got.Outline.Width != w {
			t.Errorf("%v at %v is %v, %v and %v, want %v", c.width, c.scale, got.BorderWidth, got.Borders, got.Outline.Width, w)
		}
		if again := got.SnapBorders(c.scale); again != got {
			t.Errorf("%v at %v moves again to %v", c.width, c.scale, again.BorderWidth)
		}
	}
}

func TestDashedSides(t *testing.T) {
	size := Size{Width: 90, Height: 60}
	style := func(b Edges, c EdgeColors) *ViewStyle {
		return &ViewStyle{BorderStyle: BorderDashed, Borders: b, BorderColors: c}
	}
	if style(All(4), AllColors(RGB(1))).DashedSides(size) != nil {
		t.Error("equal sides are not one stroke")
	}
	sides := style(Edges{Top: 2, Bottom: 6}, EdgeColors{Top: RGB(1), Right: RGB(2), Bottom: RGB(3)}).DashedSides(size)
	if len(sides) != 4 || sides[0].Line == nil || sides[1].Line != nil || sides[2].Line == nil || sides[3].Line != nil {
		t.Fatalf("sides %+v, want lines at the top and the bottom", sides)
	}
	// The bottom goes from right to left in the middle of its width.
	line := sides[2].Line
	if len(line) != 2 || line[0].P[0] != [2]float64{90, 57} || line[1].P[0] != [2]float64{0, 57} || sides[2].Width != 6 || sides[2].Color != RGB(3) {
		t.Errorf("the bottom is %+v", sides[2])
	}
	rounded := style(Edges{Top: 2, Bottom: 6}, AllColors(RGB(1)))
	rounded.CornerRadius = 12
	if line := rounded.DashedSides(size)[0].Line; len(line) != 4 || line[1].Kind != SegmentCubic || line[2].Kind != SegmentLine || line[3].Kind != SegmentCubic {
		t.Errorf("a rounded top is %+v, want an arc, a line and an arc", line)
	}
}
