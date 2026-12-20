package driver

import (
	"slices"
	"sync/atomic"
	"testing"
	"time"
	"unicode/utf16"
)

// ltrLine is a line of 10-point characters from start to end, at y.
func ltrLine(start, end int, y Points) CaretLine {
	l := CaretLine{Start: start, End: end, Box: Bounds{Origin: Point{Y: y}, Size: Size{Width: Points(end-start) * 10, Height: 20}}}
	for i := start; i < end; i++ {
		x := Points(i-start) * 10
		l.Clusters = append(l.Clusters, CaretCluster{Start: i, End: i + 1, Left: x, Right: x + 10})
	}
	return l
}

func rangeBox(x, y, w Points) Bounds {
	return Bounds{Origin: Point{X: x, Y: y}, Size: Size{Width: w, Height: 20}}
}

func TestCaretLayoutsHitTestByLineAndAffinity(t *testing.T) {
	// "abcd" wrapped after its 4th character, then "efgh".
	cl := CaretLayout{ltrLine(0, 4, 0), ltrLine(4, 8, 20)}
	if c := cl.HitTest(Point{X: 70, Y: 5}); c != (Caret{4, Upstream}) {
		t.Fatalf("past the wrapped line's end: %+v, want its end upstream", c)
	}
	if r, _ := cl.CaretRect(Caret{4, Upstream}); r != rangeBox(40, 0, 0) {
		t.Fatalf("upstream caret %v, want the first line's end", r)
	}
	if r, _ := cl.CaretRect(Caret{4, Downstream}); r != rangeBox(0, 20, 0) {
		t.Fatalf("downstream caret %v, want the second line's start", r)
	}
	if c := cl.HitTest(Point{X: 16, Y: 90}); c != (Caret{Offset: 6}) {
		t.Fatalf("below the text: %+v, want the nearest edge on the last line", c)
	}
	got := cl.RangeRects(2, 6, nil)
	if want := []Bounds{rangeBox(20, 0, 20), rangeBox(0, 20, 20)}; !slices.Equal(got, want) {
		t.Fatalf("range boxes %v, want %v", got, want)
	}
	if got := cl.RangeRects(3, 3, nil); len(got) != 0 {
		t.Fatalf("an empty range covers %v", got)
	}
	if _, ok := (CaretLayout{}).CaretRect(Caret{}); ok {
		t.Fatal("a layout without lines has a caret")
	}
}

func TestCaretLayoutsSplitRangesByDirection(t *testing.T) {
	// "ab" then "CD" right to left: D at 20..30, C at 30..40.
	l := CaretLine{Start: 0, End: 4, Box: rangeBox(0, 0, 40), Clusters: []CaretCluster{
		{Start: 0, End: 1, Left: 0, Right: 10}, {Start: 1, End: 2, Left: 10, Right: 20},
		{Start: 2, End: 3, Left: 30, Right: 40, RTL: true}, {Start: 3, End: 4, Left: 20, Right: 30, RTL: true},
	}}
	cl := CaretLayout{l}
	if got, want := cl.RangeRects(1, 3, nil), []Bounds{rangeBox(10, 0, 10), rangeBox(30, 0, 10)}; !slices.Equal(got, want) {
		t.Fatalf("a range across the change of direction covers %v, want %v", got, want)
	}
	if c := cl.HitTest(Point{X: 38, Y: 5}); c.Offset != 2 {
		t.Fatalf("near C's start edge: %+v, want 2", c)
	}
	if r, _ := cl.CaretRect(Caret{Offset: 2}); r.Origin.X != 40 {
		t.Fatalf("downstream caret before C at %v, want its right edge", r.Origin.X)
	}
	if r, _ := cl.CaretRect(Caret{2, Upstream}); r.Origin.X != 20 {
		t.Fatalf("upstream caret after b at %v, want b's right edge", r.Origin.X)
	}
}

// TestLazyCaretsDetachedReadLetsAnotherThreadAsk reads lines whose read
// waits on another goroutine that asks for the same lines meanwhile, as
// Linux's waits on the GTK main thread while it draws a selection: the
// other goroutine reads them itself rather than wait on the reader.
func TestLazyCaretsDetachedReadLetsAnotherThreadAsk(t *testing.T) {
	var l LazyCarets
	want := CaretLayout{ltrLine(0, 3, 0)}
	var reads atomic.Int32
	l.SetDetached(func() CaretLayout {
		if reads.Add(1) > 1 {
			return want // the other thread reads for itself
		}
		asked := make(chan CaretLayout)
		go func() { asked <- l.Lines() }()
		select {
		case got := <-asked:
			if len(got) != 1 {
				t.Errorf("other thread got %d lines, want 1", len(got))
			}
		case <-time.After(5 * time.Second):
			t.Fatal("other thread waited on the read")
		}
		return want
	})
	if got := l.Lines(); len(got) != 1 {
		t.Fatalf("got %d lines, want 1", len(got))
	}
}

// TestLazyCaretsDetachedReadOvertakenByDrop drops the layout while a
// detached read runs, which then keeps nothing.
func TestLazyCaretsDetachedReadOvertakenByDrop(t *testing.T) {
	var l LazyCarets
	l.SetDetached(func() CaretLayout {
		l.Drop()
		return CaretLayout{ltrLine(0, 3, 0)}
	})
	if got := l.Lines(); got != nil {
		t.Fatalf("read overtaken by Drop kept %d lines", len(got))
	}
	if got := l.Lines(); got != nil {
		t.Fatalf("dropped carets read %d lines", len(got))
	}
}

// A line's boundary is the same however an engine reports its separator: in
// the line it ends, between it and the next line, or in neither.
func TestLineBoundariesAgreeWhereverEnginesPutSeparators(t *testing.T) {
	cluster := func(a, b int) CaretCluster { return CaretCluster{Start: a, End: b} }
	for _, sep := range []string{"\n", "\r", "\r\n", "\v", "\f", "\u0085", "\u2028", "\u2029"} {
		n := len(utf16.Encode([]rune(sep)))
		// "😀 ⏎⏎xy", "xy" wrapped after x: 😀 is two units, then a space.
		second := 3 + n
		third := second + n
		for included := 0; included <= n; included++ {
			lines := CaretLayout{
				{Start: 0, End: 3 + included, Clusters: []CaretCluster{cluster(0, 2), cluster(2, 3)}},
				{Start: second, End: second + included},
				{Start: third, End: third + 1, Clusters: []CaretCluster{cluster(third, third+1)}},
				{Start: third + 1, End: third + 2, Clusters: []CaretCluster{cluster(third+1, third+2)}},
			}
			want := []LineBoundary{
				{Start: Caret{Offset: 0}, End: Caret{Offset: 3, Affinity: Upstream}, Break: LineHard, Separator: n},
				{Start: Caret{Offset: second}, End: Caret{Offset: second}, Break: LineHard, Separator: n},
				{Start: Caret{Offset: third}, End: Caret{Offset: third + 1, Affinity: Upstream}, Break: LineSoft},
				{Start: Caret{Offset: third + 1}, End: Caret{Offset: third + 2, Affinity: Upstream}, Break: LineEnd},
			}
			for i, w := range want {
				if got, ok := lines.Boundary(i); !ok || got != w {
					t.Errorf("%q with %d units in its lines: line %d = %+v, %v; want %+v", sep, included, i, got, ok, w)
				}
			}
			if _, ok := lines.Boundary(len(lines)); ok {
				t.Errorf("%q: a boundary past the lines", sep)
			}
		}
	}
	// The last line ending in its separator, and an empty text.
	last := CaretLayout{{Start: 0, End: 2, Clusters: []CaretCluster{cluster(0, 1)}}}
	if got, _ := last.Boundary(0); got.Break != LineHard || got.Separator != 1 || got.End != (Caret{Offset: 1, Affinity: Upstream}) {
		t.Errorf("a last line with its separator = %+v", got)
	}
	if got, ok := (CaretLayout{{}}).Boundary(0); !ok || got != (LineBoundary{Break: LineEnd}) {
		t.Errorf("an empty text = %+v, %v", got, ok)
	}
}

func TestMandatoryBreaks(t *testing.T) {
	for _, r := range "\n\r\v\f\u0085\u2028\u2029" {
		if !MandatoryBreak(r) {
			t.Errorf("%U does not break", r)
		}
	}
	for _, r := range " \ta\u200b\u00a0" {
		if MandatoryBreak(r) {
			t.Errorf("%U breaks", r)
		}
	}
}
