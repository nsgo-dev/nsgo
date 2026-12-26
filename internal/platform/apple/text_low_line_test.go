//go:build darwin

package apple

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// CoreText leaves a line out of a frame its font does not fit in, though the line height does.
func TestLowLinesKeepEveryLine(t *testing.T) {
	for _, tc := range []struct {
		name, text string
		maxLines   int
		decoration driver.TextDecoration
		height     driver.Points // 0 for the measured height
		want       int
	}{
		{name: "one line", text: "bg", want: 1},
		{name: "two lines", text: "bg\nbg", want: 2},
		{name: "line limit", text: "bg\nbg", maxLines: 3, want: 2},
		{name: "underline", text: "bg\nbg", decoration: driver.TextDecorationUnderline, want: 2},
		{name: "box of two lines", text: "bg\nbg\nbg", height: 28, want: 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := TextEngine{}.Prepare(&driver.AttributedText{Text: tc.text, MaxLines: tc.maxLines, Style: driver.TextStyle{
				Font: driver.Font{Size: 24}, LineHeight: 14, Color: driver.RGB(0), Decoration: tc.decoration}})
			defer p.Release()
			size := p.Measure(200)
			if tc.height > 0 {
				size.Height = tc.height
			}
			l := p.Layout(size).(*Layout)
			defer l.Release()
			lines := l.TextLines()
			if len(lines) != tc.want {
				t.Fatalf("%d lines in a box of %v, want %d", len(lines), size, tc.want)
			}
			_, baselines, _ := l.placed()
			for i := 1; i < len(baselines); i++ {
				if d := baselines[i].Y - baselines[i-1].Y; d != 14 {
					t.Errorf("line %d is %v below the one before, want 14", i, d)
				}
			}
		})
	}
}
