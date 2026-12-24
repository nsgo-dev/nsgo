//go:build linux && !android

package linux

import (
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestAFadingModalTakesDrops drops over a shown modal whose opacity is still 0: it goes to the modal, not to what is behind.
func TestAFadingModalTakesDrops(t *testing.T) {
	frame := driver.Bounds{Size: driver.Size{Width: 200, Height: 100}}
	drops := driver.EventMask(1 << driver.EventFileDrop)
	root := &view{id: 1, kind: driver.KindView, style: &driver.ViewStyle{Opacity: 1}, frame: frame, events: drops, props: &driver.ViewProps{AcceptsValueDrop: true}}
	modal := &view{id: 2, kind: driver.KindModal, parent: root, style: &driver.ViewStyle{}, frame: frame}
	root.children = []*view{modal}
	w := &window{root: 1, views: []*view{nil, root, modal}}
	at := driver.Point{X: 10, Y: 10}
	if got := w.dropDestination(at); got != nil {
		t.Errorf("files drop on view %d behind the modal", got.id)
	}
	if got, _, _, _ := w.valueDropDestination(at, "tab", driver.DragActionMove); got != nil {
		t.Errorf("a value drops on view %d behind the modal", got.id)
	}
	modal.events = drops
	if got := w.dropDestination(at); got != modal {
		t.Errorf("files drop on %v, want the modal", got)
	}
}

// TestPaintedRectsFollowShownOpacity leaves a view out of a painted window's input region by the opacity it shows, not its style's.
func TestPaintedRectsFollowShownOpacity(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	w := startTestWindow(t, func(cx *core.Scope) core.Node {
		cx.Effect(func() { cx.SetTitle("fading|ready") })
		return core.View{Style: core.Style{Width: core.Pct(100), Height: core.Pct(100)}, Children: []core.Node{
			core.View{TestID: "island", Style: abs(20, 40, 60, 20, core.RGB(0x888888))}}}
	}, Options{Title: "fading|start", Width: 400, Height: 300})
	waitForTitle(t, w, "fading|ready")
	pointerWait(t, "the window to lay out", func() bool {
		var ready bool
		w.onLoop(t, func() { ready = gtkWidgetGetMapped(w.surface) != 0 && len(w.paintedRects()) == 1 })
		return ready
	})
	w.onLoop(t, func() {
		var island *view
		for _, v := range w.views {
			if v != nil && v.viewProps().TestID == "island" {
				island = v
			}
		}
		style := *island.style
		defer func() { island.style, island.animated = &style, nil }()
		island.animated = &driver.AnimatedValues{Set: 1 << driver.PropOpacity}
		if n := len(w.paintedRects()); n != 0 {
			t.Errorf("a view animated to opacity 0 gives %d rectangles, want none", n)
		}
		faded := style
		faded.Opacity = 0
		island.style, island.animated = &faded, &driver.AnimatedValues{Set: 1 << driver.PropOpacity, Opacity: 0.5}
		if n := len(w.paintedRects()); n != 1 {
			t.Errorf("a view animated from opacity 0 gives %d rectangles, want 1", n)
		}
	})
}
