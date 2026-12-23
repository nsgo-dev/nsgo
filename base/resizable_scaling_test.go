package base

import (
	"fmt"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestResizableDragReEvaluatesOnlyMovedPanelsNotAllN(t *testing.T) {
	measureDrag := func(panelCount int) int {
		evals := 0
		counting := false
		panels := make([]ResizablePanel, panelCount)
		for i := range panelCount {
			panels[i] = ResizablePanel{
				TestID:  fmt.Sprintf("p-%d", i),
				MinSize: 20,
				Size:    func() core.Points { return 50 },
				StyleFunc: func() core.Style {
					if counting {
						evals++
					}
					return core.Style{}
				},
			}
		}
		width := core.Points(panelCount * 50)
		app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
			return core.View{
				Style: core.Style{Width: core.Pt(width), Height: core.Pt(200)},
				Children: []core.Node{ResizablePanelGroup{
					TestID: "group",
					Axis:   Horizontal,
					Panels: panels,
				}},
			}
		})
		app.Settle()

		counting = true
		app.Drag("id:group-handle-0", core.Point{X: 10, Y: 0})
		app.Settle()
		counting = false
		return evals
	}

	small := measureDrag(4)
	large := measureDrag(32) // 8x panels
	if large == 0 {
		t.Fatal("expected dragged panels to re-evaluate StyleFunc")
	}
	// With allSized and shownPos cached, dragging handle 0 only updates the 2
	// panels beside handle 0, independent of total panel count N.
	if large > small+4 {
		t.Fatalf("panel StyleFunc evaluations scaled with N: N=4 got %d, N=32 got %d", small, large)
	}
}
