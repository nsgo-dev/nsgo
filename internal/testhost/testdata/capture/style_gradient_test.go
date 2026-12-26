package capture_test

import (
	"image/color"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
)

func TestStyleAngledGradientKeepsItsAngle(t *testing.T) {
	s := drawStyle(t, styleBox(core.Style{Gradients: parseGradients(t, "linear-gradient(135deg, red 50%, blue 50%)")}))
	s.want(t, "past the middle, up right", 70, 12, pxBlue)
	s.want(t, "before the middle, down left", 20, 48, pxRed)
}

func TestStyleConicGradientKeepsItsAngles(t *testing.T) {
	s := drawStyle(t, styleBox(core.Style{Gradients: parseGradients(t, "conic-gradient(red 45deg, blue 45deg)")}))
	// The edge runs through 70, 5, not to the corner.
	s.want(t, "before 45 degrees", 65, 4, pxRed)
	s.want(t, "past 45 degrees, within the corner's", 76, 5, pxBlue)
}

// Blend modes mix encoded colors, as CSS does.
func TestStyleBlendModes(t *testing.T) {
	s := drawStyle(t, styleBox(core.Style{Background: core.RGB(0xf0c020)},
		core.View{Style: core.Style{Width: core.Pt(40), Height: core.Pt(40), Background: core.RGB(0x40a0ff), BlendMode: core.BlendDifference}},
		core.View{Style: core.Style{Position: core.Absolute, Left: core.Pt(50), Top: core.Pt(0), Width: core.Pt(40), Height: core.Pt(40), Background: core.RGB(0x808080), BlendMode: core.BlendMultiply}}))
	s.want(t, "the difference", 20, 20, color.RGBA{0xb0, 0x20, 0xdf, 255})
	s.want(t, "the product", 70, 20, color.RGBA{0x78, 0x60, 0x10, 255})
}
