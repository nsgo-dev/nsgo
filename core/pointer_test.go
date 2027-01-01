package core

import (
	"fmt"
	"math"
	"reflect"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestHitTestsFollowNestedTransformsAndClips(t *testing.T) {
	for _, clipped := range []bool{false, true} {
		t.Run(map[bool]string{false: "overflow", true: "clipped"}[clipped], func(t *testing.T) {
			var got []PressEvent
			var touch, responder Point
			style := Style{Position: Absolute, Left: Pt(100), Top: Pt(100), Width: Pt(40), Height: Pt(40),
				Transform: Transform{Rotate: 90, Scale: 2}}
			if clipped {
				style.Overflow = Hidden
			}
			h := newHost(t, Size{Width: 400, Height: 400}, func(*Scope) Node {
				return View{Children: []Node{View{TestID: "parent", Style: style, Children: []Node{
					View{TestID: "button", Style: Style{Position: Absolute, Left: Pt(5), Top: Pt(5), Width: Pt(20), Height: Pt(20),
						Transform: Transform{TranslateY: -100}}, OnPress: func(e PressEvent) { got = append(got, e) },
						OnTouch:   func(e TouchEvent) { touch = e.Touches[0].Position },
						Responder: &Responder{Claims: []TouchClaim{{}}, OnGrant: func(e ResponderEvent) { responder = e.Position }}},
				}}}}
			})
			h.commit()
			// Child (10, 10) is drawn at (330, 110): first translated above its parent, then rotated and scaled about its center.
			at := Point{X: 330, Y: 110}
			id := h.tree.HitTest(at)
			if clipped {
				if id != 0 {
					t.Fatalf("clipped child hit = %d", id)
				}
				return
			}
			if id != h.find("button").id {
				t.Fatalf("drawn child hit = %d, want button", id)
			}
			h.tree.PressAt(driver.Event{Page: at})
			if len(got) != 1 || math.Abs(float64(got[0].Position.X-10)) > .001 || math.Abs(float64(got[0].Position.Y-10)) > .001 || got[0].PagePosition != at {
				t.Fatalf("press = %+v, want local (10,10) at %+v", got, at)
			}
			if id := h.tree.HitTest(Point{X: 115, Y: 115}); id != 0 {
				t.Fatalf("old layout position hit = %d", id)
			}
			h.find("parent").props.PointerEvents = PointerEventsBoxNone
			if id := h.tree.HitTest(at); id != h.find("button").id {
				t.Fatalf("box-none parent hid drawn child: hit = %d", id)
			}
			h.tree.Dispatch(finger(GestureBegan, at, 0))
			for name, p := range map[string]Point{"touch": touch, "responder": responder} {
				if math.Abs(float64(p.X-10)) > .001 || math.Abs(float64(p.Y-10)) > .001 {
					t.Errorf("%s local = %+v, want (10,10)", name, p)
				}
			}
			h.tree.Dispatch(finger(GestureEnded, at, 10))
		})
	}
}

func TestOverflowFlagsChildrenTransformedOutOfTheirParent(t *testing.T) {
	var shift *Signal[Points]
	var clip *Signal[bool]
	pressed := 0
	h := newHost(t, Size{Width: 400, Height: 400}, func(cx *Scope) Node {
		shift, clip = NewSignal(cx, Points(0)), NewSignal(cx, false)
		return View{Children: []Node{
			View{TestID: "parent", StyleFunc: func() Style {
				s := Style{Position: Absolute, Left: Pt(100), Top: Pt(100), Width: Pt(40), Height: Pt(40)}
				if clip.Get() {
					s.Overflow = Hidden
				}
				return s
			}, Children: []Node{
				View{TestID: "child", OnPress: func(PressEvent) { pressed++ }, StyleFunc: func() Style {
					return Style{Width: Pt(20), Height: Pt(20), Transform: Transform{TranslateY: shift.Get()}}
				}},
			}},
		}}
	})
	flag := func(b *driver.MountBatch) (sent, transformed bool) {
		for _, it := range b.Items {
			if it.Kind == driver.ItemOverflow && it.ID == h.find("parent").id {
				sent, transformed = true, it.Transformed
			}
		}
		return sent, transformed
	}
	// Children laid out inside an untransformed parent are not searched outside it.
	if sent, _ := flag(h.commit()); sent || h.find("parent").sent.transformed {
		t.Fatal("untransformed children flagged")
	}
	shift.Set(-100)
	if sent, transformed := flag(h.commit()); !sent || !transformed {
		t.Fatalf("transformed child: ItemOverflow sent %v, transformed %v", sent, transformed)
	}
	if h.tree.PressAt(driver.Event{Page: Point{X: 110, Y: 10}}); pressed != 1 {
		t.Fatalf("presses where the child is drawn = %d", pressed)
	}
	// A transition back to none can still draw it elsewhere, so the flag stays.
	shift.Set(0)
	if sent, _ := flag(h.commit()); sent || !h.find("parent").sent.transformed {
		t.Fatal("the flag went with the transform")
	}
	clip.Set(true)
	if sent, transformed := flag(h.commit()); !sent || transformed {
		t.Fatalf("clipped parent: ItemOverflow sent %v, transformed %v", sent, transformed)
	}
}

func TestOverflowFollowsHeldChildrenThatResize(t *testing.T) {
	var tall *Signal[bool]
	h := newHost(t, Size{Width: 200, Height: 300}, func(cx *Scope) Node {
		tall = NewSignal(cx, false)
		rows := make([]Node, 60)
		for i := range rows {
			rows[i] = View{TestID: "row " + strconv.Itoa(i), Style: Style{Height: Pt(30), FlexShrink: NoShrink}}
		}
		rows[59] = View{TestID: "row 59", StyleFunc: func() Style {
			if tall.Get() {
				return Style{Height: Pt(90), FlexShrink: NoShrink}
			}
			return Style{Height: Pt(30), FlexShrink: NoShrink}
		}}
		// The parent is shorter than its rows, which overflow it down the scroll view.
		return Scroll{TestID: "scroll", Style: Style{Height: Pt(300)}, Children: []Node{
			View{TestID: "parent", Style: Style{Height: Pt(30), FlexShrink: NoShrink}, Children: rows},
		}}
	})
	h.commit()
	h.paced()
	parent, last := h.find("parent"), h.find("row 59")
	if last.created {
		t.Fatal("row 59 far below the viewport has a view, want it culled")
	}
	if got := parent.sent.overflow.Size.Height; got != 60*30 {
		t.Fatalf("parent's overflow height = %v, want %v", got, 60*30)
	}
	tall.Set(true)
	var sent *driver.MountItem
	b := h.commit()
	for i, it := range b.Items {
		if it.Kind == driver.ItemOverflow && it.ID == parent.id {
			sent = &b.Items[i]
		}
	}
	if last.created {
		t.Fatal("row 59 got a view when it resized, want it still held")
	}
	if sent == nil || sent.Frame.Size.Height != 59*30+90 {
		t.Fatalf("parent's ItemOverflow after a held row resized = %+v, want height %v", sent, 59*30+90)
	}
}

func TestPointerEventsCarryPositionsAndModifiers(t *testing.T) {
	var presses []PressEvent
	var moves []MouseEvent
	var menus []ContextMenuEvent
	h := newHost(t, Size{Width: 100, Height: 100}, func(cx *Scope) Node {
		return View{Children: []Node{
			View{Style: Style{Height: Pt(40)}, TestID: "v",
				OnPress:       func(e PressEvent) { presses = append(presses, e) },
				OnPressDown:   func(e PressEvent) { presses = append(presses, e) },
				OnMouseMove:   func(e MouseEvent) { moves = append(moves, e) },
				OnContextMenu: func(e ContextMenuEvent) { menus = append(menus, e) }},
			View{Style: Style{Height: Pt(40)}, TestID: "plain", OnMouseEnter: func(MouseEvent) {}},
		}}
	})
	h.commit()
	n := h.find("v")
	m := n.events()
	for _, k := range []driver.EventKind{driver.EventPress, driver.EventPressDown, driver.EventMouseMove, driver.EventContextMenu} {
		if !m.Has(k) {
			t.Errorf("events lack %v", k)
		}
	}
	if m := h.find("plain").events(); m.Has(driver.EventMouseMove) {
		t.Error("a view without move handlers reports moves")
	}
	shift := Modifiers{Shift: true}
	h.tree.Dispatch(driver.Event{Kind: driver.EventPressDown, ID: n.id, Point: Point{X: 5, Y: 6}, Page: Point{X: 5, Y: 46}, Modifiers: shift, Count: 2})
	h.tree.Dispatch(driver.Event{Kind: driver.EventPress, ID: n.id, Point: Point{X: 5, Y: 6}, Page: Point{X: 5, Y: 46}, Modifiers: shift, Count: 2})
	want := PressEvent{Position: Point{X: 5, Y: 6}, PagePosition: Point{X: 5, Y: 46}, Modifiers: shift, Clicks: 2}
	if len(presses) != 2 || presses[0] != want || presses[1] != want {
		t.Fatalf("presses = %+v, want two of %+v", presses, want)
	}
	h.tree.Dispatch(driver.Event{Kind: driver.EventMouseMove, ID: n.id, Point: Point{X: 1, Y: 2}, Page: Point{X: 1, Y: 42},
		Modifiers: Modifiers{Platform: true}, Button: MouseButtonLeft})
	if want := (MouseEvent{Position: Point{X: 1, Y: 2}, PagePosition: Point{X: 1, Y: 42}, Modifiers: Modifiers{Platform: true}, PressedButton: MouseButtonLeft,
		Pointer: PointerMouse, Pressure: 0.5}); len(moves) != 1 || !reflect.DeepEqual(moves[0], want) {
		t.Fatalf("moves = %+v", moves)
	}
	h.tree.Dispatch(driver.Event{Kind: driver.EventContextMenu, ID: n.id, Point: Point{X: 7, Y: 8}, Page: Point{X: 7, Y: 48}, Modifiers: Modifiers{Control: true}})
	if len(menus) != 1 || menus[0].Position != (Point{X: 7, Y: 8}) || menus[0].PagePosition != (Point{X: 7, Y: 48}) || menus[0].Modifiers != (Modifiers{Control: true}) || menus[0].Anchor != (Bounds{}) {
		t.Fatalf("menus = %+v", menus)
	}
	if !(driver.Event{Kind: driver.EventMouseMove}).Mergeable() {
		t.Fatal("mouse moves do not merge")
	}
}

func TestContextMenuDeclineBubblesToEnclosingViews(t *testing.T) {
	// Zero-value ContextMenuEvent.Decline is a safe no-op.
	(ContextMenuEvent{}).Decline()

	type hit struct {
		who string
		pos Point
		pg  Point
		mod Modifiers
	}
	var hits []hit
	declineInner := true
	declineMid := true
	declineSpan := true
	declineText := true
	h := newHost(t, Size{Width: 200, Height: 200}, func(cx *Scope) Node {
		record := func(who string, decline *bool) func(ContextMenuEvent) {
			return func(e ContextMenuEvent) {
				hits = append(hits, hit{who: who, pos: e.Position, pg: e.PagePosition, mod: e.Modifiers})
				if decline != nil && *decline {
					e.Decline()
				}
			}
		}
		return View{
			TestID:        "outer",
			Style:         Style{Padding: All(10)},
			OnContextMenu: record("outer", nil),
			Children: []Node{
				View{
					TestID:        "mid",
					Style:         Style{Padding: All(15)},
					OnContextMenu: record("mid", &declineMid),
					Children: []Node{
						View{
							TestID:   "disabled-mid",
							Disabled: func() bool { return true },
							// Disabled intermediate ancestor is skipped when bubbling from an enabled child if ever reached;
							// here we place a sibling enabled view below to test disabled skip separately.
						},
						View{
							TestID:        "inner",
							Style:         Style{Height: Pt(40)},
							OnContextMenu: record("inner", &declineInner),
						},
					},
				},
				Text{
					TestID:        "para",
					OnContextMenu: record("text", &declineText),
					Spans: []Span{
						{Content: "see "},
						{Content: "link", OnContextMenu: record("span", &declineSpan)},
					},
				},
				Overlay{
					Children: []Node{
						View{
							TestID:        "overlay-inner",
							Style:         Style{Width: Pt(50), Height: Pt(50)},
							OnContextMenu: record("overlay-inner", &declineInner),
						},
					},
				},
			},
		}
	})
	h.commit()

	// Inner declines -> mid declines -> outer handles, converting Position to each ancestor's space.
	inner := h.find("inner")
	mods := Modifiers{Shift: true}
	h.tree.Dispatch(driver.Event{Kind: driver.EventContextMenu, ID: inner.id, Point: Point{X: 5, Y: 6}, Page: Point{X: 30, Y: 31}, Modifiers: mods})
	if len(hits) != 3 || hits[0].who != "inner" || hits[1].who != "mid" || hits[2].who != "outer" {
		t.Fatalf("decline chain hits = %+v, want inner -> mid -> outer", hits)
	}
	if hits[0].pos != (Point{X: 5, Y: 6}) || hits[1].pos != (Point{X: 20, Y: 21}) || hits[2].pos != (Point{X: 30, Y: 31}) {
		t.Fatalf("converted local positions = %+v", hits)
	}
	for _, h := range hits {
		if h.pg != (Point{X: 30, Y: 31}) || h.mod != mods {
			t.Fatalf("bubbled event lost page/modifiers: %+v", h)
		}
	}

	// Mid handles without declining -> stops before outer.
	hits = nil
	declineMid = false
	h.tree.Dispatch(driver.Event{Kind: driver.EventContextMenu, ID: inner.id, Point: Point{X: 5, Y: 6}, Page: Point{X: 30, Y: 31}, Modifiers: mods})
	if len(hits) != 2 || hits[0].who != "inner" || hits[1].who != "mid" {
		t.Fatalf("mid-handled hits = %+v, want inner -> mid", hits)
	}

	// Inner handles without declining -> stops immediately.
	hits = nil
	declineInner = false
	h.tree.Dispatch(driver.Event{Kind: driver.EventContextMenu, ID: inner.id, Point: Point{X: 5, Y: 6}, Page: Point{X: 30, Y: 31}})
	if len(hits) != 1 || hits[0].who != "inner" {
		t.Fatalf("inner-handled hits = %+v, want inner only", hits)
	}

	// Span declines -> Text.OnContextMenu -> declines -> outer handles.
	hits = nil
	para := h.find("para")
	h.tree.Dispatch(driver.Event{Kind: driver.EventContextMenu, ID: para.id, Index: 5, Point: Point{X: 12, Y: 4}, Page: Point{X: 22, Y: 54}})
	if len(hits) != 3 || hits[0].who != "span" || hits[1].who != "text" || hits[2].who != "outer" {
		t.Fatalf("span decline chain hits = %+v, want span -> text -> outer", hits)
	}

	// Declining inside a hoisted overlay does not leak to outer views behind the overlay.
	hits = nil
	declineInner = true
	overlayInner := h.find("overlay-inner")
	h.tree.Dispatch(driver.Event{Kind: driver.EventContextMenu, ID: overlayInner.id, Point: Point{X: 4, Y: 4}, Page: Point{X: 4, Y: 4}})
	if len(hits) != 1 || hits[0].who != "overlay-inner" {
		t.Fatalf("overlay decline leaked to background: %+v", hits)
	}
}

func TestMouseEnterAndLeaveSayWhereAndPressesCountOne(t *testing.T) {
	var got []MouseEvent
	var press PressEvent
	h := newHost(t, Size{Width: 100, Height: 100}, func(cx *Scope) Node {
		return View{TestID: "v", OnPress: func(e PressEvent) { press = e },
			OnMouseEnter: func(e MouseEvent) { got = append(got, e) },
			OnMouseLeave: func(e MouseEvent) { got = append(got, e) }}
	})
	h.commit()
	n := h.find("v")
	in := MouseEvent{Position: Point{X: 1, Y: 2}, PagePosition: Point{X: 3, Y: 4}, Modifiers: Modifiers{Shift: true}, Pointer: PointerMouse}
	out := MouseEvent{Position: Point{X: -1, Y: 2}, PagePosition: Point{X: 1, Y: 4}, PressedButton: MouseButtonRight, Pointer: PointerMouse, Pressure: 0.5}
	h.tree.Dispatch(driver.Event{Kind: driver.EventMouseEnter, ID: n.id, Point: in.Position, Page: in.PagePosition, Modifiers: in.Modifiers})
	h.tree.Dispatch(driver.Event{Kind: driver.EventMouseLeave, ID: n.id, Point: out.Position, Page: out.PagePosition, Button: out.PressedButton})
	if len(got) != 2 || !reflect.DeepEqual(got[0], in) || !reflect.DeepEqual(got[1], out) {
		t.Fatalf("got %+v", got)
	}
	// A press from the keyboard or a screen reader knows no pointer.
	h.tree.Dispatch(driver.Event{Kind: driver.EventPress, ID: n.id})
	if press != (PressEvent{Clicks: 1}) {
		t.Fatalf("press = %+v", press)
	}
}

func TestReachFollowsPointerEventsSlopAndArea(t *testing.T) {
	frame := Bounds{Origin: Point{X: 10, Y: 10}, Size: Size{Width: 20, Height: 20}}
	area := Bounds{Origin: Point{X: 0, Y: 0}, Size: Size{Width: 20, Height: 60}} // children reach 40 points below
	for _, c := range []struct {
		name     string
		props    driver.ViewProps
		p        Point
		self, in bool
	}{
		{"inside", driver.ViewProps{}, Point{X: 15, Y: 15}, true, true},
		{"below, in the area", driver.ViewProps{}, Point{X: 15, Y: 50}, false, true},
		{"beside", driver.ViewProps{}, Point{X: 40, Y: 15}, false, false},
		{"in the slop", driver.ViewProps{HitSlop: All(12)}, Point{X: 40, Y: 15}, true, false},
		{"none", driver.ViewProps{PointerEvents: PointerEventsNone}, Point{X: 15, Y: 15}, false, false},
		{"box-none", driver.ViewProps{PointerEvents: PointerEventsBoxNone}, Point{X: 15, Y: 15}, false, true},
		{"box-only", driver.ViewProps{PointerEvents: PointerEventsBoxOnly}, Point{X: 15, Y: 50}, false, false},
	} {
		self, in, _ := driver.Reach(frame, &c.props, area, c.p)
		if self != c.self || in != c.in {
			t.Errorf("%s: Reach = %v, %v; want %v, %v", c.name, self, in, c.self, c.in)
		}
	}
}

func TestOverflowAreasLetChildrenOutsideTheirParentTakePresses(t *testing.T) {
	var pressed []string
	press := func(name string) func(PressEvent) { return func(PressEvent) { pressed = append(pressed, name) } }
	h := newHost(t, Size{Width: 200, Height: 200}, func(cx *Scope) Node {
		return View{Children: []Node{
			View{TestID: "field", Style: Style{Height: Pt(30)}, Children: []Node{
				View{TestID: "menu", OnPress: press("menu"),
					Style: Style{Position: Absolute, Top: Pt(30), Width: Pt(100), Height: Pt(60)}},
			}},
			View{TestID: "below", OnPress: press("below"),
				Style: Style{Position: Absolute, Top: Pt(120), Width: Pt(200), Height: Pt(50)}},
		}}
	})
	b := h.commit()
	field := h.find("field")
	var area Bounds
	for _, it := range b.Items {
		if it.Kind == driver.ItemOverflow && it.ID == field.id {
			area = it.Frame
		}
	}
	if area != (Bounds{Size: Size{Width: 200, Height: 90}}) {
		t.Fatalf("field's area = %+v", area)
	}
	if got := h.tree.HitTest(Point{X: 50, Y: 50}); got != h.find("menu").id {
		t.Fatalf("hit at the menu = %d, want the menu", got)
	}
	h.tree.PressAt(driver.Event{Page: Point{X: 50, Y: 50}})
	if len(pressed) != 1 || pressed[0] != "menu" {
		t.Fatalf("pressed %v", pressed)
	}
	if got := h.tree.HitTest(Point{X: 150, Y: 50}); got != 0 {
		t.Fatalf("hit beside the menu = %d, want none", got)
	}
}

// A child's hit slop past its parent widens the parent's overflow area,
// so a platform that looks for a touch's target inside it reaches the
// slop, and a press there presses the child.
func TestOverflowAreasTakeHitSlop(t *testing.T) {
	var pressed int
	h := newHost(t, Size{Width: 200, Height: 200}, func(cx *Scope) Node {
		return View{Style: Style{Padding: All(40)}, Children: []Node{
			View{TestID: "row", Style: Style{Height: Pt(28), Direction: Row}, Children: []Node{
				View{TestID: "button", OnPress: func(PressEvent) { pressed++ }, HitSlop: Edges{Top: 8, Bottom: 8, Left: 4},
					Style: Style{Width: Pt(60), Height: Pt(28)}},
			}},
		}}
	})
	b := h.commit()
	row := h.find("row")
	var area Bounds
	for _, it := range b.Items {
		if it.Kind == driver.ItemOverflow && it.ID == row.id {
			area = it.Frame
		}
	}
	if want := (Bounds{Origin: Point{X: -4, Y: -8}, Size: Size{Width: 124, Height: 44}}); area != want {
		t.Fatalf("row's area = %+v, want %+v", area, want)
	}
	h.tree.PressAt(driver.Event{Page: Point{X: 60, Y: 34}})
	if pressed != 1 {
		t.Fatalf("a press in the hit slop above the row pressed %d times, want once", pressed)
	}
}

func TestPointerEventsNoneLetsPressesThrough(t *testing.T) {
	h := newHost(t, Size{Width: 100, Height: 100}, func(cx *Scope) Node {
		return View{Children: []Node{
			View{TestID: "under", OnPress: func(PressEvent) {}, Style: Style{Position: Absolute, Width: Pt(100), Height: Pt(100)}},
			View{TestID: "over", OnPress: func(PressEvent) {}, PointerEvents: PointerEventsNone,
				Style: Style{Position: Absolute, Width: Pt(100), Height: Pt(100)}},
		}}
	})
	h.commit()
	if got := h.tree.HitTest(Point{X: 50, Y: 50}); got != h.find("under").id {
		t.Fatalf("hit = %d, want the view under the one that takes no pointer", got)
	}
}

func TestMouseButtonDownAndUpDeliverAllFiveButtons(t *testing.T) {
	var downs, ups []MouseButtonEvent
	var alerted int
	h := newHost(t, Size{Width: 200, Height: 100}, func(cx *Scope) Node {
		return View{Children: []Node{
			View{TestID: "pad",
				OnMouseDown: func(e MouseButtonEvent) { downs = append(downs, e) },
				OnMouseUp:   func(e MouseButtonEvent) { ups = append(ups, e) }},
			View{TestID: "upOnly", OnMouseUp: func(e MouseButtonEvent) { ups = append(ups, e) }},
			View{TestID: "plain"},
		}}
	})
	b := h.commit()
	pad, upOnly, plain := h.find("pad"), h.find("upOnly"), h.find("plain")
	masks := map[driver.NodeID]driver.EventMask{}
	for _, it := range b.Items {
		if it.Kind == driver.ItemEvents {
			masks[it.ID] = it.Events
		}
	}
	if !masks[pad.id].Has(driver.EventMouseDown) || !masks[upOnly.id].Has(driver.EventMouseDown) || masks[plain.id].Has(driver.EventMouseDown) {
		t.Fatalf("masks: pad=%v upOnly=%v plain=%v", masks[pad.id].Has(driver.EventMouseDown), masks[upOnly.id].Has(driver.EventMouseDown), masks[plain.id].Has(driver.EventMouseDown))
	}
	// OnMouseDown / OnMouseUp must not turn a plain view into a pressable Tab stop.
	if pad.takesPresses() || upOnly.takesPresses() {
		t.Fatal("OnMouseDown/OnMouseUp turned a view into a pressable")
	}

	buttons := []MouseButton{MouseButtonLeft, MouseButtonRight, MouseButtonMiddle, MouseButtonBack, MouseButtonForward}
	for i, btn := range buttons {
		mods := Modifiers{Shift: i%2 == 1}
		h.tree.Dispatch(driver.Event{Kind: driver.EventMouseDown, ID: pad.id, Point: Point{X: 10, Y: 20}, Page: Point{X: 30, Y: 40}, Modifiers: mods, Button: btn, Count: uint32(i + 1)})
		h.tree.Dispatch(driver.Event{Kind: driver.EventMouseUp, ID: pad.id, Point: Point{X: 11, Y: 21}, Page: Point{X: 31, Y: 41}, Modifiers: mods, Button: btn, Count: uint32(i + 1)})
	}
	if len(downs) != 5 || len(ups) != 5 {
		t.Fatalf("downs=%d ups=%d, want 5 each", len(downs), len(ups))
	}
	for i, btn := range buttons {
		mods := Modifiers{Shift: i%2 == 1}
		wantDown := MouseButtonEvent{Position: Point{X: 10, Y: 20}, PagePosition: Point{X: 30, Y: 40}, Modifiers: mods, Button: btn, Clicks: i + 1,
			Pointer: PointerMouse, Pressure: 0.5}
		wantUp := MouseButtonEvent{Position: Point{X: 11, Y: 21}, PagePosition: Point{X: 31, Y: 41}, Modifiers: mods, Button: btn, Clicks: i + 1,
			Pointer: PointerMouse}
		if downs[i] != wantDown || ups[i] != wantUp {
			t.Fatalf("button %s: down=%+v up=%+v", btn, downs[i], ups[i])
		}
	}
	// A view with only OnMouseUp hears ups and ignores downs.
	h.tree.Dispatch(driver.Event{Kind: driver.EventMouseDown, ID: upOnly.id, Button: MouseButtonRight})
	h.tree.Dispatch(driver.Event{Kind: driver.EventMouseUp, ID: upOnly.id, Button: MouseButtonRight, Count: 1})
	if len(ups) != 6 || ups[5].Button != MouseButtonRight || ups[5].Clicks != 1 {
		t.Fatalf("upOnly: ups=%+v", ups)
	}
	// Focus-loss release carries Clicks == 0.
	h.tree.Dispatch(driver.Event{Kind: driver.EventMouseDown, ID: pad.id, Button: MouseButtonMiddle})
	h.tree.Dispatch(driver.Event{Kind: driver.EventMouseUp, ID: pad.id, Button: MouseButtonMiddle})
	if len(ups) != 7 || ups[6].Clicks != 0 || ups[6].Button != MouseButtonMiddle {
		t.Fatalf("focus-loss release: %+v", ups[len(ups)-1])
	}
	// EventAlert is distinct from EventMouseDown and routes to the alert callback.
	h.tree.root.ShowAlert(AlertConfig{Title: "Hi", Actions: []AlertAction{{Label: "OK"}}}, func(i int) { alerted = i + 1 })
	b = h.commit()
	var alertID uint32
	for _, it := range b.Items {
		if it.Kind == driver.ItemAlert && it.Alert() != nil {
			alertID = it.Alert().ID
		}
	}
	h.tree.Dispatch(driver.Event{Kind: driver.EventAlert, Count: alertID, Index: 0})
	if alerted != 1 {
		t.Fatalf("EventAlert callback ran %d, want 1", alerted)
	}
}

func TestMouseButtonsDownTracksHeldButtons(t *testing.T) {
	var renders int
	var root *Scope
	h := newHost(t, Size{Width: 200, Height: 100}, func(cx *Scope) Node {
		root = cx
		return Text{TestID: "held", ContentFunc: func() string {
			renders++
			return fmt.Sprintf("%v left=%v right=%v none=%v",
				MouseButtonsDown(cx),
				MouseButtonHeld(cx, MouseButtonLeft),
				MouseButtonHeld(cx, MouseButtonRight),
				MouseButtonHeld(cx, MouseButtonNone))
		}}
	})
	b := h.commit()
	asked := false
	for _, it := range b.Items {
		if it.Kind == driver.ItemKeymap && it.HeldMouseButtons {
			asked = true
		}
	}
	if !asked {
		t.Fatal("first commit did not set HeldMouseButtons on ItemKeymap")
	}
	shows := func(want string) {
		t.Helper()
		h.commit()
		if got := h.find("held").text.content; got != want {
			t.Fatalf("shows %q, want %q", got, want)
		}
	}
	shows("[] left=false right=false none=false")
	h.tree.Dispatch(driver.Event{Kind: driver.EventMouseDown, Button: MouseButtonRight})
	shows("[right] left=false right=true none=false")
	h.tree.Dispatch(driver.Event{Kind: driver.EventMouseDown, Button: MouseButtonLeft})
	// Returned in canonical button order (left before right).
	shows("[left right] left=true right=true none=false")
	before := renders
	// Duplicate down for an already-held button does not rerender.
	h.tree.Dispatch(driver.Event{Kind: driver.EventMouseDown, Button: MouseButtonLeft})
	h.commit()
	if renders != before {
		t.Fatalf("duplicate down rendered %d more times", renders-before)
	}
	var framed []MouseButton
	root.RequestAnimationFrame(func(time.Time) { framed = MouseButtonsDown(root) })
	h.frame()
	if !slices.Equal(framed, []MouseButton{MouseButtonLeft, MouseButtonRight}) {
		t.Fatalf("frame callback read %v", framed)
	}
	h.tree.Dispatch(driver.Event{Kind: driver.EventMouseUp, Button: MouseButtonLeft})
	shows("[right] left=false right=true none=false")
	h.tree.Dispatch(driver.Event{Kind: driver.EventMouseUp, Button: MouseButtonRight})
	shows("[] left=false right=false none=false")
}

func TestMouseButtonsDownFromFrameAsksPlatform(t *testing.T) {
	var root *Scope
	h := newHost(t, Size{Width: 200, Height: 100}, func(cx *Scope) Node {
		root = cx
		return View{}
	})
	h.commit()
	root.RequestAnimationFrame(func(time.Time) { MouseButtonsDown(root) })
	h.frame()
	asked := false
	for _, it := range h.commit().Items {
		if it.Kind == driver.ItemKeymap && it.HeldMouseButtons {
			asked = true
		}
	}
	if !asked {
		t.Fatal("frame read did not commit HeldMouseButtons on ItemKeymap")
	}
}

func TestMouseEventsNameTheirPointerAndCarryAPensState(t *testing.T) {
	var moves []MouseEvent
	var downs []MouseButtonEvent
	h := newHost(t, Size{Width: 100, Height: 100}, func(cx *Scope) Node {
		return View{Style: Style{Padding: All(10)}, Children: []Node{View{TestID: "v", Style: Style{Height: Pt(40)},
			OnMouseMove: func(e MouseEvent) { moves = append(moves, e) },
			OnMouseDown: func(e MouseButtonEvent) { downs = append(downs, e) }}}}
	})
	h.commit()
	n := h.find("v")
	pen := PointerState{Pointer: PointerPen, Pressure: 0.25, TiltX: 30, TiltY: -15, Eraser: true, Barrel: true}
	h.tree.Dispatch(driver.Event{Kind: driver.EventMouseMove, ID: n.id, Point: Point{X: 5, Y: 6}, Page: Point{X: 15, Y: 16},
		Button: MouseButtonLeft, PointerState: pen,
		Coalesced: []PointerSample{{PagePosition: Point{X: 13, Y: 14}, Pressure: 0.2, TiltX: 29, Time: time.Millisecond}}})
	want := MouseEvent{Position: Point{X: 5, Y: 6}, PagePosition: Point{X: 15, Y: 16}, PressedButton: MouseButtonLeft, PointerState: pen}
	sample := []PointerSample{{Position: Point{X: 3, Y: 4}, PagePosition: Point{X: 13, Y: 14}, Pressure: 0.2, TiltX: 29, Time: time.Millisecond}}
	if len(moves) != 1 || !reflect.DeepEqual(moves[0].Coalesced(), sample) {
		t.Fatalf("moves = %+v, want samples %+v", moves, sample)
	}
	got := moves[0]
	got.coalesced = nil
	if got != want {
		t.Fatalf("move = %+v, want %+v", got, want)
	}
	// A platform that names no device reports the mouse, at the DOM's
	// pressure for a button down or up.
	h.tree.Dispatch(driver.Event{Kind: driver.EventMouseDown, ID: n.id, Button: MouseButtonLeft, Count: 1})
	h.tree.Dispatch(driver.Event{Kind: driver.EventMouseMove, ID: n.id})
	if len(downs) != 1 || downs[0].PointerState != (PointerState{Pointer: PointerMouse, Pressure: 0.5}) {
		t.Fatalf("downs = %+v", downs)
	}
	if moves[1].PointerState != (PointerState{Pointer: PointerMouse}) || moves[1].Coalesced() != nil || moves[1] != (MouseEvent{Pointer: PointerMouse}) {
		t.Fatalf("a hovering mouse = %+v", moves[1])
	}
}

func TestPressAtRespectsSiblingOcclusionPointerEventsModalHoistAndZeroOpacity(t *testing.T) {
	t.Run("foreground sibling occludes lower button and bubbles to pressable parent", func(t *testing.T) {
		var presses []string
		var parentPressable *Signal[bool]
		var coverPE *Signal[PointerEvents]
		var coverOpacity *Signal[float32]
		var coverRef, underRef Ref
		h := newHost(t, Size{Width: 200, Height: 200}, func(cx *Scope) Node {
			parentPressable = NewSignal(cx, false)
			coverPE = NewSignal(cx, PointerEventsAuto)
			coverOpacity = NewSignal(cx, float32(1))
			fill := Style{Position: Absolute, Left: Pt(0), Top: Pt(0), Width: Pt(100), Height: Pt(100)}
			return Dynamic(func(*Scope) Node {
				parent := View{
					TestID: "parent",
					Style:  Style{Width: Pt(100), Height: Pt(100)},
					Children: []Node{
						View{
							Ref:     &underRef,
							TestID:  "under",
							Style:   fill,
							OnPress: func(PressEvent) { presses = append(presses, "under") },
						},
						View{
							Ref:           &coverRef,
							TestID:        "cover",
							PointerEvents: coverPE.Get(),
							Style:         fill.Merge(Style{Opacity: Alpha(coverOpacity.Get())}),
							Children: []Node{
								View{
									TestID:  "cover-child",
									Style:   Style{Width: Pt(40), Height: Pt(40)},
									OnPress: func(PressEvent) { presses = append(presses, "cover-child") },
								},
							},
						},
					},
				}
				if parentPressable.Get() {
					parent.OnPress = func(PressEvent) { presses = append(presses, "parent") }
				}
				return parent
			})
		})
		h.commit()
		at := Point{X: 70, Y: 70}
		// Plain foreground sibling (PointerEventsAuto) occludes "under".
		if got := h.tree.HitTest(at); got != 0 {
			t.Fatalf("HitTest over occluding sibling = %d, want 0", got)
		}
		h.tree.PressAt(driver.Event{Page: at})
		if len(presses) != 0 {
			t.Fatalf("PressAt punched through occluding sibling: %v", presses)
		}
		// When parent is pressable, cover still occludes "under" and bubbles to parent.
		parentPressable.Set(true)
		h.commit()
		h.tree.PressAt(driver.Event{Page: at})
		if !slices.Equal(presses, []string{"parent"}) {
			t.Fatalf("PressAt with pressable parent = %v, want [parent]", presses)
		}
		// PointerEventsNone lets presses pass through to "under".
		presses = nil
		coverPE.Set(PointerEventsNone)
		h.commit()
		h.tree.PressAt(driver.Event{Page: at})
		if !slices.Equal(presses, []string{"under"}) {
			t.Fatalf("PressAt through PointerEventsNone = %v, want [under]", presses)
		}
		// PointerEventsBoxNone passes through outside its child, and hits child inside.
		presses = nil
		coverPE.Set(PointerEventsBoxNone)
		h.commit()
		h.tree.PressAt(driver.Event{Page: at})
		h.tree.PressAt(driver.Event{Page: Point{X: 20, Y: 20}})
		if !slices.Equal(presses, []string{"under", "cover-child"}) {
			t.Fatalf("PressAt through PointerEventsBoxNone = %v, want [under cover-child]", presses)
		}
		// PointerEventsBoxOnly blocks cover-child and occludes under (bubbling to parent).
		presses = nil
		coverPE.Set(PointerEventsBoxOnly)
		h.commit()
		h.tree.PressAt(driver.Event{Page: Point{X: 20, Y: 20}})
		if !slices.Equal(presses, []string{"parent"}) {
			t.Fatalf("PressAt on PointerEventsBoxOnly = %v, want [parent]", presses)
		}
		// Opacity: 0 passes through to "under" in PressAt, HitTest, and Ref.HitTest.
		presses = nil
		coverPE.Set(PointerEventsAuto)
		coverOpacity.Set(0)
		h.commit()
		if _, ok := coverRef.HitTest(at); ok {
			t.Fatal("zero-opacity cover matched Ref.HitTest")
		}
		if _, ok := underRef.HitTest(at); !ok {
			t.Fatal("under did not match Ref.HitTest behind zero-opacity cover")
		}
		h.tree.PressAt(driver.Event{Page: at})
		if !slices.Equal(presses, []string{"under"}) {
			t.Fatalf("PressAt through Opacity: 0 = %v, want [under]", presses)
		}
	})

	t.Run("modal and hoist boundaries stop PressAt", func(t *testing.T) {
		var presses []string
		var showModal *Signal[bool]
		h := newHost(t, Size{Width: 200, Height: 200}, func(cx *Scope) Node {
			showModal = NewSignal(cx, false)
			return View{
				OnPress: func(PressEvent) { presses = append(presses, "root") },
				Children: []Node{
					View{
						TestID:  "behind",
						Style:   Style{Position: Absolute, Left: Pt(0), Top: Pt(0), Width: Pt(200), Height: Pt(200)},
						OnPress: func(PressEvent) { presses = append(presses, "behind") },
					},
					Overlay{
						Style: Style{Position: Absolute, Left: Pt(10), Top: Pt(10), Width: Pt(60), Height: Pt(60)},
						Children: []Node{
							View{TestID: "popover-panel", Style: Style{Width: Pt(60), Height: Pt(60)}},
						},
					},
					Show{When: showModal.Get, Then: func(*Scope) Node {
						return Modal{
							Children: []Node{
								View{
									TestID: "modal-card",
									Style:  Style{Position: Absolute, Left: Pt(20), Top: Pt(20), Width: Pt(80), Height: Pt(80)},
									Children: []Node{
										View{
											TestID:  "modal-btn",
											Style:   Style{Width: Pt(40), Height: Pt(40)},
											OnPress: func(PressEvent) { presses = append(presses, "modal-btn") },
										},
									},
								},
							},
						}
					}},
				},
			}
		})
		h.commit()
		// Pressing a non-pressable panel inside a hoisted Overlay must not bubble to root.OnPress or punch through to "behind".
		h.tree.PressAt(driver.Event{Page: Point{X: 30, Y: 30}})
		if len(presses) != 0 {
			t.Fatalf("PressAt on non-pressable Overlay leaked to %v, want none", presses)
		}
		// With a Modal open, pressing behind the modal card or on the modal backdrop does not reach "behind" or "root".
		showModal.Set(true)
		h.commit()
		h.tree.PressAt(driver.Event{Page: Point{X: 150, Y: 150}})
		h.tree.PressAt(driver.Event{Page: Point{X: 80, Y: 80}})
		if len(presses) != 0 {
			t.Fatalf("PressAt outside/on-backdrop of Modal leaked to %v, want none", presses)
		}
		// Pressing the button inside the Modal succeeds.
		h.tree.PressAt(driver.Event{Page: Point{X: 30, Y: 30}})
		if !slices.Equal(presses, []string{"modal-btn"}) {
			t.Fatalf("PressAt inside Modal = %v, want [modal-btn]", presses)
		}
	})
}

func TestAuxClickStopPropagation(t *testing.T) {
	// Zero-value StopPropagation is a safe no-op.
	(AuxClickEvent{}).StopPropagation()

	var log []string
	stopInner, stopMid := false, false
	h := newHost(t, Size{Width: 200, Height: 200}, func(*Scope) Node {
		return View{
			TestID: "outer",
			Style:  Style{Padding: All(10)},
			OnAuxClick: func(e AuxClickEvent) {
				log = append(log, "outer:"+e.Button.String())
			},
			Children: []Node{
				View{
					TestID: "mid",
					Style:  Style{Padding: All(10)},
					OnAuxClick: func(e AuxClickEvent) {
						log = append(log, "mid:"+e.Button.String())
						if stopMid {
							e.StopPropagation()
						}
					},
					Children: []Node{
						View{
							TestID: "inner",
							Style:  Style{Height: Pt(40)},
							OnAuxClick: func(e AuxClickEvent) {
								log = append(log, "inner:"+e.Button.String())
								if stopInner {
									e.StopPropagation()
								}
							},
						},
					},
				},
			},
		}
	})
	h.commit()
	inner := h.find("inner")
	click := func(btn MouseButton) {
		h.tree.Dispatch(driver.Event{
			Kind:   driver.EventAuxClick,
			ID:     inner.id,
			Index:  int(inner.id),
			Page:   Point{X: 30, Y: 30},
			Button: btn,
		})
		h.commit()
	}

	// Unstopped click bubbles inner -> mid -> outer.
	click(MouseButtonMiddle)
	if want := []string{"inner:middle", "mid:middle", "outer:middle"}; !slices.Equal(log, want) {
		t.Fatalf("unstopped auxclick = %v, want %v", log, want)
	}

	// Inner calls StopPropagation -> mid and outer do not hear it.
	log = nil
	stopInner = true
	click(MouseButtonRight)
	if want := []string{"inner:right"}; !slices.Equal(log, want) {
		t.Fatalf("inner-stopped auxclick = %v, want %v", log, want)
	}

	// Mid calls StopPropagation -> inner and mid hear it, outer does not.
	log = nil
	stopInner = false
	stopMid = true
	click(MouseButtonBack)
	if want := []string{"inner:back", "mid:back"}; !slices.Equal(log, want) {
		t.Fatalf("mid-stopped auxclick = %v, want %v", log, want)
	}

	// Stopping one queued click does not suppress a second queued click in the same commit.
	log = nil
	stopInner = true
	stopMid = false
	h.tree.Dispatch(driver.Event{Kind: driver.EventAuxClick, ID: inner.id, Index: int(inner.id), Page: Point{X: 30, Y: 30}, Button: MouseButtonMiddle})
	h.tree.Dispatch(driver.Event{Kind: driver.EventAuxClick, ID: inner.id, Index: int(inner.id), Page: Point{X: 30, Y: 30}, Button: MouseButtonForward})
	h.commit()
	if want := []string{"inner:middle", "inner:forward"}; !slices.Equal(log, want) {
		t.Fatalf("two queued stopped auxclicks = %v, want %v", log, want)
	}
}

func TestPressEventPointerAndContextMenuAnchorDecline(t *testing.T) {
	var down, up, press, long, spanPress, labelTarget PressEvent
	var outerMenu ContextMenuEvent
	var targetRef Ref
	h := newHost(t, Size{Width: 200, Height: 200}, func(*Scope) Node {
		return View{
			OnContextMenu: func(e ContextMenuEvent) { outerMenu = e },
			Children: []Node{
				View{
					TestID:      "btn",
					OnPressDown: func(e PressEvent) { down = e },
					OnPressUp:   func(e PressEvent) { up = e },
					OnPress:     func(e PressEvent) { press = e },
					OnLongPress: func(e PressEvent) { long = e },
				},
				Text{
					TestID: "txt",
					Spans: []Span{
						{Content: "open "},
						{Content: "link", OnPress: func(e PressEvent) { spanPress = e }},
					},
				},
				View{TestID: "lbl", LabelFor: &targetRef},
				View{TestID: "ctrl", Ref: &targetRef, OnPress: func(e PressEvent) { labelTarget = e }},
				Input{
					TestID: "in",
					Style:  Style{Height: Pt(30)},
					OnContextMenu: func(e ContextMenuEvent) {
						e.Decline()
					},
				},
			},
		}
	})
	h.commit()

	btn := h.find("btn")
	for _, tc := range []struct {
		kind driver.EventKind
		ptr  PointerKind
		slot *PressEvent
	}{
		{driver.EventPressDown, PointerTouch, &down},
		{driver.EventPressUp, PointerTouch, &up},
		{driver.EventPress, PointerPen, &press},
		{driver.EventLongPress, PointerMouse, &long},
	} {
		h.tree.Dispatch(driver.Event{Kind: tc.kind, ID: btn.id, Pointer: tc.ptr, Count: 1})
		if tc.slot.Pointer != tc.ptr {
			t.Fatalf("%v Pointer = %v, want %v", tc.kind, tc.slot.Pointer, tc.ptr)
		}
	}

	txt := h.find("txt")
	h.tree.Dispatch(driver.Event{Kind: driver.EventPress, ID: txt.id, Index: 6, Pointer: PointerTouch, Count: 1})
	if spanPress.Pointer != PointerTouch {
		t.Fatalf("span OnPress Pointer = %v, want PointerTouch", spanPress.Pointer)
	}

	lbl := h.find("lbl")
	h.tree.Dispatch(driver.Event{Kind: driver.EventPress, ID: lbl.id, Pointer: PointerMouse, Count: 1})
	if labelTarget.Pointer != PointerMouse {
		t.Fatalf("LabelFor target OnPress Pointer = %v, want PointerMouse", labelTarget.Pointer)
	}

	in := h.find("in")
	inBounds := h.tree.surfaceBounds(in)
	h.tree.Dispatch(driver.Event{
		Kind:   driver.EventContextMenu,
		ID:     in.id,
		Page:   Point{X: 25, Y: inBounds.Origin.Y + 8},
		Bounds: Bounds{Origin: Point{X: 10, Y: inBounds.Origin.Y + 4}, Size: Size{Width: 40, Height: 14}},
	})
	wantAnchor := Bounds{Origin: Point{X: 25, Y: inBounds.Origin.Y + 4}, Size: Size{Height: 14}}
	if outerMenu.Anchor != wantAnchor {
		t.Fatalf("declined input ContextMenu Anchor = %+v, want %+v", outerMenu.Anchor, wantAnchor)
	}
}
