//go:build linux && !android

package linux

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/linux/ffi"
)

func TestRunsDescentTakesTheDeepestFontOfTheRange(t *testing.T) {
	runs := []runDescent{{0, 2, 3}, {2, 4, 5}, {4, 6, 2}}
	for _, c := range []struct {
		start, end int
		want       driver.Points
	}{
		{0, 2, 3}, {1, 3, 5}, {4, 6, 2}, {0, 6, 5}, {6, 8, 9},
	} {
		if got := runsDescent(runs, c.start, c.end, 9); got != c.want {
			t.Errorf("[%d, %d) = %v, want %v", c.start, c.end, got, c.want)
		}
	}
}

// An underline clears the descent of the font each of its runs is drawn
// in, a fallback font's included, rather than its span's font's alone.
func TestUnderlineClearsEachRunsFont(t *testing.T) {
	if err := openLibs(); err != nil {
		t.Skip(err)
	}
	w := &window{}
	st := textStyle
	st.Font.Size = 20
	st.Decoration = driver.TextDecorationUnderline
	l := layoutText(t, w, &driver.AttributedText{Text: "ag 中文 😀", Style: st}, driver.Auto)
	if len(l.over) == 0 {
		t.Fatal("no underline")
	}
	p := w.Prepare(&driver.AttributedText{Text: "ag 中文 😀", Style: st}).(*preparedText)
	defer p.Release()
	var fonts []runDescent
	var m lineMetrics
	var baseline float64
	p.w.runPangoOp(textOpLayout, func() {
		p.measureLocked(driver.Auto)
		iter := ffi.PangoLayoutGetIter(p.layout)
		fonts = lineRunDescents(ffi.PangoLayoutIterGetLineReadonly(iter))
		baseline = float64(fromPango(ffi.PangoLayoutIterGetBaseline(iter)))
		ffi.PangoLayoutIterFree(iter)
		m = w.fontLinesLocked(st.Font, uiFontFamily())
	})
	if len(fonts) < 2 {
		t.Fatalf("drawn in %d runs, want the fallback fonts' own", len(fonts))
	}
	deepest := driver.Points(0)
	for _, f := range fonts {
		deepest = max(deepest, f.descent)
	}
	own := w.fontExtent(st.Font, uiFontFamily()).Descent
	t.Logf("the span's font's descent %v, the runs' %+v", own, fonts)
	d := l.over[0]
	want := baseline + st.UnderlineTop(-float64(m.underline), d.t, float64(deepest))
	if diff := d.y - want; diff > 0.01 || diff < -0.01 {
		t.Errorf("underline top %v, want %v below the deepest run font's descent %v", d.y, want, deepest)
	}
}

// A clipped text keeps the underline of its last shown line whole, and
// draws none for the lines it cuts.
func TestClippedTextKeepsItsLastLinesUnderline(t *testing.T) {
	if err := openLibs(); err != nil {
		t.Skip(err)
	}
	w := &window{}
	st := textStyle
	st.Font.Size = 20
	st.Decoration = driver.TextDecorationUnderline
	st.DecorationStyle = driver.DecorationWavy
	l := layoutText(t, w, &driver.AttributedText{Text: "gypq gypq gypq gypq", Style: st, MaxLines: 1,
		Ellipsize: driver.EllipsizeClip}, 60)
	if len(l.over) == 0 {
		t.Fatal("no underline")
	}
	// The pieces of the shown line's underline, none of the lines cut.
	bottom := 0.0
	for _, d := range l.over {
		if d.y != l.over[0].y {
			t.Fatalf("decorations %+v in a box %v high, want the shown line's alone", l.over, l.height)
		}
		_, _, _, b := d.bounds()
		bottom = max(bottom, b)
	}
	if bottom <= float64(l.height) {
		t.Skipf("the underline ends at %v, inside the clip's %v", bottom, l.height)
	}
	data, stride := drawText(t, l, int(l.width)+4, int(bottom)+4)
	ink := 0
	for y := int(l.height) + 1; y < int(bottom); y++ {
		for x := range int(l.width) {
			if pixelAt(data, stride, x, y)[3] > 0x80 {
				ink++
			}
		}
	}
	if ink == 0 {
		t.Errorf("nothing drawn below the clip at %v, where the underline reaches %v", l.height, bottom)
	}
}

// A shifted span's underline moves with it, below its own descenders.
func TestUnderlineFollowsBaselineShifts(t *testing.T) {
	if err := openLibs(); err != nil {
		t.Skip(err)
	}
	w := &window{}
	st := textStyle
	st.Font.Size = 20
	st.Decoration = driver.TextDecorationUnderline
	up, down := st, st
	up.BaselineShift, down.BaselineShift = 6, -4
	l := layoutText(t, w, &driver.AttributedText{Text: "ab cd ef", Style: st, Spans: []driver.TextSpan{
		{Start: 0, End: 3, Style: st}, {Start: 3, End: 6, Style: up}, {Start: 6, End: 8, Style: down},
	}}, driver.Auto)
	if len(l.over) != 3 {
		t.Fatalf("decorations %+v, want one a span", l.over)
	}
	plain, raised, lowered := l.over[0].y, l.over[1].y, l.over[2].y
	if d := plain - raised - 6; d > 0.01 || d < -0.01 {
		t.Errorf("underline tops %v, %v, %v; want the raised one 6 above", plain, raised, lowered)
	}
	if d := lowered - plain - 4; d > 0.01 || d < -0.01 {
		t.Errorf("underline tops %v, %v, %v; want the lowered one 4 below", plain, raised, lowered)
	}
}
