//go:build linux && !android

package linux

import (
	"testing"
	"time"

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

// coveredField opens a window with a field and what over puts on it, and returns a check, run on the loop, that GTK's picking gives the field's editor the pointer only where the hit test does, reporting whether it does, and a way to find a view.
func coveredField(t *testing.T, title string, over func(cx *core.Scope) core.Node) (w *window, reachesField func() bool, find func(id string) *view) {
	t.Helper()
	if testing.Short() {
		t.Skip("opens a window")
	}
	w = startTestWindow(t, func(cx *core.Scope) core.Node {
		cx.Effect(func() { cx.SetTitle(title + "|ready") })
		return core.View{Style: core.Style{Width: core.Pct(100), Height: core.Pct(100)}, Children: []core.Node{
			core.Input{TestID: "field", Style: abs(20, 40, 200, 40, core.RGB(0xeeeeee))}, over(cx)}}
	}, Options{Title: title + "|start", Width: 400, Height: 300})
	waitForTitle(t, w, title+"|ready")
	find = func(id string) *view {
		for _, v := range w.views {
			if v != nil && !v.deleted && v.viewProps().TestID == id {
				return v
			}
		}
		return nil
	}
	pointerWait(t, "the window to lay out", func() bool {
		var ready bool
		w.onLoop(t, func() {
			field := find("field")
			ready = gtkWidgetGetMapped(w.surface) != 0 && gtkWidgetGetWidth(w.surface) >= 400 && field != nil && field.entry != 0 && field.allocated && gtkWidgetGetMapped(field.entry) != 0
		})
		return ready
	})
	return w, func() bool {
		at := driver.Point{X: 100, Y: 60}
		picks := false
		for p := gtkWidgetPick(w.surface, float64(at.X), float64(at.Y), gtkPickDefault); p != 0 && p != w.surface; p = gtkWidgetGetParent(p) {
			picks = picks || w.entries[p] != nil
		}
		if hits := hit(w.view(w.root), at, func(*view) bool { return true }) == find("field"); picks != hits {
			t.Errorf("GTK picks the field: %v, the hit test finds it: %v", picks, hits)
		}
		return picks
	}, find
}

// TestAFadingModalCoversAField shows a modal at opacity 0 over a field, which GTK's picking must not reach.
func TestAFadingModalCoversAField(t *testing.T) {
	w, reachesField, find := coveredField(t, "fading-modal", func(*core.Scope) core.Node {
		return core.Modal{Animation: core.ModalNone, Style: core.Style{Opacity: core.Alpha(0)}, Children: []core.Node{
			core.View{TestID: "in the modal", Style: abs(0, 200, 10, 10, core.RGB(0x888888))}}}
	})
	w.onLoop(t, func() {
		in := find("in the modal")
		if in == nil || in.parent.kind != driver.KindModal || in.parent.shownStyle().Opacity != 0 {
			t.Error("no modal at opacity 0")
			return
		}
		if reachesField() {
			t.Error("the pointer reaches the field behind the modal")
		}
	})
}

// TestAFadedViewUncoversAField fades a view over a field out and in, by an animated value and by a transition: it covers the field exactly while it shows, and the frames in between leave the covers alone.
func TestAFadedViewUncoversAField(t *testing.T) {
	for _, by := range []string{"animated value", "transition"} {
		t.Run(by, func(t *testing.T) {
			var fade func(to float64)
			w, reachesField, find := coveredField(t, "faded "+by, func(cx *core.Scope) core.Node {
				style := abs(20, 40, 200, 40, core.RGB(0x888888))
				if by == "animated value" {
					opacity := core.NewAnimatedValue(cx, 1)
					style.Animated = &core.AnimatedStyle{Opacity: opacity}
					fade = func(to float64) {
						cx.Post(func() {
							cx.StartAnimation(core.Timing(opacity, to, core.TimingConfig{Duration: 300 * time.Millisecond}), nil)
						})
					}
					return core.View{TestID: "over", Style: style}
				}
				opacity := core.NewSignal(cx, 1.0)
				fade = func(to float64) { cx.Post(func() { opacity.Set(to) }) }
				return core.View{TestID: "over", StyleFunc: func() core.Style {
					style := style
					style.Opacity = core.Alpha(float32(opacity.Get()))
					style.Transition = core.Transition{Duration: 300 * time.Millisecond}
					return style
				}}
			})
			w.onLoop(t, func() {
				if reachesField() {
					t.Error("the pointer reaches the field under the view")
				}
			})
			for _, to := range []float64{0, 1} {
				fade(to)
				between := 0
				mark := &view{deleted: true} // a new look at the covers drops it
				pointerWait(t, "the fade to end", func() bool {
					var ended bool
					w.onLoop(t, func() {
						over := find("over")
						shown := over.shownStyle().Opacity
						reached := reachesField()
						if ended = shown == float32(to); ended && reached != (to == 0) {
							t.Errorf("faded to %v, the pointer reaches the field: %v", to, reached)
						}
						if shown > 0 && shown < 1 {
							if between++; between == 1 && w.pickCovers != nil {
								w.pickCovers[mark] = struct{}{}
							} else if _, kept := w.pickCovers[mark]; !kept {
								t.Errorf("at opacity %v the covers were looked for again", shown)
							}
						}
					})
					return ended
				})
				if between < 2 {
					t.Errorf("saw %d frames of the fade to %v, want some", between, to)
				}
			}
		})
	}
}
