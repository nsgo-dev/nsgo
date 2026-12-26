//go:build linux && !android

package linux

import (
	"testing"
	"testing/synctest"
	"time"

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

func monospaceTextLayout(s string, charW, lineH driver.Points) *textLayout {
	clusters := make([]driver.CaretCluster, len(s))
	for i := range s {
		clusters[i] = driver.CaretCluster{
			Start: i,
			End:   i + 1,
			Left:  driver.Points(i) * charW,
			Right: driver.Points(i+1) * charW,
		}
	}
	cl := driver.CaretLayout{{
		Start:    0,
		End:      len(s),
		Box:      driver.Bounds{Size: driver.Size{Width: driver.Points(len(s)) * charW, Height: lineH}},
		Clusters: clusters,
	}}
	l := &textLayout{
		text:   s,
		width:  driver.Points(len(s)) * charW,
		height: lineH,
	}
	l.carets.Set(func() driver.CaretLayout { return cl })
	return l
}

func TestTouchSelectionHandlesDragOverlayPreservationAndTapClear(t *testing.T) {
	const content = "alpha beta gamma"
	visible := &driver.ViewStyle{Opacity: 1}
	root := &view{
		id: 1, kind: driver.KindView,
		frame: driver.Bounds{Size: driver.Size{Width: 400, Height: 200}},
		style: visible,
	}
	page := &view{
		id: 2, kind: driver.KindView, parent: root,
		frame: driver.Bounds{Size: driver.Size{Width: 400, Height: 200}},
		style: visible,
	}
	area := &view{
		id: 3, kind: driver.KindView, parent: page,
		frame: driver.Bounds{Size: driver.Size{Width: 300, Height: 120}},
		style: visible, props: &driver.ViewProps{SelectionArea: true},
	}
	text := &view{
		id: 4, kind: driver.KindText, parent: area,
		frame:   driver.Bounds{Origin: driver.Point{X: 10, Y: 20}, Size: driver.Size{Width: 200, Height: 20}},
		content: driver.Bounds{Size: driver.Size{Width: 200, Height: 20}},
		style:   visible,
		plain:   content,
		text:    monospaceTextLayout(content, 10, 20),
	}
	rowButton := &view{
		id: 5, kind: driver.KindView, parent: page,
		frame:  driver.Bounds{Origin: driver.Point{X: 10, Y: 140}, Size: driver.Size{Width: 120, Height: 40}},
		style:  visible,
		events: driver.EventMask(1) << driver.EventPress,
	}
	longPressBtn := &view{
		id: 6, kind: driver.KindView, parent: area,
		frame:  driver.Bounds{Origin: driver.Point{X: 220, Y: 20}, Size: driver.Size{Width: 60, Height: 30}},
		style:  visible,
		events: driver.EventMask(1) << driver.EventLongPress,
	}
	overlayHost := &view{
		id: 7, kind: driver.KindView, parent: root,
		frame: driver.Bounds{Origin: driver.Point{X: 100, Y: 0}, Size: driver.Size{Width: 80, Height: 30}},
		style: visible,
	}
	copyPill := &view{
		id: 8, kind: driver.KindView, parent: overlayHost,
		frame:  driver.Bounds{Size: driver.Size{Width: 80, Height: 30}},
		style:  visible,
		events: driver.EventMask(1) << driver.EventPress,
	}
	area.children = []*view{text, longPressBtn}
	page.children = []*view{area, rowButton}
	overlayHost.children = []*view{copyPill}
	root.children = []*view{page, overlayHost}

	w := &window{
		root:  1,
		views: []*view{nil, root, page, area, text, rowButton, longPressBtn, overlayHost, copyPill},
	}

	// View with EventLongPress inside a SelectionArea keeps its own long press (no touch select timer armed).
	seqBefore := w.touchSelSeq
	if w.touchSelectDown(driver.Point{X: 230, Y: 30}) {
		t.Fatal("touchSelectDown consumed touch on EventLongPress view")
	}
	// cancelTouchSelect increments once, and no timer is armed after it.
	if w.touchSelSeq != seqBefore+1 {
		t.Fatalf("EventLongPress view armed touch selection timer: seq=%d, want %d", w.touchSelSeq, seqBefore+1)
	}

	// Select "beta" [6..10) at surface X=[70..110), Y=[20..40).
	w.selectTouchWord(area, driver.Point{X: 85, Y: 30})
	if !w.touchSel || w.selecting == nil || w.selecting.Model.Text(w.selecting) != "beta" {
		t.Fatalf("selectTouchWord selected %q (touchSel=%v), want \"beta\"", w.selecting.Model.Text(w.selecting), w.touchSel)
	}
	w.touchSelectUp()

	// Teardrop handles sit at (70 - 10, 40 + 10) = (60, 50) for start and (110 + 10, 40 + 10) = (120, 50) for end.
	startCaret, endCaret, ok := w.touchSelectionHandles()
	if !ok || startCaret.Origin.X != 70 || endCaret.Origin.X != 110 {
		t.Fatalf("touchSelectionHandles = (%+v, %+v, %v), want X=70 and X=110", startCaret, endCaret, ok)
	}

	// Grabbing the end handle consumes the touch and extends selection to "beta gamma".
	if !w.touchSelectDown(driver.Point{X: 122, Y: 52}) {
		t.Fatal("touchSelectDown near end teardrop handle did not consume touch")
	}
	if !w.touchSelectDrag(driver.Point{X: 182, Y: 52}) {
		t.Fatal("touchSelectDrag did not consume drag")
	}
	w.touchSelectUp()
	if got := w.selecting.Model.Text(w.selecting); got != "beta gamma" {
		t.Fatalf("after end handle drag, selected = %q, want \"beta gamma\"", got)
	}

	// Grabbing the start handle and dragging it past the end swaps HandleStart -> HandleEnd.
	if !w.touchSelectDown(driver.Point{X: 60, Y: 50}) {
		t.Fatal("touchSelectDown near start handle did not consume touch")
	}
	if w.touchSelHandle != driver.HandleStart {
		t.Fatalf("grabbed handle = %v, want HandleStart", w.touchSelHandle)
	}
	// Drag start handle back to X=0 first ("alpha beta gamma"), then grab end and drag or cross.
	w.touchSelectDrag(driver.Point{X: 0, Y: 50})
	if got := w.selecting.Model.Text(w.selecting); got != "alpha beta gamma" {
		t.Fatalf("after start handle drag left, selected = %q, want \"alpha beta gamma\"", got)
	}
	w.touchSelectUp()

	// Narrow back to "beta", then drag start handle past end ("beta" end at X=110 -> drag to X=170).
	w.selectTouchWord(area, driver.Point{X: 85, Y: 30})
	w.touchSelectUp()
	if !w.touchSelectDown(driver.Point{X: 60, Y: 50}) {
		t.Fatal("touchSelectDown on start handle failed")
	}
	w.touchSelectDrag(driver.Point{X: 160, Y: 50})
	if w.touchSelHandle != driver.HandleEnd {
		t.Fatalf("crossing start handle past end left handle=%v, want HandleEnd", w.touchSelHandle)
	}
	if got := w.selecting.Model.Text(w.selecting); got != " gamma" {
		t.Fatalf("crossed selection = %q, want \" gamma\"", got)
	}
	w.touchSelectUp()

	// Tapping an overlay action button (copyPill in root.children[1]) does NOT clear or consume the touch,
	// so the floating pill's OnPress can read and clear the selection.
	if w.touchSelectDown(driver.Point{X: 120, Y: 15}) {
		t.Fatal("touchSelectDown over overlay action pill consumed touch")
	}
	if !w.touchSel || w.selecting == nil {
		t.Fatal("touchSelectDown over overlay action pill cleared active selection")
	}

	// Tapping a non-overlay button (rowButton in root.children[0]) clears the selection AND consumes the tap
	// so it does not trigger rowButton's OnPress.
	if !w.touchSelectDown(driver.Point{X: 30, Y: 155}) {
		t.Fatal("touchSelectDown clearing active selection did not consume touch")
	}
	if w.touchSel || w.selecting != nil {
		t.Fatal("touchSelectDown outside overlay did not clear selection")
	}
}

// The touch that clears a selection is consumed as a tap, and held on a text selects the word there.
func TestTouchHeldWhileTextIsSelectedSelectsAnotherWord(t *testing.T) {
	const content = "alpha beta gamma"
	visible := &driver.ViewStyle{Opacity: 1}
	root := &view{
		id: 1, kind: driver.KindView,
		frame: driver.Bounds{Size: driver.Size{Width: 400, Height: 200}},
		style: visible,
	}
	area := &view{
		id: 2, kind: driver.KindView, parent: root,
		frame: driver.Bounds{Size: driver.Size{Width: 400, Height: 100}},
		style: visible, props: &driver.ViewProps{SelectionArea: true},
	}
	text := &view{
		id: 3, kind: driver.KindText, parent: area,
		frame:   driver.Bounds{Size: driver.Size{Width: 160, Height: 20}},
		content: driver.Bounds{Size: driver.Size{Width: 160, Height: 20}},
		style:   visible, plain: content,
		text: monospaceTextLayout(content, 10, 20),
	}
	root.children, area.children = []*view{area}, []*view{text}
	alpha, gamma, outside := driver.Point{X: 15, Y: 10}, driver.Point{X: 145, Y: 10}, driver.Point{X: 200, Y: 150}

	for _, tc := range []struct {
		name string
		at   driver.Point
		hold time.Duration
		want string
	}{
		{"tap on another word", gamma, longPressDelay / 2, ""},
		{"hold on another word", gamma, longPressDelay * 2, "gamma"},
		{"hold outside the area", outside, longPressDelay * 2, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				w := &window{root: 1, views: []*view{nil, root, area, text}}
				w.tasks = []func(){func() {}} // with one waiting, posting another does not wake GTK
				w.selectTouchWord(area, alpha)
				w.touchSelectUp()
				if !w.touchSelectDown(tc.at) {
					t.Error("the touch that clears a selection is not consumed")
				}
				if w.selecting != nil {
					t.Error("the touch did not clear the selection")
				}
				time.Sleep(tc.hold)
				synctest.Wait()
				w.runTasks()
				w.touchSelectUp()
				w.tasks = []func(){func() {}}
				time.Sleep(longPressDelay * 2) // nothing selects once the finger is up
				synctest.Wait()
				w.runTasks()
				got := ""
				if w.selecting != nil {
					got = w.selecting.Model.Text(w.selecting)
				}
				if got != tc.want {
					t.Errorf("selected %q, want %q", got, tc.want)
				}
			})
		})
	}
}

func TestLinkTextPassesPressesOutsideLinkSpansToParent(t *testing.T) {
	prevXY := pangoLayoutXyToIndex
	t.Cleanup(func() { pangoLayoutXyToIndex = prevXY })
	// Glyphs "hello link": [0..60) is plain "hello ", [60..100) is link "link".
	pangoLayoutXyToIndex = func(_ uintptr, x, y int32, index, trailing *int32) int32 {
		px, py := float64(x)/pangoScale, float64(y)/pangoScale
		*trailing = 0
		if py < 0 || py >= 20 || px < 0 || px >= 100 {
			*index = 0
			return 0
		}
		if px < 60 {
			*index = 2
			return 1
		}
		*index = 7
		return 1
	}

	visible := &driver.ViewStyle{Opacity: 1}
	card := &view{
		id: 1, kind: driver.KindView,
		frame:  driver.Bounds{Size: driver.Size{Width: 200, Height: 40}},
		style:  visible,
		events: 1<<driver.EventPress | 1<<driver.EventPressDown,
	}
	txt := &view{
		id: 2, kind: driver.KindText, parent: card,
		frame:   driver.Bounds{Size: driver.Size{Width: 200, Height: 20}},
		content: driver.Bounds{Size: driver.Size{Width: 200, Height: 20}},
		style:   visible,
		events:  1 << driver.EventPress,
		text:    &textLayout{text: "hello link", layout: 1},
		spans: []driver.TextSpan{
			{Start: 0, End: 6},
			{Start: 6, End: 10, Link: true},
		},
	}
	card.children = []*view{txt}
	w := &window{root: 1, views: []*view{nil, card, txt}}

	// Pressing on the link span hits the text view.
	if got := w.pressTarget(driver.Point{X: 75, Y: 10}); got != txt {
		t.Fatalf("pressTarget on link span = %v, want txt", got)
	}
	// Pressing on plain text or blank space passes through txt to enclosing card.
	if got := w.pressTarget(driver.Point{X: 20, Y: 10}); got != card {
		t.Fatalf("pressTarget on plain span = %v, want enclosing card", got)
	}
	if got := w.pressTarget(driver.Point{X: 150, Y: 10}); got != card {
		t.Fatalf("pressTarget on trailing blank = %v, want enclosing card", got)
	}

	// keepsFocusOnPress passes through non-link spans to a NoFocus or menu-item parent.
	card.ownProps().NoFocus = true
	if !w.keepsFocusOnPress(driver.Point{X: 20, Y: 10}) {
		t.Fatal("keepsFocusOnPress on plain span inside NoFocus card = false, want true")
	}
	if w.keepsFocusOnPress(driver.Point{X: 75, Y: 10}) {
		t.Fatal("keepsFocusOnPress on link span without NoFocus = true, want false")
	}
}
