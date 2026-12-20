//go:build windows

package windows

import (
	"math"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestRunsDescentTakesTheDeepestFontOfTheRange(t *testing.T) {
	runs := []runDescent{{0, 2, 3}, {2, 4, 5}, {4, 6, 2}}
	for _, c := range []struct {
		start, end uint32
		want       float32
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
	w := testWindow()
	st := driver.TextStyle{Font: driver.Font{Family: "Segoe UI", Size: 20, Weight: 400}, Color: driver.RGB(0),
		Decoration: driver.TextDecorationUnderline}
	text := "ag 中文 😀"
	p := w.Prepare(&driver.AttributedText{Text: text, Style: st})
	defer p.Release()
	l := p.Layout(p.Measure(driver.Auto)).(*textLayout)
	defer l.Release()
	if len(l.decorations) != 1 || len(l.lines) != 1 {
		t.Fatalf("%d decorations on %d lines, want one", len(l.decorations), len(l.lines))
	}
	runs := runFontDescents(l.layout)
	if len(runs) < 2 {
		t.Fatalf("drawn in %d runs, want the fallback fonts' own", len(runs))
	}
	deepest := float32(0)
	for _, r := range runs {
		deepest = max(deepest, r.descent)
	}
	m := metricsOf(st.Font)
	t.Logf("Segoe UI's descent %v, the runs' %+v", m.descent*20, runs)
	d := l.decorations[0]
	thick := d.r.bottom - d.r.top
	top := st.UnderlineTop(float64(-m.underline*20-thick/2), float64(thick), float64(deepest))
	if got, want := d.r.top, l.lines[0].baseline+float32(top); math.Abs(float64(got-want)) > 0.01 {
		t.Errorf("underline top %v, want %v below the deepest run font's descent %v (runs %+v)", got, want, deepest, runs)
	}
}

// A clipped text keeps the underline of its last shown line whole.
func TestClippedTextKeepsItsLastLinesUnderline(t *testing.T) {
	w := testWindow()
	st := driver.TextStyle{Font: driver.Font{Family: "Segoe UI", Size: 20, Weight: 400}, Color: driver.RGB(0),
		Decoration: driver.TextDecorationUnderline, DecorationStyle: driver.DecorationWavy}
	p := w.Prepare(&driver.AttributedText{Text: "gypq gypq gypq gypq", Style: st, MaxLines: 1, Ellipsize: driver.EllipsizeClip})
	defer p.Release()
	size := p.Measure(60)
	l := p.Layout(size).(*textLayout)
	defer l.Release()
	if l.clip.empty() || len(l.decorations) == 0 {
		t.Fatalf("clip %+v with %d decorations, want a clipped underline", l.clip, len(l.decorations))
	}
	under := l.decorations[len(l.decorations)-1].r
	if under.bottom <= l.clip.bottom {
		t.Skipf("the underline ends at %v, inside the clip's %v", under.bottom, l.clip.bottom)
	}
	ink := l.inkBounds(driver.Bounds{Size: size})
	if ink.bottom < under.bottom {
		t.Errorf("ink bounds end at %v, above the underline's %v past the clip at %v", ink.bottom, under.bottom, l.clip.bottom)
	}
}

// A shifted span's underline moves with it, below its own descenders, and
// one shifted within a shifted line moves by its own shift.
func TestUnderlineFollowsBaselineShifts(t *testing.T) {
	w := testWindow()
	st := driver.TextStyle{Font: driver.Font{Family: "Segoe UI", Size: 20, Weight: 400}, Color: driver.RGB(0),
		Decoration: driver.TextDecorationUnderline}
	up, down := st, st
	up.BaselineShift, down.BaselineShift = 6, -4
	text := "ab cd ef"
	p := w.Prepare(&driver.AttributedText{Text: text, Style: st, Spans: []driver.TextSpan{
		{Start: 0, End: 3, Style: st}, {Start: 3, End: 6, Style: up}, {Start: 6, End: 8, Style: down},
	}})
	defer p.Release()
	l := p.Layout(p.Measure(driver.Auto)).(*textLayout)
	defer l.Release()
	if len(l.decorations) != 3 {
		t.Fatalf("%d decorations, want one a span", len(l.decorations))
	}
	plain, raised, lowered := l.decorations[0].r.top, l.decorations[1].r.top, l.decorations[2].r.top
	if math.Abs(float64(plain-raised-6)) > 0.01 || math.Abs(float64(lowered-plain-4)) > 0.01 {
		t.Errorf("underline tops %v, %v, %v; want the shifted ones 6 above and 4 below", plain, raised, lowered)
	}
}
