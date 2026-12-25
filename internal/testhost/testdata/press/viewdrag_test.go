package press_test

import (
	"fmt"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// A drag held past a long press starts the platform's own drag on phones
// and in the browser (iOS's drag interaction, Android's drag and drop,
// HTML5's): the core's preview shows, a target that refuses the value is
// never entered, a drag held at a list's edge scrolls it, the drop arrives
// once, and a drag let go away from every target drops nothing.
func TestViewDragHeldPastALongPress(t *testing.T) {
	switch nsgotest.Target() {
	case "", "ios_simulator", "android", "web":
	default:
		t.Skipf("%s starts no drag of its own after a long press", nsgotest.Target())
	}
	var previewShown bool
	var refused, entered, left int
	var drops []int
	app := nsgotest.Start(t, func(*core.Scope) core.Node {
		rows := make([]core.Node, 20)
		for i := range rows {
			rows[i] = core.View{TestID: fmt.Sprintf("row%d", i), Class: "data-drag-over:bg-emerald-200", Style: core.Style{Height: core.Pt(50)},
				CanDrop:     func(v any) bool { return v == "film" },
				OnDragEnter: func(core.DragEvent) { entered++ },
				OnDragLeave: func(core.DragEvent) { left++ },
				OnDrop: func(e core.DragEvent) {
					if e.Value != "film" {
						t.Errorf("row %d received %v", i, e.Value)
					}
					drops = append(drops, i)
				}}
		}
		return core.View{Children: []core.Node{
			core.View{TestID: "source", Label: "Film", Class: "data-dragging:opacity-50", Style: core.Style{Width: core.Pt(100), Height: core.Pt(60), Background: core.RGB(0x999999)},
				DragValue: "film", DragPreview: core.Text{TestID: "preview", ContentFunc: func() string { previewShown = true; return "Film" }}},
			core.View{TestID: "refuses", Style: core.Style{Height: core.Pt(60)},
				CanDrop:     func(any) bool { return false },
				OnDragEnter: func(core.DragEvent) { refused++ },
				OnDrop:      func(core.DragEvent) { t.Error("a refusing view took the drop") }},
			core.Scroll{TestID: "rows", Style: core.Style{Height: core.Pt(200)}, Children: rows},
			core.View{TestID: "blank", Style: core.Style{Height: core.Pt(120)}},
		}}
	}, nsgotest.Size(320, 560))

	// The source's middle is at (50, 30) and the list spans 120 to 320: over
	// the refusing view, into the list's bottom edge for about a second, then
	// up to its middle.
	path := []core.Point{{Y: 60}, {Y: 278}}
	for range 40 {
		path = append(path, core.Point{Y: 276}, core.Point{Y: 278})
	}
	path = append(path, core.Point{Y: 190})
	app.LongPressDrag("source", path...)
	app.Settle()
	offset := app.Find("rows").Offset.Y
	if !previewShown || refused != 0 || entered == 0 || len(drops) != 1 || drops[0] < 4 || offset < 100 {
		t.Fatalf("preview=%t refused=%d entered=%d drops=%v offset=%v", previewShown, refused, entered, drops, offset)
	}
	if app.Exists("preview") {
		t.Fatal("the preview outlived the drop")
	}

	// Let go below the list, where nothing takes the value.
	entered, left = 0, 0
	app.LongPressDrag("source", core.Point{Y: 150}, core.Point{Y: 350})
	app.Settle()
	if len(drops) != 1 || entered != left || app.Exists("preview") {
		t.Fatalf("a cancelled drag: drops=%v entered=%d left=%d preview=%t", drops, entered, left, app.Exists("preview"))
	}
}
