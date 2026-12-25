package editor_test

import (
	"strconv"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/base/editor"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// The editor's ScrollbarInset keeps its vertical bar and overview ruler
// within its top, bottom and right, and its horizontal bar within its
// left (past the gutter), right and bottom, following it as it changes.
func TestEditorScrollbarInsetKeepsTheBarsClear(t *testing.T) {
	var text strings.Builder
	for i := range 100 {
		text.WriteString("line " + strconv.Itoa(i) + strings.Repeat(" long", 40) + "\n")
	}
	lane := core.Style{Background: core.RGB(0x0000ff)}
	var inset *core.Signal[core.Edges]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		inset = core.NewSignal(cx, core.Edges{Top: 10, Right: 6, Bottom: 20, Left: 80})
		return editor.Editor{DefaultValue: text.String(), LineHeight: 20, TestID: "ed", ScrollbarInsetFunc: inset.Get,
			Decorations: func() []editor.Decoration {
				return []editor.Decoration{{Range: editor.Range{Start: editor.Position{Line: 50}, End: editor.Position{Line: 50}},
					OverviewRuler: &editor.OverviewRulerMark{Lane: editor.LaneFull, Style: lane}}}
			},
			Style: core.Style{Width: core.Pt(400), Height: core.Pt(200)}}
	})
	var horizontal, ruler *nsgotest.View
	var walk func(v *nsgotest.View)
	walk = func(v *nsgotest.View) {
		if v.Kind == nsgotest.KindScroll && v.Scroll.Horizontal {
			horizontal = v
		}
		if v.Style.Background == lane.Background {
			ruler = v.Parent
		}
		for _, c := range v.Children {
			walk(c)
		}
	}
	check := func(in core.Edges) {
		t.Helper()
		horizontal, ruler = nil, nil
		walk(app.Find("ed"))
		if got := app.Find("editor-scroll").Scroll.Behavior.ScrollbarInset; got != in {
			t.Fatalf("the vertical scroll view's ScrollbarInset = %+v, want %+v", got, in)
		}
		if horizontal == nil || ruler == nil {
			t.Fatal("no horizontal scroll view or overview ruler")
		}
		gutter := horizontal.Frame.Origin.X
		if gutter <= 0 {
			t.Fatalf("the text area starts at %v, want past the gutter", gutter)
		}
		want := core.Edges{Right: in.Right, Bottom: in.Bottom, Left: max(in.Left-gutter, 0)}
		if got := horizontal.Scroll.Behavior.ScrollbarInset; got != want {
			t.Fatalf("the horizontal scroll view's ScrollbarInset = %+v, want %+v (gutter %v)", got, want, gutter)
		}
		if f := ruler.Frame; f.Origin.Y != in.Top || f.Size.Height != 200-in.Top-in.Bottom || f.Origin.X+f.Size.Width != 400-in.Right {
			t.Fatalf("the overview ruler is %+v, want within %+v", f, in)
		}
	}
	check(core.Edges{Top: 10, Right: 6, Bottom: 20, Left: 80})
	inset.Set(core.Edges{Top: -4, Bottom: 34})
	app.Settle()
	check(core.Edges{Bottom: 34})
}
