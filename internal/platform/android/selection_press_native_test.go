//go:build android && nsgotest

package android

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestLongPressSelectsTextWithALink(t *testing.T) {
	var linked core.Ref
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		selected := core.NewSignal(cx, "")
		taps := core.NewSignal(cx, 0)
		return core.View{Style: core.Style{Padding: core.All(40), FontSize: 24}, Children: []core.Node{
			core.View{Selectable: true, OnTextSelection: func(s core.TextSelection) { selected.Set(s.Text) }, Children: []core.Node{
				core.Text{TestID: "linked", Ref: &linked, Spans: []core.Span{
					{Content: "Plain "},
					{Content: "Link", OnPress: func(core.PressEvent) { taps.Set(taps.GetUntracked() + 1) }},
				}},
			}},
			core.Text{ContentFunc: func() string { return "Selected: " + selected.Get() }},
			core.Text{ContentFunc: func() string {
				if taps.Get() == 1 {
					return "Opened once"
				}
				return "Unexpected tap count"
			}},
		}}
	})
	app.WaitFor("id:linked", 5*time.Second)
	point := func(start, end int) core.Point {
		boxes := linked.TextRangeBoxes(start, end)
		if len(boxes) != 1 {
			t.Fatalf("expected one box for range %d–%d, got %v", start, end, boxes)
		}
		b := boxes[0]
		return core.Point{X: b.Origin.X + b.Size.Width/2, Y: b.Origin.Y + b.Size.Height/2}
	}
	app.PressAt("id:linked", point(6, 10))
	app.WaitFor("text:Opened once", time.Second)
	app.LongPressAt("id:linked", point(0, 5))
	app.WaitFor("text:Selected: Plain", time.Second)
	app.LongPressAt("id:linked", point(6, 10))
	app.WaitFor("text:Selected: Link", time.Second)
	app.WaitFor("text:Opened once", time.Second)
}

// A finger that selected a word where no view takes touches goes on to extend the selection, and lets go of it when it lifts.
func TestLongPressSelectionFollowsTheFinger(t *testing.T) {
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		selected := core.NewSignal(cx, "")
		return core.View{Style: core.Style{Padding: core.All(40), FontSize: 24}, Children: []core.Node{
			core.View{Style: core.Style{AlignSelf: core.AlignStart}, Selectable: true, OnTextSelection: func(s core.TextSelection) { selected.Set(s.Text) }, Children: []core.Node{
				core.Text{TestID: "text", Content: "One two three"},
			}},
			core.Text{ContentFunc: func() string { return "Selected: " + selected.Get() }},
		}}
	})
	app.LongPressDrag("id:text", core.Point{X: 200})
	app.WaitFor("text:Selected: two three", 2*time.Second)
	// The touch is over, so the next one is its own and only clears the selection.
	app.Drag("id:text", core.Point{X: 1})
	app.WaitFor("text:Selected: ", 2*time.Second)
	app.LongPressDrag("id:text", core.Point{X: -200})
	app.WaitFor("text:Selected: One ", 2*time.Second)
}
