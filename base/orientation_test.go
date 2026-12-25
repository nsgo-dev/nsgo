package base_test

import (
	"testing"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// TestAdjustablesReportTheirAxis gives a color slider, a resize handle and a resizable group's handle the axis they move along as their orientation for screen readers.
func TestAdjustablesReportTheirAxis(t *testing.T) {
	for _, c := range []struct {
		axis base.Axis
		want core.AccessibilityOrientation
	}{
		{base.Horizontal, core.AccessibilityHorizontal},
		{base.Vertical, core.AccessibilityVertical},
	} {
		app := nsgotest.Start(t, func(*core.Scope) core.Node {
			return core.View{Style: core.Style{Width: core.Pt(300), Height: core.Pt(300)}, Children: []core.Node{
				base.ColorSlider{Axis: c.axis, Label: "Hue", TestID: "hue", Style: core.Style{Width: core.Pt(100), Height: core.Pt(100)}},
				base.ResizeHandle{Axis: c.axis, TestID: "edge", Edge: base.HandleTrailing},
				base.ResizablePanelGroup{TestID: "group", Axis: c.axis, Style: core.Style{Width: core.Pt(200), Height: core.Pt(200)},
					Panels: []base.ResizablePanel{{TestID: "a"}, {TestID: "b"}}},
			}}
		})
		hue := app.Find("id:hue")
		thumb := hue.Children[len(hue.Children)-1]
		for name, v := range map[string]*nsgotest.View{"color slider": thumb, "resize handle": app.Find("id:edge"), "group handle": app.Find("id:group-handle-0")} {
			if v.Props.Role != core.RoleAdjustable {
				t.Fatalf("the %s's view is %v, not adjustable", name, v.Props.Role)
			}
			if got := v.Props.Orientation; got != c.want {
				t.Errorf("axis %v: the %s reports %v, want %v", c.axis, name, got, c.want)
			}
		}
	}
}
