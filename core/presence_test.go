package core

import (
	"slices"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestPresenceKeepsABranchUntilItsExitsEnd(t *testing.T) {
	var open *Signal[bool]
	var done []func()
	h := newHost(t, Size{Width: 100, Height: 200}, func(cx *Scope) Node {
		open = NewSignal(cx, true)
		return View{TestID: "box", Children: []Node{Presence{When: open.Get,
			Then: func(cx *Scope) Node {
				cx.OnExit(func(d func()) { done = append(done, d) })
				cx.OnExit(func(d func()) { done = append(done, d) })
				return Text{ContentFunc: func() string {
					if cx.Present() {
						return "sheet"
					}
					return "leaving"
				}}
			},
			Else: func(cx *Scope) Node { return Text{Content: "closed", TestID: "closed"} },
		}}}
	})
	h.commit()
	box := h.find("box")
	shown := func() (out []string) {
		for _, c := range box.sent.children {
			out = append(out, c.text.content)
		}
		return out
	}
	open.Set(false)
	h.commit()
	if got := shown(); !slices.Equal(got, []string{"leaving", "closed"}) {
		t.Fatalf("while the sheet leaves the box shows %q", got)
	}
	if len(done) != 2 {
		t.Fatalf("%d exits started, want 2", len(done))
	}
	done[0]()
	done[0]() // a second call counts once
	h.commit()
	if got := shown(); !slices.Equal(got, []string{"leaving", "closed"}) {
		t.Fatalf("with an exit playing the box shows %q", got)
	}
	done[1]()
	b := h.commit()
	if got := shown(); !slices.Equal(got, []string{"closed"}) {
		t.Fatalf("once the exits end the box shows %q", got)
	}
	if kinds(b)[driver.ItemDelete] != 1 {
		t.Errorf("the sheet's view was not deleted: %v", kinds(b))
	}

	// Without exits a branch goes at once, as Show's.
	open.Set(true)
	h.commit()
	if got := shown(); !slices.Equal(got, []string{"sheet"}) {
		t.Fatalf("closed left without exits, yet the box shows %q", got)
	}
}

func TestPresenceWaitsForTheLeavingBranch(t *testing.T) {
	var open *Signal[bool]
	var done func()
	builds := 0
	h := newHost(t, Size{Width: 100, Height: 200}, func(cx *Scope) Node {
		open = NewSignal(cx, true)
		return View{TestID: "box", Children: []Node{Presence{When: open.Get, Wait: true,
			Then: func(cx *Scope) Node {
				builds++
				cx.OnExit(func(d func()) { done = d })
				return Text{Content: "a", TestID: "a"}
			},
			Else: func(cx *Scope) Node { return Text{Content: "b"} },
		}}}
	})
	h.commit()
	box := h.find("box")
	shown := func() (out []string) {
		for _, c := range box.sent.children {
			out = append(out, c.text.content)
		}
		return out
	}
	open.Set(false)
	h.commit()
	// With Wait, Else ("b") waits until "a" finishes leaving.
	if got := shown(); !slices.Equal(got, []string{"a"}) || builds != 1 {
		t.Fatalf("while a leaves the box shows %q after %d builds", got, builds)
	}
	// Turning When back before "a" finishes leaving rescues "a" in place.
	open.Set(true)
	h.commit()
	if got := shown(); !slices.Equal(got, []string{"a"}) || builds != 1 {
		t.Fatalf("after reopening the box shows %q after %d builds", got, builds)
	}
	oldDone := done
	oldDone() // late done from the cancelled exit has no effect
	h.commit()
	if got := shown(); !slices.Equal(got, []string{"a"}) || builds != 1 {
		t.Fatalf("after late done the box shows %q after %d builds", got, builds)
	}
	// Closing again waits for the second exit before building Else ("b").
	open.Set(false)
	h.commit()
	if got := shown(); !slices.Equal(got, []string{"a"}) || builds != 1 {
		t.Fatalf("while a leaves a second time the box shows %q after %d builds", got, builds)
	}
	oldDone() // still stale
	h.commit()
	if got := shown(); !slices.Equal(got, []string{"a"}) {
		t.Fatalf("stale done removed a on second leave: %q", got)
	}
	done()
	h.commit()
	if got := shown(); !slices.Equal(got, []string{"b"}) || builds != 1 {
		t.Fatalf("once a left the box shows %q after %d builds", got, builds)
	}
}

func TestPresenceOfSwitchesKeys(t *testing.T) {
	var selected *Signal[string]
	var owner *Scope
	built := []string{}
	exits := map[string]func(){}
	h := newHost(t, Size{Width: 100, Height: 200}, func(cx *Scope) Node {
		owner = cx
		selected = NewSignal(cx, "a")
		return View{TestID: "box", Children: []Node{PresenceOf[string]{Key: selected.Get, Content: func(cx *Scope, key string) Node {
			built = append(built, key)
			cx.OnExit(func(done func()) { exits[key] = done })
			return Text{Content: key}
		}}}}
	})
	h.commit()
	box := h.find("box")
	owner.Batch(func() {
		selected.Set("b")
		selected.Set("c")
	})
	h.commit()
	if !slices.Equal(built, []string{"a", "c"}) {
		t.Fatalf("built %v, want a and c", built)
	}
	if got := box.sent.children; len(got) != 2 {
		t.Fatalf("branches = %d, want leaving and current", len(got))
	}
	exits["a"]()
	h.commit()
	if got := box.sent.children; len(got) != 1 {
		t.Fatalf("after exit branches = %d, want current alone", len(got))
	}
}

func TestPresenceOfWaitsForTheLeavingBranch(t *testing.T) {
	var selected *Signal[string]
	var leave func()
	built := 0
	h := newHost(t, Size{Width: 100, Height: 200}, func(cx *Scope) Node {
		selected = NewSignal(cx, "a")
		return View{TestID: "box", Children: []Node{PresenceOf[string]{Key: selected.Get, Wait: true, Content: func(cx *Scope, key string) Node {
			built++
			cx.OnExit(func(done func()) { leave = done })
			return Text{Content: key}
		}}}}
	})
	h.commit()
	box := h.find("box")
	selected.Set("b")
	h.commit()
	if built != 1 || len(box.sent.children) != 1 {
		t.Fatalf("while leaving built %d branches %d, want one branch and one build", built, len(box.sent.children))
	}
	leave()
	h.commit()
	if built != 2 || len(box.sent.children) != 1 {
		t.Fatalf("after leaving built %d branches %d, want two builds and one branch", built, len(box.sent.children))
	}
}

func TestPresenceOfBoundsLeavingBranches(t *testing.T) {
	var selected *Signal[string]
	exits := map[string]func(){}
	h := newHost(t, Size{Width: 100, Height: 200}, func(cx *Scope) Node {
		selected = NewSignal(cx, "a")
		return View{TestID: "box", Children: []Node{PresenceOf[string]{Key: selected.Get, MaxLeaving: 1, Content: func(cx *Scope, key string) Node {
			cx.OnExit(func(done func()) { exits[key] = done })
			return Text{Content: key}
		}}}}
	})
	h.commit()
	box := h.find("box")
	selected.Set("b")
	h.commit()
	selected.Set("c")
	h.commit()
	if got := box.sent.children; len(got) != 2 {
		t.Fatalf("branches = %d, want one leaving and current", len(got))
	}
	exits["b"]()
	h.commit()
	if got := box.sent.children; len(got) != 1 {
		t.Fatalf("after current exit branches = %d, want current alone", len(got))
	}
}

func TestMotionExitKeepsItsViewUntilItEnds(t *testing.T) {
	var open *Signal[bool]
	var m *Motion
	h := newHost(t, Size{Width: 100, Height: 200}, func(cx *Scope) Node {
		open = NewSignal(cx, true)
		return View{TestID: "box", Children: []Node{Presence{When: open.Get, Then: func(cx *Scope) Node {
			m = NewMotion(cx, nil)
			m.Exit(FadeOut.Spec())
			return View{TestID: "toast", Style: Style{Animated: m.Style()}}
		}}}}
	})
	h.commit()
	open.Set(false)
	b := h.commit()
	if !h.has("toast") {
		t.Fatal("the toast left before its exit")
	}
	for _, it := range b.Items {
		for _, op := range it.Animation() {
			if op.Kind == driver.AnimStart {
				h.tree.Dispatch(driver.Event{Kind: driver.EventAnimation, Count: op.ID, Finished: true})
			}
		}
	}
	h.commit()
	if h.has("toast") {
		t.Fatal("the toast stayed after its exit")
	}
}

func TestPresenceTurnsLeavingBranchAround(t *testing.T) {
	var open *Signal[bool]
	var count *Signal[int]
	var dones []func()
	builds, disposed, cancels, timerFired := 0, 0, 0, 0
	var cardID NodeID
	h := newHost(t, Size{Width: 200, Height: 200}, func(cx *Scope) Node {
		open = NewSignal(cx, true)
		return View{TestID: "box", Children: []Node{Presence{When: open.Get,
			Then: func(cx *Scope) Node {
				builds++
				count = NewSignal(cx, 42)
				cx.Cleanup(func() { disposed++ })
				cx.OnExitWith(func(done func()) func() {
					dones = append(dones, done)
					cx.AfterFunc(100*time.Millisecond, func() { timerFired++ })
					return func() {
						cancels++
						if !Untracked(cx, cx.Present) {
							t.Errorf("cancel ran while Present() was false")
						}
					}
				})
				return View{TestID: "card", Style: Style{Height: Pt(50)}, Children: []Node{
					Text{ContentFunc: func() string {
						if cx.Present() {
							return "open"
						}
						return "leaving"
					}},
				}}
			},
		}}}
	})
	h.commit()
	cardID = h.find("card").id
	count.Set(99)

	// First close: branch leaves, Present turns false.
	open.Set(false)
	h.commit()
	if builds != 1 || disposed != 0 || len(dones) != 1 || cancels != 0 {
		t.Fatalf("after first close: builds=%d disposed=%d dones=%d cancels=%d", builds, disposed, len(dones), cancels)
	}
	if got := h.find("card").sent.children[0].text.content; got != "leaving" {
		t.Fatalf("text while leaving = %q, want leaving", got)
	}

	// Reopen before exit ends: same branch comes back with its state.
	open.Set(true)
	h.commit()
	if builds != 1 || disposed != 0 || cancels != 1 {
		t.Fatalf("after reopen: builds=%d disposed=%d cancels=%d, want 1/0/1", builds, disposed, cancels)
	}
	if h.find("card").id != cardID || count.GetUntracked() != 99 {
		t.Fatalf("branch state lost: id=%d (want %d), count=%d (want 99)", h.find("card").id, cardID, count.GetUntracked())
	}
	if len(h.find("box").sent.children) != 1 {
		t.Fatalf("box children = %d, want 1", len(h.find("box").sent.children))
	}
	if got := h.find("card").sent.children[0].text.content; got != "open" {
		t.Fatalf("text after reopen = %q, want open", got)
	}

	// Timer started inside the cancelled OnExit must have been cancelled.
	h.clock.Advance(200 * time.Millisecond)
	h.drain()
	if timerFired != 0 {
		t.Fatalf("cancelled exit timer fired %d times", timerFired)
	}

	// Late done from the first exit has no effect.
	dones[0]()
	h.commit()
	if !h.has("card") || disposed != 0 {
		t.Fatal("stale done disposed the returned branch")
	}

	// Second close plays the exit again; stale done still does nothing.
	open.Set(false)
	h.commit()
	if len(dones) != 2 {
		t.Fatalf("second close started %d exits total, want 2", len(dones))
	}
	dones[0]()
	h.commit()
	if !h.has("card") {
		t.Fatal("first exit's stale done removed the branch during second close")
	}

	// Second exit's done finishes and disposes the branch without calling cancel.
	dones[1]()
	h.commit()
	if h.has("card") || disposed != 1 || cancels != 1 {
		t.Fatalf("after second done: has=%v disposed=%d cancels=%d, want false/1/1", h.has("card"), disposed, cancels)
	}
}

func TestPresenceLeavingBranchIsInert(t *testing.T) {
	var open *Signal[bool]
	var done func()
	var cardRef, fieldRef Ref
	presses, childPresses, keyHits, cancels, outsides := 0, 0, 0, 0, 0
	h := newHost(t, Size{Width: 300, Height: 300}, func(cx *Scope) Node {
		open = NewSignal(cx, true)
		return View{Style: Style{Width: Pt(300), Height: Pt(300)}, Children: []Node{
			View{TestID: "outside", Style: Style{Height: Pt(40)}, OnPress: func(PressEvent) {}},
			Presence{When: open.Get, Then: func(cx *Scope) Node {
				cx.OnExit(func(d func()) { done = d })
				cx.OnKey("k", func() { keyHits++ })
				return View{
					TestID:  "card",
					Ref:     &cardRef,
					Role:    RoleButton,
					Label:   "Card",
					Style:   Style{Height: Pt(100)},
					OnPress: func(PressEvent) { presses++ },
					Children: []Node{
						View{
							TestID:  "inner-btn",
							Style:   Style{Height: Pt(30), PointerEvents: PointerEventsAuto},
							OnPress: func(PressEvent) { childPresses++ },
						},
						Input{TestID: "field", Ref: &fieldRef, DefaultValue: "hello", Style: Style{Height: Pt(30)}},
						Overlay{
							TestID:         "ov",
							Style:          Style{Width: Pt(80), Height: Pt(40)},
							OnCancel:       func() { cancels++ },
							OnPressOutside: func(Point) { outsides++ },
						},
					},
				}
			}},
		}}
	})
	h.commit()
	card, innerBtn, field, ov := h.find("card"), h.find("inner-btn"), h.find("field"), h.find("ov")

	// Focus the field inside the branch before closing.
	h.tree.Dispatch(driver.Event{Kind: driver.EventFocus, ID: field.id})
	h.commit()
	if h.tree.focus != field {
		t.Fatalf("focus = %v, want field", h.tree.focus)
	}

	// Start leaving: branch becomes inert and blurs the focused field.
	open.Set(false)
	b := h.commit()

	blurred := false
	for _, it := range b.Items {
		if it.Kind == driver.ItemBlur && it.ID == field.id {
			blurred = true
		}
	}
	if !blurred {
		t.Fatal("leaving branch did not emit ItemBlur for focused field")
	}
	// Simulate platform reporting EventBlur back (must pass through inert gate).
	h.tree.Dispatch(driver.Event{Kind: driver.EventBlur, ID: field.id})
	h.commit()
	if h.tree.focus != nil {
		t.Fatalf("focus after EventBlur = %v, want nil", h.tree.focus)
	}

	// PointerEventsNone on top view and hoisted overlay; child PointerEventsAuto cannot escape.
	if card.sentProps().PointerEvents != PointerEventsNone {
		t.Errorf("leaving card PointerEvents = %v, want PointerEventsNone", card.sentProps().PointerEvents)
	}
	if ov.sentProps().PointerEvents != PointerEventsNone {
		t.Errorf("leaving overlay PointerEvents = %v, want PointerEventsNone", ov.sentProps().PointerEvents)
	}
	if innerBtn.sentProps().PointerEvents != PointerEventsAuto {
		t.Errorf("covered inner button PointerEvents = %v, want PointerEventsAuto", innerBtn.sentProps().PointerEvents)
	}

	// Assistive tech and keyboard focus props suppressed across the leaving subtree.
	for _, n := range []*node{card, innerBtn, field} {
		p := n.sentProps()
		if !p.ElementsHidden || p.Accessible != driver.AccessibleNo || p.Role != RoleNone || !p.NoFocus || p.Focusable {
			t.Errorf("leaving %s sentProps = %+v, want hidden/non-focusable", p.TestID, p)
		}
	}

	// Presses, direct dispatches, Focus, SetAccessibilityFocus, MoveFocus, OnKey, and Overlay cancel/outside are all suppressed.
	h.tree.PressAt(driver.Event{Page: Point{X: 10, Y: 55}})
	h.tree.Dispatch(driver.Event{Kind: driver.EventPress, ID: card.id})
	h.tree.Dispatch(driver.Event{Kind: driver.EventPress, ID: innerBtn.id})
	h.tree.Dispatch(driver.Event{Kind: driver.EventPressOutside, ID: ov.id, Point: Point{X: 250, Y: 250}})
	h.tree.Dispatch(driver.Event{Kind: driver.EventBack, ID: h.tree.view.id})
	if id, _ := driver.FindKey(h.tree.keymap(), []string{"k"}, 0, false); id != 0 {
		t.Errorf("leaving branch key binding remained active in keymap (id=%d)", id)
	}
	cardRef.Focus()
	fieldRef.Focus()
	fieldRef.SetAccessibilityFocus()
	for _, it := range h.commit().Items {
		if it.Kind == driver.ItemFocus || it.Kind == driver.ItemAccessibilityFocus {
			t.Errorf("inert branch accepted focus command: %+v", it)
		}
	}
	for _, s := range h.tree.focusStops() {
		if s.n == card || s.n == innerBtn || s.n == field {
			t.Errorf("inert node %s appeared in focusStops", s.n.props.TestID)
		}
	}
	if presses != 0 || childPresses != 0 || keyHits != 0 || cancels != 0 || outsides != 0 {
		t.Fatalf("leaving branch handled input: presses=%d child=%d keys=%d cancels=%d outsides=%d",
			presses, childPresses, keyHits, cancels, outsides)
	}

	// Reopen before done: everything becomes interactive, focusable and accessible again.
	open.Set(true)
	h.commit()
	if card.sentProps().PointerEvents != PointerEventsAuto {
		t.Errorf("returned card PointerEvents = %v, want PointerEventsAuto", card.sentProps().PointerEvents)
	}
	if ov.sentProps().PointerEvents != PointerEventsAuto {
		t.Errorf("returned overlay PointerEvents = %v, want PointerEventsAuto", ov.sentProps().PointerEvents)
	}
	if p := card.sentProps(); p.ElementsHidden || p.Accessible == driver.AccessibleNo || p.Role != RoleButton || p.NoFocus {
		t.Errorf("returned card sentProps = %+v, want restored button", p)
	}
	if p := field.sentProps(); p.ElementsHidden || p.NoFocus {
		t.Errorf("returned field sentProps = %+v, want restored input", p)
	}
	h.tree.Dispatch(driver.Event{Kind: driver.EventPress, ID: card.id})
	h.tree.Dispatch(driver.Event{Kind: driver.EventPress, ID: innerBtn.id})
	if id, _ := driver.FindKey(h.tree.keymap(), []string{"k"}, 0, false); id != 0 {
		h.tree.Dispatch(driver.Event{Kind: driver.EventKey, Count: id})
	} else {
		t.Error("returned branch key binding not restored in keymap")
	}
	fieldRef.Focus()
	focused := false
	for _, it := range h.commit().Items {
		if it.Kind == driver.ItemFocus && it.ID == field.id {
			focused = true
		}
	}
	if !focused {
		t.Error("returned field did not accept Ref.Focus")
	}
	if presses != 1 || childPresses != 1 || keyHits != 1 {
		t.Fatalf("returned branch counts: presses=%d child=%d keys=%d, want 1/1/1", presses, childPresses, keyHits)
	}
	_ = done
}

func TestPresenceNestedInertRestoresIndependently(t *testing.T) {
	var outerOpen, innerOpen *Signal[bool]
	var outerDone, innerDone func()
	h := newHost(t, Size{Width: 200, Height: 200}, func(cx *Scope) Node {
		outerOpen = NewSignal(cx, true)
		innerOpen = NewSignal(cx, true)
		return View{Children: []Node{
			Presence{When: outerOpen.Get, Then: func(cx *Scope) Node {
				cx.OnExit(func(d func()) { outerDone = d })
				return View{TestID: "outer", Children: []Node{
					View{TestID: "outer-btn", OnPress: func(PressEvent) {}},
					Presence{When: innerOpen.Get, Then: func(cx *Scope) Node {
						cx.OnExit(func(d func()) { innerDone = d })
						return View{TestID: "inner-btn", OnPress: func(PressEvent) {}}
					}},
				}}
			}},
		}}
	})
	h.commit()
	outerBtn, innerBtn := h.find("outer-btn"), h.find("inner-btn")

	// Inner leaves first, then outer leaves, then outer returns while inner is still leaving.
	innerOpen.Set(false)
	h.commit()
	outerOpen.Set(false)
	h.commit()
	outerOpen.Set(true)
	h.commit()

	if outerBtn.sentProps().NoFocus || outerBtn.sentProps().ElementsHidden {
		t.Errorf("outer button stayed inert after outer returned: %+v", outerBtn.sentProps())
	}
	if !innerBtn.sentProps().NoFocus || !innerBtn.sentProps().ElementsHidden || innerBtn.sentProps().PointerEvents != PointerEventsNone {
		t.Errorf("inner leaving button lost inertness when outer returned: %+v", innerBtn.sentProps())
	}
	innerOpen.Set(true)
	h.commit()
	if innerBtn.sentProps().NoFocus || innerBtn.sentProps().ElementsHidden || innerBtn.sentProps().PointerEvents != PointerEventsAuto {
		t.Errorf("inner button stayed inert after inner returned: %+v", innerBtn.sentProps())
	}
	_, _ = outerDone, innerDone
}

func TestPresenceOfTurnsLeavingKeyAroundAndKeepsRules(t *testing.T) {
	t.Run("MaxLeaving rescues returning key without evicting it", func(t *testing.T) {
		var selected *Signal[string]
		built := []string{}
		exits := map[string]func(){}
		cancels := map[string]int{}
		h := newHost(t, Size{Width: 100, Height: 200}, func(cx *Scope) Node {
			selected = NewSignal(cx, "a")
			return View{TestID: "box", Children: []Node{PresenceOf[string]{Key: selected.Get, MaxLeaving: 1, Content: func(cx *Scope, key string) Node {
				built = append(built, key)
				cx.OnExitWith(func(done func()) func() {
					exits[key] = done
					return func() { cancels[key]++ }
				})
				return Text{Content: key}
			}}}}
		})
		h.commit()
		box := h.find("box")

		// a -> b: a leaves, b builds.
		selected.Set("b")
		h.commit()
		// b -> a while a is still leaving with MaxLeaving=1: a is rescued in place, b starts leaving.
		selected.Set("a")
		h.commit()
		if !slices.Equal(built, []string{"a", "b"}) || cancels["a"] != 1 {
			t.Fatalf("built=%v cancels=%v, want [a b] and cancels[a]=1", built, cancels)
		}
		if len(box.sent.children) != 2 {
			t.Fatalf("branches = %d, want leaving b and returned a", len(box.sent.children))
		}
		// Late done for a has no effect.
		exits["a"]()
		h.commit()
		if len(box.sent.children) != 2 {
			t.Fatalf("stale done for a removed a: branches=%d", len(box.sent.children))
		}
		// a -> c with MaxLeaving=1: b is evicted (other key), a leaves, c builds.
		selected.Set("c")
		h.commit()
		if !slices.Equal(built, []string{"a", "b", "c"}) || len(box.sent.children) != 2 {
			t.Fatalf("after switching to c: built=%v branches=%d", built, len(box.sent.children))
		}
		exits["a"]()
		h.commit()
		if len(box.sent.children) != 1 || box.sent.children[0].text.content != "c" {
			t.Fatalf("after a finishes leaving: branches=%d", len(box.sent.children))
		}
	})

	t.Run("Wait rescues returning key and still waits for other keys", func(t *testing.T) {
		var selected *Signal[string]
		built := []string{}
		exits := map[string]func(){}
		h := newHost(t, Size{Width: 100, Height: 200}, func(cx *Scope) Node {
			selected = NewSignal(cx, "a")
			return View{TestID: "box", Children: []Node{PresenceOf[string]{Key: selected.Get, Wait: true, Content: func(cx *Scope, key string) Node {
				built = append(built, key)
				cx.OnExit(func(done func()) { exits[key] = done })
				return Text{Content: key}
			}}}}
		})
		h.commit()
		box := h.find("box")

		selected.Set("b")
		h.commit()
		// Returning to "a" rescues it without building "b".
		selected.Set("a")
		h.commit()
		if !slices.Equal(built, []string{"a"}) || len(box.sent.children) != 1 {
			t.Fatalf("returning to a with Wait: built=%v branches=%d", built, len(box.sent.children))
		}
		// Switching to "b" then "c" waits for "a" and builds "c" once "a" finishes.
		selected.Set("b")
		h.commit()
		selected.Set("c")
		h.commit()
		if !slices.Equal(built, []string{"a"}) {
			t.Fatalf("Wait built before a finished: %v", built)
		}
		exits["a"]()
		h.commit()
		if !slices.Equal(built, []string{"a", "c"}) || len(box.sent.children) != 1 || box.sent.children[0].text.content != "c" {
			t.Fatalf("after a left: built=%v branches=%d", built, len(box.sent.children))
		}
	})
}

func TestMotionExitTurnsAroundFromCurrentValue(t *testing.T) {
	var open *Signal[bool]
	var m *Motion
	h := newHost(t, Size{Width: 100, Height: 200}, func(cx *Scope) Node {
		open = NewSignal(cx, true)
		return View{TestID: "box", Children: []Node{Presence{When: open.Get, Then: func(cx *Scope) Node {
			m = NewMotion(cx, nil)
			m.Exit(FadeOutDown.Spec())
			return View{TestID: "toast", Style: Style{Animated: m.Style()}}
		}}}}
	})
	h.commit()

	// Close starts exit animation.
	open.Set(false)
	b1 := h.commit()
	var exit1ID uint32
	for _, it := range b1.Items {
		for _, op := range it.Animation() {
			if op.Kind == driver.AnimStart {
				exit1ID = op.ID
				// Exit animation moves directly from current value (no 0ms jump to start).
				for _, step := range op.Animation.Steps {
					if step.Kind == driver.AnimationSequence && len(step.Steps) > 0 && step.Steps[0].Timing.Duration == 0 {
						t.Errorf("exit animation unexpectedly jumped to start stop: %+v", step)
					}
				}
			}
		}
	}
	if exit1ID == 0 {
		t.Fatal("close did not start exit animation")
	}

	// Reopen before exit completes: stops exit1 and starts return Timing to rest (Opacity=1, TranslateY=0).
	open.Set(true)
	b2 := h.commit()
	stopped1, startedReturn := false, false
	for _, it := range b2.Items {
		for _, op := range it.Animation() {
			if op.Kind == driver.AnimStop && op.ID == exit1ID {
				stopped1 = true
			}
			if op.Kind == driver.AnimStart {
				startedReturn = true
				if op.Animation.Kind != driver.AnimationParallel || len(op.Animation.Steps) != 2 {
					t.Fatalf("return animation = %+v, want Parallel of 2 tracks", op.Animation)
				}
				if op.Animation.Steps[0].To != 1 || op.Animation.Steps[1].To != 0 {
					t.Errorf("return targets = (%v, %v), want (1, 0)", op.Animation.Steps[0].To, op.Animation.Steps[1].To)
				}
			}
		}
	}
	if !stopped1 || !startedReturn {
		t.Fatalf("reopen: stopped1=%v startedReturn=%v, want true/true", stopped1, startedReturn)
	}

	// Late EventAnimation for exit1 must not remove the toast.
	h.tree.Dispatch(driver.Event{Kind: driver.EventAnimation, Count: exit1ID, Finished: true})
	h.commit()
	if !h.has("toast") {
		t.Fatal("late animation event removed returned toast")
	}

	// Second close plays exit again and finishing it removes the toast.
	open.Set(false)
	b3 := h.commit()
	var exit2ID uint32
	for _, it := range b3.Items {
		for _, op := range it.Animation() {
			if op.Kind == driver.AnimStart {
				exit2ID = op.ID
			}
		}
	}
	if exit2ID == 0 || exit2ID == exit1ID {
		t.Fatalf("second close exit ID = %d (first=%d)", exit2ID, exit1ID)
	}
	h.tree.Dispatch(driver.Event{Kind: driver.EventAnimation, Count: exit2ID, Finished: true})
	h.commit()
	if h.has("toast") {
		t.Fatal("toast stayed after second exit finished")
	}
}
