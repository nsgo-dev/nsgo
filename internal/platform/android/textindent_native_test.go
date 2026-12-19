//go:build android && nsgotest

package android

import (
	"math"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/testhost"
)

// TestTextRPCIndentsEachParagraphOnDevice checks that StaticLayout indents the first line of every paragraph and that the measured width makes room for it.
func TestTextRPCIndentsEachParagraphOnDevice(t *testing.T) {
	live, err := testhost.Current().Open(func(*core.Scope) core.Node { return core.View{} }, testhost.Options{})
	if err != nil {
		t.Fatal(err)
	}
	live.Sync()
	s := live.(*testSurface).s
	const indent = 24
	plain := driver.AttributedText{Text: "One\nTwo", Style: driver.TextStyle{Font: driver.Font{Size: 16}}}
	indented := plain
	indented.Style.Indent = indent
	width := func(t *driver.AttributedText) driver.Size {
		p := s.prepare(0, t)
		defer p.Release()
		return p.Measure(driver.Auto)
	}
	if a, b := width(&plain), width(&indented); math.Abs(float64(b.Width-a.Width-indent)) > 1 || a.Height != b.Height {
		t.Errorf("indented size %+v, want %+v widened by %d", b, a, indent)
	}
	p := s.prepare(0, &indented)
	defer p.Release()
	layout := p.Layout(p.Measure(driver.Auto)).(*textLayout)
	defer layout.Release()
	for _, offset := range []int{0, 4} { // each paragraph's first character
		r, ok := layout.CaretRect(driver.Caret{Offset: offset})
		if !ok || math.Abs(float64(r.Origin.X-indent)) > 1 {
			t.Errorf("caret at %d = %+v (%t), want x %d", offset, r, ok, indent)
		}
	}
}
