package tui

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestCellAnimationsMoveFadeAndColorViews(t *testing.T) {
	tr, events := contentTree(driver.KindView, driver.Size{Width: 16, Height: 16},
		driver.MountItem{Kind: driver.ItemViewStyle, ID: 2, ViewStyle: &driver.ViewStyle{Background: red, Opacity: 1}},
		driver.MountItem{Kind: driver.ItemAnimation, Payload: []driver.AnimationOp{
			{Kind: driver.AnimCreateValue, Node: 1},
			{Kind: driver.AnimCreateValue, Node: 2, Value: 1},
			{Kind: driver.AnimBind, View: 2, Prop: driver.PropTranslateX, Node: 1},
			{Kind: driver.AnimBind, View: 2, Prop: driver.PropOpacity, Node: 2},
			{Kind: driver.AnimStart, ID: 5, Animation: &driver.Animation{Kind: driver.AnimationTiming, Value: 1, To: 32,
				Timing: driver.TimingConfig{Duration: time.Second}}},
		}})
	if !tr.step(0) {
		t.Fatal("the animation is not running")
	}
	if g := tr.render(20, 5); g.at(2, 1).bg != red || g.at(6, 1).bg == red {
		t.Fatalf("start:\n%v %v", g.at(2, 1), g.at(6, 1))
	}
	if tr.step(time.Second + time.Millisecond) {
		t.Fatal("the animation ran past its end")
	}
	if g := tr.render(20, 5); g.at(2, 1).bg == red || g.at(6, 1).bg != red || g.at(7, 1).bg != red {
		t.Fatalf("end: the view did not move 4 cells: %v %v", g.at(2, 1), g.at(6, 1))
	}
	finished := false
	for _, e := range *events {
		finished = finished || e.Kind == driver.EventAnimation && e.Count == 5 && e.Finished
	}
	if !finished {
		t.Fatalf("no finished run in %+v", *events)
	}
	// A view faded below 0.03 is not shown, and takes no press.
	tr.apply(&driver.MountBatch{Root: 1, Items: []driver.MountItem{
		{Kind: driver.ItemEvents, ID: 2, Events: 1 << driver.EventPress},
		{Kind: driver.ItemAnimation, Payload: []driver.AnimationOp{{Kind: driver.AnimSet, Node: 2, Value: 0.01}}},
	}})
	tr.step(2 * time.Second)
	if g := tr.render(20, 5); g.at(6, 1).bg == red {
		t.Fatal("a faded view showed")
	}
	if tr.mouseDown(cellPoint(6, 1), driver.Modifiers{}); tr.pressed != nil {
		t.Fatal("a faded view took a press")
	}
}

func TestCellAnimatedTextColor(t *testing.T) {
	tr, _ := contentTree(driver.KindText, driver.Size{Width: 40, Height: 16},
		driver.MountItem{Kind: driver.ItemAnimation, Payload: []driver.AnimationOp{
			{Kind: driver.AnimCreateValue, Node: 1},
			{Kind: driver.AnimCreateInterpolate, Node: 3, Input: 1, Interpolation: &driver.Interpolation{Input: []float64{0, 1}, Colors: []driver.Color{blue, red}}},
			{Kind: driver.AnimBind, View: 2, Prop: driver.PropTextColor, Node: 3},
		}})
	p := (textEngine{}).Prepare(&driver.AttributedText{Text: "hi", Style: driver.TextStyle{Color: red}})
	tr.apply(&driver.MountBatch{Root: 1, Items: []driver.MountItem{{Kind: driver.ItemText, ID: 2, Text: &driver.TextContent{Layout: p.Layout(driver.Size{Width: 40})}}}})
	tr.step(0)
	if c := tr.render(20, 5).at(2, 1); c.text != "h" || c.fg != blue {
		t.Fatalf("animated text color: %+v", c)
	}
}

// The screen draws, and takes the pointer, before the app's first mount.
func TestCellEmptyTreeDrawsAndHits(t *testing.T) {
	tr := newTree(nil)
	if g := tr.render(10, 4); g.at(0, 0).text != " " {
		t.Fatal("an empty tree drew")
	}
	tr.mouseDown(cellPoint(1, 1), driver.Modifiers{})
	tr.wheel(cellPoint(1, 1), driver.Point{Y: 16}, driver.Modifiers{})
}
