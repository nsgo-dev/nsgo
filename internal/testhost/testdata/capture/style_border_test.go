package capture_test

import (
	"image/color"
	"math"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestStyleBorderDashedSide(t *testing.T) {
	s := drawStyle(t, styleBox(core.Style{Borders: core.Edges{Bottom: 4}, BorderStyle: core.BorderDashed, BorderColor: styleBlack}))
	if _, top, _, bottom := s.ink(-10, 100, dark); top < 50 || math.IsInf(bottom, -1) {
		t.Errorf("a dashed bottom border's ink spans %v to %v, want only 56 to 60", top, bottom)
	}
}

func TestStyleBorderDashedSideColors(t *testing.T) {
	none := core.Transparent
	s := drawStyle(t, styleBox(core.Style{BorderWidth: 6, BorderStyle: core.BorderDashed, BorderColors: core.EdgeColors{Top: none, Right: styleRed, Bottom: styleBlack, Left: none}}))
	if left, _, _, bottom := s.ink(-10, 100, dark); left > 10 || bottom < 55 {
		t.Errorf("the bottom's black dashes start at %v and end at %v, want 0 and 60", left, bottom)
	}
	red := func(c color.RGBA) bool { return c.R > 200 && c.G < 60 }
	if left, top, right, _ := s.ink(-10, 100, red); left < 80 || right < 88 || top > 20 {
		t.Errorf("the right's red dashes span %v to %v from %v", left, right, top)
	}
	gaps := 0
	for x := 10.0; x < 80; x++ {
		if !dark(s.at(x, 57)) {
			gaps++
		}
	}
	if gaps < 20 {
		t.Errorf("the bottom's dashes leave %d of 70 points open", gaps)
	}
}

func TestStyleBorderContinuousSide(t *testing.T) {
	s := drawStyle(t, styleBox(core.Style{Borders: core.Edges{Bottom: 4}, BorderColor: styleBlack, CornerRadius: 12, BorderCurve: core.BorderCurveContinuous}))
	s.want(t, "the left side", 1, 30, pxWhite)
	s.want(t, "the top side", 45, 1, pxWhite)
	s.want(t, "the bottom side", 45, 58, pxBlack)
}

// A border is over the view's children, wherever they reach.
func TestStyleBorderOverChildren(t *testing.T) {
	kid := func(x, y core.Points) core.Node {
		return core.View{Style: core.Style{Position: core.Absolute, Left: core.Pt(x), Top: core.Pt(y), Width: core.Pt(30), Height: core.Pt(30), Background: styleBlack}}
	}
	s := drawStyle(t, core.View{Children: []core.Node{
		styleBox(core.Style{BorderWidth: 6, BorderColor: styleRed}, kid(-10, 10)),
		core.View{Style: core.Style{Position: core.Absolute, Left: core.Pt(100), Width: core.Pt(60), Height: core.Pt(60), Borders: core.Edges{Left: 6, Bottom: 6}, BorderColor: styleRed}, Children: []core.Node{
			core.View{Style: core.Style{Width: core.Pt(20), Height: core.Pt(20)}, Children: []core.Node{kid(-10, 10)}},
		}},
	}})
	s.want(t, "the border over the child", 3, 25, pxRed)
	s.want(t, "the child inside the border", 12, 25, pxBlack)
	s.want(t, "the child left of the box", -2, 25, pxBlack)
	s.want(t, "the left border over the child's child", 103, 20, pxRed)
	s.want(t, "the child's child inside the border", 109, 20, pxBlack)
}

func TestStyleBorderOverPicture(t *testing.T) {
	s := drawStyle(t, core.Image{Source: blackLeft(90, 60, 45), ResizeMode: core.Cover, Style: core.Style{Width: core.Pt(90), Height: core.Pt(60), BorderWidth: 10, BorderColor: styleRed}})
	s.want(t, "the border", 5, 30, pxRed)
	s.want(t, "the picture left of its middle", 42, 30, pxBlack)
	s.want(t, "the picture right of its middle", 48, 30, pxWhite)
}

func TestStyleBorderSeeThroughOverPicture(t *testing.T) {
	s := drawStyle(t, core.Image{Source: blackLeft(90, 60, 45), ResizeMode: core.Stretch, Style: core.Style{Width: core.Pt(90), Height: core.Pt(60), BorderWidth: 10, BorderColor: core.RGBA(0xff0000, .5)}})
	s.want(t, "the border over black", 5, 30, color.RGBA{128, 0, 0, 255})
	s.want(t, "the border over white", 85, 30, color.RGBA{255, 128, 128, 255})
	s.want(t, "black inside the border", 15, 30, pxBlack)
}

func TestStyleBorderOverGradient(t *testing.T) {
	s := drawStyle(t, styleBox(core.Style{BorderWidth: 12, BorderColor: core.RGBA(0, .01), Gradients: parseGradients(t, "linear-gradient(90deg, red 50%, blue 50%)")}))
	s.want(t, "under the left border", 4, 30, pxRed)
	s.want(t, "left of the middle", 42, 30, pxRed)
	s.want(t, "under the right border", 86, 30, pxBlue)
}

// A border of a fraction of a pixel fills whole pixels, as CSS's do.
func TestStyleBorderWholePixels(t *testing.T) {
	if target := nsgotest.Target(); target == "macos" || target == "ios_simulator" {
		t.Skip("Core Animation blends a layer's fractional border into the pixel it ends in")
	}
	s := drawStyle(t, styleBox(core.Style{BorderWidth: 1.25, BorderColor: styleBlack}))
	for x := 0.0; x < 6; x += 1 / s.scale {
		if c := s.at(x, 30); c.R > 24 && c.R < 231 {
			t.Errorf("the pixel at %v is %v, neither border nor background", x, c)
		}
	}
}
