//go:build darwin

package apple

import (
	"math"
	"testing"
	"unicode/utf16"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestTextIndentStartsParagraphsIn lays out each paragraph's first line
// from the indent, the lines it wraps onto from the edge, and widens the
// text by it, through the framesetter and a cut last line alike.
func TestTextIndentStartsParagraphsIn(t *testing.T) {
	style := func(indent driver.Points) driver.TextStyle {
		return driver.TextStyle{Font: driver.Font{Size: 13, Weight: 400}, Color: driver.RGB(0), Indent: indent}
	}
	caretX := func(at *driver.AttributedText, width driver.Points, offset int) float64 {
		t.Helper()
		p := TextEngine{}.Prepare(at)
		defer p.Release()
		size := p.Measure(width)
		if !width.IsAuto() {
			size.Width = width
		}
		l := p.Layout(size)
		defer l.Release()
		r, ok := driver.CaretRect(l, driver.Caret{Offset: offset})
		if !ok {
			t.Fatalf("%q: no caret at %d", at.Text, offset)
		}
		return float64(r.Origin.X)
	}
	near := func(a, b float64) bool { return math.Abs(a-b) < 0.5 }

	plain := driver.AttributedText{Text: "Hello\nWorld", Style: style(0)}
	indented := driver.AttributedText{Text: "Hello\nWorld", Style: style(20)}
	pw, iw := TextEngine{}.Prepare(&plain), TextEngine{}.Prepare(&indented)
	if a, b := pw.Measure(driver.Auto).Width, iw.Measure(driver.Auto).Width; !near(float64(b-a), 20) {
		t.Errorf("indented width %v, plain %v: want 20 wider", b, a)
	}
	pw.Release()
	iw.Release()
	for _, offset := range []int{0, 6} {
		if x := caretX(&indented, driver.Auto, offset); !near(x, 20) {
			t.Errorf("caret at %d = %v, want the indent", offset, x)
		}
	}
	// One line, which skips the framesetter without an indent.
	if x := caretX(&driver.AttributedText{Text: "abc", Style: style(20)}, driver.Auto, 0); !near(x, 20) {
		t.Errorf("one line's caret = %v, want the indent", x)
	}
	// A wrapped paragraph's second line starts at the edge.
	long := driver.AttributedText{Text: "word word word word word word word word", Style: style(20)}
	p := TextEngine{}.Prepare(&long)
	l := p.Layout(driver.Size{Width: 100, Height: p.Measure(100).Height})
	lines := l.(interface{ TextLines() []driver.TextLine }).TextLines()
	if len(lines) < 2 {
		t.Fatalf("lines = %d, want it wrapped", len(lines))
	}
	if r, ok := driver.CaretRect(l, driver.Caret{Offset: lines[1].Start}); !ok || r.Origin.X > 0.5 {
		t.Errorf("the second line starts at %v, want the edge", r.Origin.X)
	}
	l.Release()
	p.Release()
	// A text cut to one line keeps its indent before the ellipsis.
	cut := driver.AttributedText{Text: "word word word word word word word word", Style: style(20), MaxLines: 1, Ellipsize: driver.EllipsizeTail}
	if x := caretX(&cut, 100, 0); !near(x, 20) {
		t.Errorf("a cut line's caret = %v, want the indent", x)
	}
}

// TestTextIndentFollowsCoreTextParagraphs checks that the lines the measured width counts as indented are those CoreText starts at the indent, after a paragraph separator but not after a line separator.
func TestTextIndentFollowsCoreTextParagraphs(t *testing.T) {
	for _, sep := range []string{"\n", "\r", "\r\n", "\u2029", "\u2028", "\u0085", "\v", "\f"} {
		at := driver.AttributedText{Text: "a" + sep + "b", Style: driver.TextStyle{Font: driver.Font{Size: 13, Weight: 400}, Color: driver.RGB(0), Indent: 20}}
		p := TextEngine{}.Prepare(&at)
		l := p.Layout(p.Measure(driver.Auto))
		lines := l.(interface{ TextLines() []driver.TextLine }).TextLines()
		starts := p.(*prepared).startsParagraph(len(utf16.Encode([]rune(at.Text))) - 1)
		if want := map[bool]float64{true: 20, false: 0}[starts]; len(lines) != 2 || math.Abs(float64(lines[1].Bounds.Origin.X)-want) > 0.5 {
			t.Errorf("%q: lines %+v, but startsParagraph says %t", sep, lines, starts)
		}
		l.Release()
		p.Release()
	}
}
