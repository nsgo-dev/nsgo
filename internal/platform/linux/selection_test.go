//go:build linux && !android

package linux

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestTouchResponderBlocksSelection(t *testing.T) {
	visible := &driver.ViewStyle{Opacity: 1}
	root := &view{
		id: 1, kind: driver.KindView,
		frame: driver.Bounds{Size: driver.Size{Width: 400, Height: 200}},
		style: visible, props: &driver.ViewProps{SelectionArea: true},
	}
	text := &view{
		id: 2, kind: driver.KindText, parent: root,
		frame: driver.Bounds{Size: driver.Size{Width: 380, Height: 200}},
		style: visible, props: &driver.ViewProps{Selectable: driver.SelectableOn},
	}
	responder := &view{
		id: 3, kind: driver.KindView, parent: root,
		frame: driver.Bounds{Origin: driver.Point{X: 380}, Size: driver.Size{Width: 20, Height: 200}},
		style: visible, props: &driver.ViewProps{TouchResponder: true},
	}
	root.children = []*view{text, responder}
	w := &window{root: 1, views: []*view{nil, root, text, responder}}

	if area, _ := w.areaAt(driver.Point{X: 390, Y: 100}); area != nil {
		t.Fatalf("areaAt over touch responder = %v, want nil", area)
	}
	if area, _ := w.areaAt(driver.Point{X: 100, Y: 100}); area != root {
		t.Fatalf("areaAt over text = %v, want root %v", area, root)
	}

	panel := &view{id: 5, kind: driver.KindView, style: visible, props: &driver.ViewProps{TouchResponder: true}}
	label := &view{id: 6, kind: driver.KindText, parent: panel, style: visible, props: &driver.ViewProps{Selectable: driver.SelectableOn}}
	if label.selects() {
		t.Fatal("selectable text inside a touch responder selects")
	}
	panel.ownProps().TouchResponder = false
	if !label.selects() {
		t.Fatal("selectable text outside a touch responder does not select")
	}
}

func TestTouchResponderBlocksWindowDrag(t *testing.T) {
	visible := &driver.ViewStyle{Opacity: 1}
	root := &view{
		id: 1, kind: driver.KindView,
		frame: driver.Bounds{Size: driver.Size{Width: 400, Height: 200}},
		style: visible, props: &driver.ViewProps{WindowDrag: driver.WindowDragOn},
	}
	responder := &view{
		id: 2, kind: driver.KindView, parent: root,
		frame: driver.Bounds{Origin: driver.Point{X: 380}, Size: driver.Size{Width: 20, Height: 200}},
		style: visible, props: &driver.ViewProps{TouchResponder: true},
	}
	root.children = []*view{responder}
	w := &window{root: 1, views: []*view{nil, root, responder}}

	if w.beginWindowDrag(1, 0, driver.Point{X: 390, Y: 100}) {
		t.Fatal("beginWindowDrag over touch responder = true, want false")
	}
}

// TestPressableParentLetsTextSelect holds a selectable text under a
// pressable view, as in a dialog's popup, to selecting as on macOS: the
// press goes on to the pressable view, and the text shows no I-beam.
func TestPressableParentLetsTextSelect(t *testing.T) {
	visible := &driver.ViewStyle{Opacity: 1}
	popup := &view{
		id: 1, kind: driver.KindView,
		frame: driver.Bounds{Size: driver.Size{Width: 400, Height: 200}},
		style: visible, events: driver.EventMask(1) << driver.EventPress,
	}
	text := &view{
		id: 2, kind: driver.KindText, parent: popup,
		frame: driver.Bounds{Size: driver.Size{Width: 200, Height: 20}},
		style: visible, props: &driver.ViewProps{Selectable: driver.SelectableOn},
	}
	plain := &view{
		id: 3, kind: driver.KindText, parent: popup,
		frame: driver.Bounds{Origin: driver.Point{Y: 40}, Size: driver.Size{Width: 200, Height: 20}},
		style: visible,
	}
	popup.children = []*view{text, plain}
	w := &window{root: 1, views: []*view{nil, popup, text, plain}}

	area, onPress := w.areaAt(driver.Point{X: 10, Y: 10})
	if area != text || !onPress {
		t.Fatalf("areaAt over selectable text = %v, %v; want the text, pressing", area, onPress)
	}
	if area, _ := w.areaAt(driver.Point{X: 10, Y: 50}); area != nil {
		t.Fatalf("areaAt over plain text = %v, want nil", area)
	}
	if text.selects() {
		t.Fatal("text under a pressable view shows the I-beam")
	}
}
