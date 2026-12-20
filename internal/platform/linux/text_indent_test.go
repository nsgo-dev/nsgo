//go:build linux && !android

package linux

import (
	"math"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestTextIndentsEachParagraph checks that Pango lays the first line of each paragraph out past the indent, with its caret there, and that the measured width makes room for it.
func TestTextIndentsEachParagraph(t *testing.T) {
	if err := openLibs(); err != nil {
		t.Skip(err)
	}
	w := &window{}
	const indent = 24
	plain := driver.AttributedText{Text: "One\nTwo", Style: driver.TextStyle{Font: driver.Font{Size: 16, Weight: 400}}}
	indented := plain
	indented.Style.Indent = indent
	measure := func(text *driver.AttributedText) driver.Size {
		p := w.Prepare(text)
		defer p.Release()
		return p.Measure(driver.Auto)
	}
	a, b := measure(&plain), measure(&indented)
	if math.Abs(float64(b.Width-a.Width-indent)) > 1 || a.Height != b.Height {
		t.Errorf("indented size %+v, want %+v widened by %d", b, a, indent)
	}
	p := w.Prepare(&indented)
	defer p.Release()
	l := p.Layout(b)
	defer l.Release()
	hit, ok := l.(driver.TextHitTester)
	if !ok {
		t.Fatalf("%T is not a TextHitTester", l)
	}
	for _, offset := range []int{0, 4} {
		r, ok := hit.CaretRect(driver.Caret{Offset: offset})
		if !ok || math.Abs(float64(r.Origin.X-indent)) > 1 {
			t.Errorf("caret at %d = %+v (%t), want x %d", offset, r, ok, indent)
		}
	}
}

// TestCenteredTextKeepsItsWidth checks that centered text, which Pango lays out and draws without the indent, measures as wide as it does without one.
func TestCenteredTextKeepsItsWidth(t *testing.T) {
	if err := openLibs(); err != nil {
		t.Skip(err)
	}
	w := &window{}
	plain := driver.AttributedText{Text: "One\nTwo", Style: driver.TextStyle{Font: driver.Font{Size: 16, Weight: 400}, Align: driver.TextAlignCenter}}
	indented := plain
	indented.Style.Indent = 24
	measure := func(text *driver.AttributedText) driver.Size {
		p := w.Prepare(text)
		defer p.Release()
		return p.Measure(driver.Auto)
	}
	if a, b := measure(&plain), measure(&indented); a != b {
		t.Errorf("centered indented size %+v, want %+v", b, a)
	}
}
