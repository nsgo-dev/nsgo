//go:build darwin && !ios

package nsgotest

import (
	"fmt"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
)

// TestWindowlessItalicLeansRight draws a family with an italic face and one without, whose slant is a matrix on its font: both lean right, however they are drawn (#5646).
func TestWindowlessItalicLeansRight(t *testing.T) {
	requireWindowlessHost(t)
	gradient := core.CanvasLinear(0, 0, 150, 0, core.GradientStop{Color: core.RGB(0)}, core.GradientStop{Offset: 1, Color: core.RGB(0)})
	for name, setup := range map[string]func(*core.Drawing){
		"fill":      func(d *core.Drawing) {},
		"gradient":  func(d *core.Drawing) { d.SetFillGradient(gradient) },
		"geometric": func(d *core.Drawing) { d.SetTextRendering(core.TextRenderingGeometricPrecision) },
		"shadow":    func(d *core.Drawing) { d.SetShadow(core.RGB(0), 0, 0, 1) },
	} {
		for _, family := range []string{"Arial", "Geneva"} {
			for _, stroke := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/%s/stroke=%t", name, family, stroke), func(t *testing.T) {
					d := core.NewDrawing(PlatformTextEngine())
					d.SetFillColor(core.RGB(0)).SetStrokeColor(core.RGB(0))
					setup(d)
					font := core.Font{Family: family, Size: 100, Italic: true}
					if stroke {
						d.StrokeText("l", 50, 120, font)
					} else {
						d.FillText("l", 50, 120, font)
					}
					img, err := Render(d, core.Size{Width: 150, Height: 150}, 1)
					if err != nil {
						t.Fatal(err)
					}
					// middle is the middle of the ink in a row.
					middle := func(y int) float64 {
						sum, n := 0, 0
						for x := range 150 {
							a := int(img.RGBAAt(x, y).A)
							sum, n = sum+x*a, n+a
						}
						return float64(sum) / float64(n)
					}
					if top, bottom := middle(70), middle(105); !(top > bottom+5) {
						t.Errorf("the ink is at %.1f above and %.1f below, want it to lean right", top, bottom)
					}
				})
			}
		}
	}
}
