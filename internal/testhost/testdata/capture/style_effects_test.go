package capture_test

import (
	"image/color"
	"math"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
)

func TestStyleTintKeepsItsAlpha(t *testing.T) {
	s := drawStyle(t, core.Image{Source: blackLeft(80, 60, 80), Style: core.Style{Width: core.Pt(80), Height: core.Pt(60), TintColor: core.RGBA(0xff0000, .5)}})
	s.want(t, "the tinted picture", 40, 30, color.RGBA{255, 128, 128, 255})
}

// CSS clips a mask to the border box, so it cuts all of the box's shadow.
func TestStyleMaskCutsTheShadow(t *testing.T) {
	m := parseGradients(t, "linear-gradient(90deg, black 50%, transparent 50%)")[0]
	s := drawStyle(t, styleBox(core.Style{Background: core.RGB(0x00ff00), Shadows: []core.BoxShadow{{Spread: 10, Color: styleRed}}, Mask: &m}))
	s.want(t, "the masked fill", 70, 30, pxWhite)
	s.want(t, "the shadow beside the masked half", 95, 30, pxWhite)
	s.want(t, "the shadow beside the kept half", -5, 30, pxWhite)
}

func TestStyleConicMask(t *testing.T) {
	m := parseGradients(t, "conic-gradient(black 50%, transparent 50%)")[0]
	s := drawStyle(t, styleBox(core.Style{Background: styleRed, Mask: &m}))
	s.want(t, "the kept half", 70, 30, pxRed)
	s.want(t, "the masked half", 20, 30, pxWhite)
}

// Filters draw first and the mask cuts what they drew, so a blur leaves the mask's edge sharp.
func TestStyleMaskAfterFilter(t *testing.T) {
	m := parseGradients(t, "linear-gradient(90deg, black 50%, transparent 50%)")[0]
	s := drawStyle(t, styleBox(core.Style{Background: styleBlack, Filters: []core.Filter{core.Blur(6)}, Mask: &m}))
	s.want(t, "left of the mask's edge", 42, 30, pxBlack)
	s.want(t, "right of the mask's edge", 48, 30, pxWhite)
}

// wantCutBlur wants the black box at x, 0, blurred, to be cut sharp at its middle.
func (s stylePixels) wantCutBlur(t *testing.T, what string, x float64) {
	t.Helper()
	s.want(t, what+": left of the cut", x+42, 30, pxBlack)
	s.want(t, what+": right of the cut", x+48, 30, pxWhite)
	if c := s.at(x+1, 30); c.R < 60 || c.R > 160 {
		t.Errorf("%s: the box's left edge is %v, want it blurred", what, c)
	}
}

func TestStyleClipPathAfterFilter(t *testing.T) {
	drawStyle(t, styleBox(core.Style{Background: styleBlack, Filters: []core.Filter{core.Blur(6)}, ClipPath: &core.ClipInset{Right: core.Pt(45)}})).wantCutBlur(t, "the box", 0)
}

// While a blur moves, a mask and a clip path still cut what it drew.
func TestStyleCutsAfterMovingFilter(t *testing.T) {
	m := parseGradients(t, "linear-gradient(90deg, black 50%, transparent 50%)")[0]
	boxes := func(blur core.Points) core.Node {
		box := func(x core.Points, st core.Style) core.Node {
			st.Position, st.Left, st.Background, st.Transition = core.Absolute, core.Pt(x), styleBlack, core.Transition{Duration: time.Hour}
			st.Filters = []core.Filter{core.Blur(blur)}
			return styleBox(st)
		}
		return core.View{Children: []core.Node{
			box(0, core.Style{Mask: &m}),
			box(100, core.Style{ClipPath: &core.ClipInset{Right: core.Pt(45)}}),
		}}
	}
	s := drawStyleChange(t, boxes(6), boxes(12))
	s.wantCutBlur(t, "the masked box", 0)
	s.wantCutBlur(t, "the clipped box", 100)
}

func TestStyleShadowOfShapedBoxes(t *testing.T) {
	small := func(x core.Points, st core.Style) core.Node {
		st.Position, st.Left, st.Width, st.Height, st.Background = core.Absolute, core.Pt(x), core.Pt(40), core.Pt(40), styleRed
		st.ShadowColor, st.ShadowOffset, st.ShadowRadius = styleBlack, core.Point{Y: 12}, 1
		return core.View{Style: st}
	}
	s := drawStyle(t, core.View{Children: []core.Node{
		small(0, core.Style{CornerRadius: 10}),
		small(60, core.Style{CornerRadii: core.Corners{TopLeft: 20, TopRight: 4}}),
		small(120, core.Style{CornerRadius: 10, BorderCurve: core.BorderCurveContinuous}),
	}})
	s.want(t, "the shadow of a box with one radius", 20, 46, pxBlack)
	s.want(t, "the shadow of a box with a radius per corner", 80, 46, pxBlack)
	s.want(t, "the shadow of a box with continuous corners", 140, 46, pxBlack)
}

// Without a fill, the shadow is of what the view draws, not of its box.
func TestStyleShadowOfContent(t *testing.T) {
	s := drawStyle(t, styleBox(core.Style{ShadowColor: styleBlack, ShadowOffset: core.Point{Y: 30}, ShadowRadius: 1},
		core.View{Style: core.Style{Width: core.Pt(20), Height: core.Pt(20), Background: styleRed}}))
	s.want(t, "the content", 10, 10, pxRed)
	s.want(t, "the content's shadow", 10, 40, pxBlack)
	s.want(t, "under the empty part of the box", 60, 75, pxWhite)
}

// edge is the standard deviation and the middle of the blurred edge between black and white from x0 to x1 along y.
func (s stylePixels) edge(x0, x1, y float64) (sigma, mid float64) {
	cross := func(level float64) float64 {
		first := float64(s.at(x0, y).R) < level
		for x := x0; x < x1; x += 1 / s.scale {
			if (float64(s.at(x, y).R) < level) != first {
				return x
			}
		}
		return math.NaN()
	}
	return math.Abs(cross(.841*255)-cross(.159*255)) / 2, cross(.5 * 255)
}

func (s stylePixels) wantEdge(t *testing.T, x0, x1, y, wantSigma, wantMid float64) {
	t.Helper()
	sigma, mid := s.edge(x0, x1, y)
	if !(math.Abs(sigma-wantSigma) <= wantSigma/4) || !(math.Abs(mid-wantMid) <= 1.5) {
		t.Errorf("the edge has standard deviation %.1f around %.1f, want %.1f around %.1f", sigma, mid, wantSigma, wantMid)
	}
}

func TestStyleImageBlur(t *testing.T) {
	s := drawStyle(t, core.Image{Source: blackLeft(90, 60, 30), ResizeMode: core.Cover, BlurRadius: 6, Style: core.Style{Width: core.Pt(90), Height: core.Pt(60)}})
	s.wantEdge(t, 8, 52, 30, 6, 30)
}

// The deviation of a drop shadow is half its blur radius, as a box shadow's is.
func TestStyleDropShadowBlur(t *testing.T) {
	s := drawStyle(t, core.View{Style: core.Style{Margin: core.Edges{Top: -70}}, Children: []core.Node{
		styleBox(core.Style{Background: styleRed, Filters: []core.Filter{core.DropShadow(core.Point{Y: 90}, 12, styleBlack)}}),
	}})
	s.wantEdge(t, 50, 130, 50, 6, 90)
}
