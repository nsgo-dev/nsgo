package miniprogram

import (
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestTextIndentsEachParagraphsFirstLine(t *testing.T) {
	e := NewTextEngine(&approx{})
	at := plain("aa bb cc\ndd")
	at.Style.Indent = 10
	p := e.Prepare(at)
	// 5 points a character: "aa bb cc" is 40, after the 10-point indent.
	if s := p.Measure(driver.Auto); s.Width != 50 || s.Height != 24 {
		t.Fatalf("unbounded = %+v", s)
	}
	l := p.Layout(driver.Size{Width: 30, Height: 48}).(*TextLayout)
	if g := runs(l); strings.Join(g, "|") != "aa|bb cc|dd" {
		t.Fatalf("runs = %q, want the indented first line to break at the 20 points left", g)
	}
	if x := []driver.Points{l.runs[0].x, l.runs[1].x, l.runs[2].x}; x[0] != 10 || x[1] != 0 || x[2] != 10 {
		t.Fatalf("lines start at %v, want each paragraph's first indented", x)
	}
	lines := l.TextLines()
	if lines[0].Bounds.Origin.X != 10 || lines[0].Bounds.Size.Width != 10 {
		t.Fatalf("first line box = %+v", lines[0].Bounds)
	}
	if c := l.HitTest(driver.Point{X: 12, Y: 6}); c.Offset != 0 {
		t.Fatalf("a hit past the indent = %+v", c)
	}
	at.Style.RTL = true
	l = e.Prepare(at).Layout(driver.Size{Width: 30, Height: 48}).(*TextLayout)
	if l.runs[0].x != 10 {
		t.Fatalf("right to left first line at %v, want its indent on the right", l.runs[0].x)
	}
	// A word too wide for the indented line breaks at the room it leaves.
	long := plain("abcdefgh")
	long.Style.Indent = 10
	if g := runs(e.Prepare(long).Layout(driver.Size{Width: 20, Height: 100})); strings.Join(g, "|") != "ab|cdef|gh" {
		t.Fatalf("long word runs = %q", g)
	}
}

func TestViewCSSWritesItsClipPath(t *testing.T) {
	st := driver.DefaultViewStyle
	v := &view{style: &st}
	v.style.Effects = &driver.Effects{ClipPath: &driver.ClipPath{Insets: driver.Edges{Top: 4}, Fractions: driver.Edges{Left: .1}, Radii: driver.Corners{TopLeft: 6}}}
	v.style.Transition = driver.Transition{Duration: 200e6}
	css := viewCSS(v, nil)
	if !strings.Contains(css, "clip-path:inset(4px 0px 0px 10% round 6px 0px 0px 0px);") || !strings.Contains(css, "-webkit-clip-path:inset(") {
		t.Fatalf("css = %q", css)
	}
	if !strings.Contains(css, "clip-path 200ms") {
		t.Fatalf("the clip path does not transition: %q", css)
	}
	v.style.Effects = &driver.Effects{Filters: []driver.Filter{{Kind: driver.FilterBlur, Amount: 4}}}
	if css := viewCSS(v, nil); !strings.Contains(css, "filter 200ms") {
		t.Fatalf("a lone blur does not transition: %q", css)
	}
	v.style.Effects = &driver.Effects{Filters: []driver.Filter{{Kind: driver.FilterGrayscale, Amount: 1}}}
	if css := viewCSS(v, nil); strings.Contains(css, "filter 200ms") {
		t.Fatalf("a grayscale filter transitions: %q", css)
	}
}

func TestScreenClipsToTheClipPath(t *testing.T) {
	m, _ := mounted()
	m.mount(&driver.MountBatch{Items: []driver.MountItem{
		{Kind: driver.ItemViewStyle, ID: 2, ViewStyle: &driver.ViewStyle{Opacity: 1, Background: driver.RGB(0xff0000),
			Effects: &driver.Effects{ClipPath: &driver.ClipPath{Insets: driver.Edges{Top: 10, Left: 20}, Fractions: driver.Edges{Right: .5}}}}},
	}})
	_, r := painted(m)
	// View 2 is 200 × 100; the clip leaves 80 × 90 at 20, 10, before its background.
	if !r.has("rect(20 10 80 90)", "clip()", "fillStyle=rgba(255,0,0,1)", "fill()") {
		t.Fatalf("the view is not cut to its clip path before it draws:\n%s", strings.Join(r.log, "\n"))
	}
}
