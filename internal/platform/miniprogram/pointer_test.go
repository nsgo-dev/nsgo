package miniprogram

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// lastOp returns the arguments of the last op code sent that start with prefix.
func lastOp(h *fakeHost, code, prefix string) string {
	got := ""
	for _, o := range h.ops(code) {
		if strings.HasPrefix(o, prefix) {
			got = o
		}
	}
	return got
}

func viewProps(id driver.NodeID, p driver.ViewProps) driver.MountItem {
	return driver.MountItem{Kind: driver.ItemViewProps, ID: id, ViewProps: &p}
}

// nested is views 1 > 2 > 3 > 4, all 100 points wide and tall, with presses on 2 and 4.
func nested(items ...driver.MountItem) (*mounter, *fakeHost) {
	h := &fakeHost{}
	m := newMounter(h)
	all := []driver.MountItem{}
	for id := driver.NodeID(1); id <= 4; id++ {
		all = append(all, driver.MountItem{Kind: driver.ItemCreate, ID: id, View: driver.KindView}, frame(id, 0, 0, 100, 100))
		if id > 1 {
			all = append(all, driver.MountItem{Kind: driver.ItemInsert, ID: id, Parent: id - 1})
		}
	}
	all = append(all, driver.MountItem{Kind: driver.ItemEvents, ID: 2, Events: 1 << driver.EventPress},
		driver.MountItem{Kind: driver.ItemEvents, ID: 4, Events: 1 << driver.EventPress})
	m.mount(&driver.MountBatch{Root: 1, Items: append(all, items...)})
	return m, h
}

func TestPointerEventsCSS(t *testing.T) {
	pe := func(id driver.NodeID, p driver.PointerEvents) driver.MountItem {
		return viewProps(id, driver.ViewProps{PointerEvents: p})
	}
	// Whether the render layer lets view 4 take a touch, as CSS inherits it.
	takes := func(m *mounter) bool {
		on := true
		for id := driver.NodeID(1); id <= 4; id++ {
			switch css := m.view(id).css; {
			case strings.Contains(css, "pointer-events:none"):
				on = false
			case strings.Contains(css, "pointer-events:auto"):
				on = true
			}
		}
		return on
	}
	for _, tc := range []struct {
		name  string
		items []driver.MountItem
		want  bool
	}{
		{"auto", nil, true},
		{"box-only", []driver.MountItem{pe(2, driver.PointerEventsBoxOnly)}, false},
		{"box-none", []driver.MountItem{pe(2, driver.PointerEventsBoxNone)}, true},
		{"box-none in none", []driver.MountItem{pe(2, driver.PointerEventsNone), pe(3, driver.PointerEventsBoxNone)}, false},
		{"box-none, then in none", []driver.MountItem{pe(3, driver.PointerEventsBoxNone), pe(2, driver.PointerEventsNone)}, false},
		{"box-none in box-only", []driver.MountItem{pe(3, driver.PointerEventsBoxNone), pe(2, driver.PointerEventsBoxOnly)}, false},
		{"box-only, back to auto", []driver.MountItem{pe(2, driver.PointerEventsBoxOnly), pe(2, driver.PointerEventsAuto)}, true},
		{"box-none, moved into none", []driver.MountItem{pe(3, driver.PointerEventsBoxNone), {Kind: driver.ItemRemove, ID: 3},
			pe(2, driver.PointerEventsNone), {Kind: driver.ItemInsert, ID: 3, Parent: 2}}, false},
	} {
		m, _ := nested(tc.items...)
		if got := takes(m); got != tc.want {
			t.Errorf("%s: view 4 takes touches %v, want %v", tc.name, got, tc.want)
		}
	}
	m, _ := nested(pe(2, driver.PointerEventsBoxOnly))
	if css := m.view(2).css; strings.Contains(css, "pointer-events:none") {
		t.Errorf("a box-only view takes no touches itself: %q", css)
	}
}

func TestHitSlopReachesTheRenderLayer(t *testing.T) {
	slop := viewProps(4, driver.ViewProps{HitSlop: driver.Edges{Top: 1, Right: 2, Bottom: 3, Left: 4}})
	m, h := nested(slop)
	if got, want := lastOp(h, "hs", "[4,"), `[4,"top:-1px;right:-2px;bottom:-3px;left:-4px;"]`; got != want {
		t.Errorf("hit slop sent %s, want %s", got, want)
	}
	// It is placed in the padding box, inside the border.
	m.mount(&driver.MountBatch{Items: []driver.MountItem{{Kind: driver.ItemViewStyle, ID: 4, ViewStyle: &driver.ViewStyle{Opacity: 1, BorderWidth: 10}}}})
	if got, want := lastOp(h, "hs", "[4,"), `[4,"top:-11px;right:-12px;bottom:-13px;left:-14px;"]`; got != want {
		t.Errorf("hit slop around a border sent %s, want %s", got, want)
	}
	m.mount(&driver.MountBatch{Items: []driver.MountItem{{Kind: driver.ItemEvents, ID: 4}}})
	if got := lastOp(h, "hs", "[4,"); got != "[4,null]" {
		t.Errorf("a view that takes no press kept its slop: %s", got)
	}
}

// TestPressOutside presses beside an overlay that listens for outside presses, as base's popups do.
func TestPressOutside(t *testing.T) {
	outside := 0
	p := newMPHarness(t, func(*core.Scope) core.Node {
		return core.View{Style: core.Style{Width: core.Pt(375), Height: core.Pt(667)}, Children: []core.Node{
			core.Overlay{
				AnchorBounds:   func() core.Bounds { return core.Bounds{Origin: core.Point{X: 10, Y: 10}} },
				OnPressOutside: func(core.Point) { outside++ },
				Children:       []core.Node{core.View{Style: core.Style{Width: core.Pt(50), Height: core.Pt(50)}}},
			},
		}}
	})
	// The page's root follows the touches no other view does.
	root := p.m.view(p.m.root)
	follows := func() string { return lastOp(p.h, "e", fmt.Sprintf("[%d,", root.id)) }
	if got := follows(); !strings.HasSuffix(got, ",8]") {
		t.Errorf("the root reports %q while an overlay listens", got)
	}
	in := newScreenInput(p.m)
	press := func(x, y driver.Points) {
		in.touch(driver.GestureBegan, at(1, x, y), at(1, x, y), 0)
		in.touch(driver.GestureEnded, at(1, x, y), nil, 50*time.Millisecond)
		p.flush()
	}
	press(30, 30)
	if outside != 0 {
		t.Errorf("a press on the overlay was outside it")
	}
	press(300, 500)
	if outside != 1 {
		t.Errorf("an overlay heard %d presses outside it, want 1", outside)
	}
	for v := range p.m.outside {
		p.m.mount(&driver.MountBatch{Items: []driver.MountItem{{Kind: driver.ItemEvents, ID: v.id}}})
	}
	if got := follows(); !strings.HasSuffix(got, ",0]") {
		t.Errorf("the root still reports %q with no overlay listening", got)
	}
}

// TestScrollTakesTheTouches drags a scroll view over a view that follows touches.
func TestScrollTakesTheTouches(t *testing.T) {
	drag := func(items ...driver.MountItem) (*mounter, []driver.GesturePhase) {
		m, h, in := scrolling(driver.ScrollBehavior{})
		m.mount(&driver.MountBatch{Items: append([]driver.MountItem{{Kind: driver.ItemEvents, ID: 2, Events: 1 << driver.EventTouch}}, items...)})
		in.touch(driver.GestureBegan, at(1, 100, 400), at(1, 100, 400), 0)
		for i := 1; i <= 5; i++ {
			y := driver.Points(400 - 20*i)
			in.touch(driver.GestureChanged, at(1, 100, y), at(1, 100, y), time.Duration(i)*16*time.Millisecond)
		}
		in.touch(driver.GestureEnded, at(1, 100, 300), nil, 100*time.Millisecond)
		var phases []driver.GesturePhase
		for _, e := range h.events {
			if e.Kind == driver.EventTouch {
				phases = append(phases, e.Phase)
			}
		}
		return m, slices.Compact(phases)
	}
	m, phases := drag()
	if want := []driver.GesturePhase{driver.GestureBegan, driver.GestureChanged, driver.GestureCancelled}; m.view(1).offset.Y == 0 || !slices.Equal(phases, want) {
		t.Errorf("scrolled to %v with touch phases %v, want %v", m.view(1).offset, phases, want)
	}
	// A responder that blocks native scrolling keeps its touches.
	m, phases = drag(driver.MountItem{Kind: driver.ItemBlockNative, ID: 2})
	if want := []driver.GesturePhase{driver.GestureBegan, driver.GestureChanged, driver.GestureEnded}; m.view(1).offset.Y != 0 || !slices.Equal(phases, want) {
		t.Errorf("a blocked scroll view scrolled to %v with touch phases %v, want %v", m.view(1).offset, phases, want)
	}
}

func TestScreenSnaps(t *testing.T) {
	for _, b := range []driver.ScrollBehavior{{SnapToInterval: 150}, {SnapToOffsets: []driver.Points{0, 450, 900, 1350}}} {
		m, _, in := scrolling(b)
		settle(in, fling(in))
		if y := float64(m.view(1).offset.Y); y == 0 || int(y+0.5)%150 != 0 {
			t.Errorf("%+v rests at %v", b, y)
		}
	}
}

func TestScreenDelayLongPress(t *testing.T) {
	m, h, in := scrolling(driver.ScrollBehavior{})
	m.mount(&driver.MountBatch{Items: []driver.MountItem{{Kind: driver.ItemEvents, ID: 2, Events: 1 << driver.EventLongPress},
		viewProps(2, driver.ViewProps{DelayLongPress: 800 * time.Millisecond})}})
	in.touch(driver.GestureBegan, at(1, 100, 400), at(1, 100, 400), 0)
	in.step(600 * time.Millisecond)
	early := len(h.events)
	in.step(800 * time.Millisecond)
	if n := len(h.events); early != 0 || n != 1 || h.events[0].Kind != driver.EventLongPress {
		t.Errorf("%d events by 600 ms, then %+v", early, h.events)
	}
}

// TestFocusAgainAfterBlur focuses a field, lets the user dismiss its keyboard, and focuses it again: the render layer focuses only when its focus property changes.
func TestFocusAgainAfterBlur(t *testing.T) {
	h := &fakeHost{}
	m := newMounter(h)
	focus := driver.MountItem{Kind: driver.ItemFocus, ID: 1}
	m.mount(&driver.MountBatch{Root: 1, Items: []driver.MountItem{
		{Kind: driver.ItemCreate, ID: 1, View: driver.KindInput}, frame(1, 0, 0, 200, 40),
		{Kind: driver.ItemInput, ID: 1, Payload: &driver.InputConfig{}}, focus,
	}})
	m.field(1, driver.EventFocus, "")
	if got := lastOp(h, "fo", "["); got != "[1,true]" {
		t.Errorf("focusing sent %s", got)
	}
	m.field(1, driver.EventBlur, "")
	if got := lastOp(h, "fo", "["); got != "[1,false]" {
		t.Errorf("the field's own blur sent %s", got)
	}
	m.mount(&driver.MountBatch{Items: []driver.MountItem{focus}})
	if got := lastOp(h, "fo", "["); got != "[1,true]" {
		t.Errorf("focusing again sent %s", got)
	}
}
