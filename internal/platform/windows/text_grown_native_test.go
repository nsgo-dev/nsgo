//go:build windows

package windows

import (
	"math"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestGrownTextClipsBackgroundLikeAFreshOne draws a background clipped to a
// text that grew twice, so that its layout holds paragraphs laid out before,
// and to the same text laid out whole, and compares them pixel by pixel.
func TestGrownTextClipsBackgroundLikeAFreshOne(t *testing.T) {
	const width = 300
	paragraph := "Grown paragraphs wrap over several lines of a narrow box, 中文也会换行 and office ligatures stay.\n"
	first := strings.Repeat(paragraph, 12)
	second := first + "A short one.\n\n" + paragraph
	third := second + paragraph + "The tail is still being written and wraps as well"

	gradient := &driver.Effects{BackgroundClipText: true, Gradients: []driver.GradientPaint{{
		Kind: driver.GradientLinear, X0: 0, Y0: 0, X1: 1, Y1: 1,
		Stops: []driver.GradientStop{{Offset: 0, Color: driver.RGB(0xff0000)}, {Offset: 1, Color: driver.RGB(0x0000ff)}},
	}}}
	solid := &driver.Effects{BackgroundClipText: true}

	font := driver.Font{Family: "Segoe UI", Size: 13, Weight: 600}
	for _, c := range []struct {
		name  string
		style driver.TextStyle
		view  driver.ViewStyle
	}{
		{"start", driver.TextStyle{Font: font}, driver.ViewStyle{Opacity: 1, Background: driver.RGB(0xff0000), Effects: solid}},
		{"center", driver.TextStyle{Font: font, Align: driver.TextAlignCenter}, driver.ViewStyle{Opacity: 1, Effects: gradient}},
		{"end", driver.TextStyle{Font: font, Align: driver.TextAlignEnd}, driver.ViewStyle{Opacity: 1, Background: driver.RGB(0xff0000), Effects: solid}},
		{"indent and line height", driver.TextStyle{Font: font, Indent: 24, LineHeight: 21}, driver.ViewStyle{Opacity: 1, Background: driver.RGB(0x00ff00), Effects: gradient}},
	} {
		t.Run(c.name, func(t *testing.T) {
			w := testWindow()
			defer func() {
				if g := w.grown.Load(); g != nil {
					g.clear()
				}
			}()
			lay := func(p driver.PreparedText) (drawnText, driver.Size) {
				size := driver.Size{Width: width, Height: p.Measure(width).Height}
				l := p.Layout(size).(drawnText)
				t.Cleanup(l.Release)
				return l, size
			}
			at := func(text string) *driver.AttributedText {
				return &driver.AttributedText{Text: text, Style: c.style}
			}
			for _, text := range []string{first, second} {
				p := w.Prepare(at(text))
				lay(p)
				p.Release()
			}
			pg := w.Prepare(at(third))
			defer pg.Release()
			l, size := lay(pg)
			grown, ok := l.(*grownTextLayout)
			if !ok || len(grown.pieces) < 3 {
				t.Fatalf("the text was laid out as %T, want one grown from at least two finished pieces", l)
			}
			pf := w.prepareAlone(at(third))
			defer pf.Release()
			fresh, freshSize := lay(pf)
			if math.Abs(float64(size.Height-freshSize.Height)) > 0.01 {
				t.Fatalf("height %v, want %v", size.Height, freshSize.Height)
			}

			const margin = 8
			bw, bh := uint32(width+2*margin), uint32(math.Ceil(float64(size.Height)))+2*margin
			draw := func(l drawnText) []byte {
				style := c.view
				return renderWindowsView(t, &view{
					id:      1,
					kind:    driver.KindText,
					frame:   driver.Bounds{Size: driver.Size{Width: driver.Points(bw), Height: driver.Points(bh)}},
					content: driver.Bounds{Origin: driver.Point{X: margin, Y: margin}, Size: size},
					style:   &style,
					text:    l,
				}, bw, bh)
			}
			got, want := draw(grown), draw(fresh)
			inked := make([]bool, len(grown.pieces))
			differ, worst := 0, 0
			for i := 0; i+3 < len(want); i += 4 {
				d := 0
				for k := range 4 {
					d = max(d, int(got[i+k])-int(want[i+k]), int(want[i+k])-int(got[i+k]))
				}
				worst = max(worst, d)
				if d > 2 {
					differ++
				}
				if got[i+3] > 128 {
					y := float32(i/4/int(bw)) - margin
					for k, pc := range grown.pieces {
						inked[k] = inked[k] || y >= pc.yOffset && y < pc.yOffset+pc.height
					}
				}
			}
			if differ != 0 {
				t.Errorf("%d of %d pixels differ from the text laid out whole, by up to %d", differ, len(want)/4, worst)
			}
			for k, ok := range inked {
				if !ok {
					t.Errorf("piece %d of %d drew nothing", k, len(inked))
				}
			}
		})
	}
}
