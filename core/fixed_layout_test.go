package core_test

import (
	"fmt"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// fixedCases are styles whose boxes a Fixed view and an Absolute one filling its host share.
var fixedCases = []struct {
	name  string
	style core.Style
}{
	{"no insets", core.Style{}},
	{"zero insets", core.Style{Left: core.Pt(0), Top: core.Pt(0), Right: core.Pt(0), Bottom: core.Pt(0)}},
	{"insets", core.Style{Left: core.Pt(1), Top: core.Pt(2), Right: core.Pt(3), Bottom: core.Pt(4)}},
	{"percentage insets", core.Style{Left: core.Pct(10), Top: core.Pct(5), Right: core.Pct(20), Bottom: core.Pct(25)}},
	{"insets wider than the host", core.Style{Left: core.Pct(70), Top: core.Pct(70), Right: core.Pct(70), Bottom: core.Pct(70)}},
	{"across only", core.Style{Left: core.Pt(12), Right: core.Pt(24), Top: core.Pt(8)}},
	{"down only", core.Style{Top: core.Pt(12), Bottom: core.Pt(24), Right: core.Pt(8)}},
	{"across, no other inset", core.Style{Left: core.Pt(12), Right: core.Pt(24)}},
	{"left and top", core.Style{Left: core.Pt(7), Top: core.Pt(9)}},
	{"right and bottom", core.Style{Right: core.Pt(7), Bottom: core.Pt(9)}},
	{"margins", core.Style{Left: core.Pt(5), Top: core.Pt(5), Right: core.Pt(5), Bottom: core.Pt(5), Margin: core.Edges{Top: 1, Right: 2, Bottom: 3, Left: 4}}},
	{"margins at one inset", core.Style{Right: core.Pt(5), Bottom: core.Pt(5), Margin: core.Edges{Top: 1, Right: 2, Bottom: 3, Left: 4}}},
	{"auto margins", core.Style{Left: core.Pt(0), Top: core.Pt(0), Right: core.Pt(0), Bottom: core.Pt(0), Width: core.Pt(100), Height: core.Pt(60), AutoMargin: core.SideLeft | core.SideRight | core.SideTop | core.SideBottom}},
	{"max size", core.Style{Left: core.Pt(5), Top: core.Pt(6), Right: core.Pt(7), Bottom: core.Pt(8), MaxWidth: core.Pt(120), MaxHeight: core.Pct(50)}},
	{"min size", core.Style{Left: core.Pct(45), Top: core.Pct(45), Right: core.Pct(45), Bottom: core.Pct(45), MinWidth: core.Pt(200), MinHeight: core.Pt(300)}},
	{"size", core.Style{Left: core.Pt(5), Top: core.Pt(6), Right: core.Pt(7), Bottom: core.Pt(8), Width: core.Pt(80), Height: core.Pct(20)}},
	{"width alone", core.Style{Left: core.Pt(5), Top: core.Pt(6), Right: core.Pt(7), Bottom: core.Pt(8), Width: core.Pct(100)}},
	{"aspect ratio", core.Style{Left: core.Pt(5), Top: core.Pt(6), Right: core.Pt(7), AspectRatio: 2}},
	{"padding and border", core.Style{Left: core.Pt(5), Top: core.Pt(6), Right: core.Pt(7), Bottom: core.Pt(8), Padding: core.All(10), BorderWidth: 2}},
	{"centered between insets", core.Style{Left: core.Pt(0), Top: core.Pt(0), Right: core.Pt(40), Bottom: core.Pt(20), JustifySelf: core.AlignCenter, AlignSelf: core.AlignEnd}},
	{"physical insets", core.Style{Left: core.Pt(5), Top: core.Pt(6), PhysicalEdges: core.PhysicalEdges{Inset: core.SidesHorizontal}}},
	{"its own left to right", core.Style{LayoutDirection: core.DirectionLTR}},
	{"its own right to left", core.Style{LayoutDirection: core.DirectionRTL}},
	{"insets and a width, its own left to right", core.Style{Left: core.Pt(5), Right: core.Pt(9), Width: core.Pt(80), LayoutDirection: core.DirectionLTR}},
	{"insets and a width, its own right to left", core.Style{Left: core.Pt(5), Right: core.Pt(9), Width: core.Pt(80), LayoutDirection: core.DirectionRTL}},
}

// TestFixedLaysOutAsAbsolute checks that a Fixed view takes the box an Absolute one with its style takes in a parent as large as their host, in the root view and in a modal, left to right and right to left, and follows the window's size.
func TestFixedLaysOutAsAbsolute(t *testing.T) {
	for _, dir := range []struct {
		name string
		dir  core.LayoutDirection
	}{{"ltr", core.DirectionLTR}, {"rtl", core.DirectionRTL}} {
		for _, modal := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/modal=%v", dir.name, modal), func(t *testing.T) {
				app := nsgotest.Start(t, func(*core.Scope) core.Node {
					var boxes []core.Node
					for i, c := range fixedCases {
						for _, p := range []core.Position{core.Absolute, core.Fixed} {
							style := c.style
							style.Position = p
							boxes = append(boxes, core.View{TestID: fmt.Sprint(i, "-", p == core.Fixed), Style: style, Children: []core.Node{
								core.View{TestID: fmt.Sprint(i, "-", p == core.Fixed, "-child"), Style: core.Style{Height: core.Pt(10), MinWidth: core.Pt(10)}},
								core.Text{TestID: fmt.Sprint(i, "-", p == core.Fixed, "-text"), Content: "Words that wrap where the insets leave them too little room for one line of text"},
							}})
						}
					}
					full := core.View{Style: core.Style{Width: core.Pct(100), Height: core.Pct(100), LayoutDirection: dir.dir}, Children: boxes}
					if modal {
						return core.Modal{Style: core.Style{LayoutDirection: dir.dir}, Children: []core.Node{full}}
					}
					return full
				})
				check := func() {
					t.Helper()
					for i, c := range fixedCases {
						for _, part := range []string{"", "-child", "-text"} {
							absolute, fixed := app.FindMounted(fmt.Sprint("id:", i, "-false", part)).Frame, app.FindMounted(fmt.Sprint("id:", i, "-true", part)).Frame
							if fixed != absolute {
								t.Errorf("%s%s: Fixed is at %v, Absolute at %v", c.name, part, fixed, absolute)
							}
						}
					}
				}
				check()
				app.Resize(613, 401)
				check()
				full := app.FindMounted("id:1-true").Frame
				if full != (core.Bounds{Size: core.Size{Width: 613, Height: 401}}) {
					t.Errorf("after a resize, a view with zero insets is at %v, want the window's 613x401", full)
				}
			})
		}
	}
}

// TestFixedInsetsFollowTheirStyle checks that a Fixed view stretches and shrinks as its insets change, and as it turns Absolute and back.
func TestFixedInsetsFollowTheirStyle(t *testing.T) {
	var right *core.Signal[core.Length]
	var position *core.Signal[core.Position]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		right, position = core.NewSignal(cx, core.Pt(20)), core.NewSignal(cx, core.Fixed)
		return core.Scroll{Style: core.Style{Height: core.Pt(200)}, Children: []core.Node{
			core.View{Style: core.Style{Height: core.Pt(1000), Width: core.Pt(300)}, Children: []core.Node{
				core.View{TestID: "v", StyleFunc: func() core.Style {
					return core.Style{Position: position.Get(), Left: core.Pt(10), Right: right.Get(), Top: core.Pt(5), Bottom: core.Pt(5)}
				}, Children: []core.Node{core.View{Style: core.Style{Width: core.Pt(30), Height: core.Pt(30)}}}},
			}},
		}}
	}, nsgotest.Size(390, 844))
	want := func(when string, x, y, w, h core.Points) {
		t.Helper()
		if got, want := app.FindMounted("id:v").Frame, (core.Bounds{Origin: core.Point{X: x, Y: y}, Size: core.Size{Width: w, Height: h}}); got != want {
			t.Errorf("%s: frame = %v, want %v", when, got, want)
		}
	}
	want("both insets", 10, 5, 360, 834)
	right.Set(core.Pt(40))
	app.Settle()
	want("a larger right inset", 10, 5, 340, 834)
	right.Set(core.Length{})
	app.Settle()
	want("no right inset", 10, 5, 30, 834)
	right.Set(core.Pt(20))
	position.Set(core.Absolute)
	app.Settle()
	want("absolute", 10, 5, 270, 990)
	position.Set(core.Fixed)
	app.Settle()
	want("fixed again", 10, 5, 360, 834)
}
