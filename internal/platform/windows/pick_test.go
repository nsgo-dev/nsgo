//go:build windows

package windows

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestPickFollowsPointerVisibility asks what uses pick for a point under a view whose opacity is 0, or animates: the answers are the hit test's.
func TestPickFollowsPointerVisibility(t *testing.T) {
	frame := driver.Bounds{Size: driver.Size{Width: 200, Height: 100}}
	at := driver.Point{X: 10, Y: 10}
	animated := func(opacity float32) driver.AnimatedValues {
		return driver.AnimatedValues{Set: 1 << driver.PropOpacity, Opacity: opacity}
	}
	for name, tc := range map[string]struct {
		over view
		hit  bool
	}{
		"a shown modal at opacity 0":     {view{kind: driver.KindModal, style: &driver.ViewStyle{}}, true},
		"a view at opacity 0":            {view{kind: driver.KindView, style: &driver.ViewStyle{}}, false},
		"a view animated to opacity 0":   {view{kind: driver.KindView, style: &driver.ViewStyle{Opacity: 1}, animated: animated(0)}, false},
		"a view animated from opacity 0": {view{kind: driver.KindView, style: &driver.ViewStyle{}, animated: animated(0.5)}, true},
		"a hidden modal":                 {view{kind: driver.KindModal, style: &driver.ViewStyle{Hidden: true, Opacity: 1}}, false},
	} {
		t.Run(name, func(t *testing.T) {
			root := &view{id: 1, kind: driver.KindView, style: &driver.ViewStyle{Opacity: 1}, frame: frame,
				props: &driver.ViewProps{WindowDrag: driver.WindowDragOn, Label: "behind"}, events: 1 << driver.EventFileDrop}
			over := &tc.over
			over.id, over.parent, over.frame = 2, root, frame
			over.props, over.events = &driver.ViewProps{WindowDrag: driver.WindowDragOff, Label: "over"}, 1<<driver.EventFileDrop
			root.children = []*view{over}
			w := &window{root: 1, scale: 1, views: []*view{nil, root, over}}

			want := root
			if tc.hit {
				want = over
			}
			if got := hit(root, at, func(*view) bool { return true }); got != want {
				t.Fatalf("hit = view %d, want %d", got.id, want.id)
			}
			if got := pick(root, at); got != want {
				t.Errorf("pick = view %d, want %d", got.id, want.id)
			}
			if got := w.windowDragAt(at); got == tc.hit {
				t.Errorf("a press drags the window: %v", got)
			}
			if got := w.dropTargetAt(at); got != want {
				t.Errorf("files drop on %v, want view %d", got, want.id)
			}
			if got := w.fromPoint(10, 10); got == nil || got.id != want.id {
				t.Errorf("UI Automation finds %v, want view %d", got, want.id)
			}
		})
	}
}

// TestFocusScopeIsAModalFadingIn keeps the focus in a shown modal whose opacity is still 0, as on macOS and Linux.
func TestFocusScopeIsAModalFadingIn(t *testing.T) {
	root := &view{id: 1, kind: driver.KindView, style: &driver.ViewStyle{Opacity: 1}}
	modal := &view{id: 2, kind: driver.KindModal, parent: root, style: &driver.ViewStyle{}}
	root.children = []*view{modal}
	w := &window{root: 1, views: []*view{nil, root, modal}}
	if got := w.focusScope(); got != modal {
		t.Errorf("the scope is view %d, want the modal", got.id)
	}
	modal.style = &driver.ViewStyle{Hidden: true, Opacity: 1}
	if got := w.focusScope(); got != root {
		t.Errorf("a hidden modal leaves the scope at view %d, want the root", got.id)
	}
}
