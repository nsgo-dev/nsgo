package core

import (
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestMoveFocusDirectionalGridAndSkipsNonStops(t *testing.T) {
	var root *Scope
	var pressed []string
	var backs int
	h := newHost(t, Size{Width: 300, Height: 300}, func(cx *Scope) Node {
		root = cx
		cx.OnBackPress(func() bool {
			backs++
			return true
		})
		btn := func(id string, dis, noFocus bool) Node {
			return View{
				TestID:   id,
				Style:    Style{Width: Pt(100), Height: Pt(40)},
				Disabled: func() bool { return dis },
				NoFocus:  noFocus,
				OnPress:  func(e PressEvent) { pressed = append(pressed, id) },
			}
		}
		return View{Style: Style{Direction: Column, Gap: 10}, Children: []Node{
			View{Style: Style{Direction: Row, Gap: 10}, Children: []Node{
				btn("a", false, false),
				btn("disabled", true, false),
				btn("b", false, false),
			}},
			View{Style: Style{Direction: Row, Gap: 10}, Children: []Node{
				btn("c", false, false),
				btn("nofocus", false, true),
				btn("d", false, false),
			}},
		}}
	})
	h.root.Env().set(Environment{OS: OSMacOS})
	h.commit()

	focusAndApply := func(dir FocusDirection, wrap bool) NodeID {
		t.Helper()
		if !MoveFocus(root, dir, wrap) {
			return 0
		}
		c := command(h.commit(), driver.ItemFocus)
		if c == nil {
			t.Fatal("MoveFocus moved without emitting ItemFocus")
		}
		h.tree.Dispatch(driver.Event{Kind: driver.EventFocus, ID: c.ID})
		h.commit()
		return c.ID
	}

	a, b, cNode, d := h.find("a").id, h.find("b").id, h.find("c").id, h.find("d").id

	// Initial Down focuses first stop (a).
	if got := focusAndApply(FocusDirDown, false); got != a {
		t.Fatalf("first Down focused %d, want a (%d)", got, a)
	}
	// Right skips disabled and lands on b.
	if got := focusAndApply(FocusDirRight, false); got != b {
		t.Fatalf("Right from a focused %d, want b (%d)", got, b)
	}
	// Down from b lands on d (right column, second row).
	if got := focusAndApply(FocusDirDown, false); got != d {
		t.Fatalf("Down from b focused %d, want d (%d)", got, d)
	}
	// Left from d skips nofocus and lands on c.
	if got := focusAndApply(FocusDirLeft, false); got != cNode {
		t.Fatalf("Left from d focused %d, want c (%d)", got, cNode)
	}
	// Down from c with wrap=false stays put.
	if got := focusAndApply(FocusDirDown, false); got != 0 {
		t.Fatalf("Down from bottom with wrap=false moved to %d", got)
	}
	// Down from c with wrap=true wraps in Tab order to d.
	if got := focusAndApply(FocusDirDown, true); got != d {
		t.Fatalf("Down from c with wrap=true moved to %d, want d (%d)", got, d)
	}
	// Up from d returns to b.
	if got := focusAndApply(FocusDirUp, false); got != b {
		t.Fatalf("Up from d focused %d, want b (%d)", got, b)
	}

	// ActivateFocused presses b with Keyboard modality.
	if !ActivateFocused(root) {
		t.Fatal("ActivateFocused returned false on focused button")
	}
	if len(pressed) != 1 || pressed[0] != "b" {
		t.Fatalf("pressed = %v, want [b]", pressed)
	}

	// TriggerBack runs OnBackPress.
	TriggerBack(root)
	if backs != 1 {
		t.Fatalf("backs = %d, want 1", backs)
	}
}

func TestMoveFocusOnPhonesUsesNativeFocus(t *testing.T) {
	// Android and iPhones focus pressable views natively (driver.Environment.FocusesViews), so a gamepad move commands ItemFocus there too and the platform's report moves the focus, as on desktops.
	var root *Scope
	var focused, pressed []string
	h := newHost(t, Size{Width: 300, Height: 300}, func(cx *Scope) Node {
		root = cx
		return View{Style: Style{Direction: Column, Gap: 10}, Children: []Node{
			View{
				TestID:  "first",
				Style:   Style{Width: Pt(120), Height: Pt(40)},
				OnFocus: func() { focused = append(focused, "first:in") },
				OnBlur:  func() { focused = append(focused, "first:out") },
				OnPress: func(PressEvent) { pressed = append(pressed, "first") },
			},
			View{
				TestID:  "second",
				Style:   Style{Width: Pt(120), Height: Pt(40)},
				OnFocus: func() { focused = append(focused, "second:in") },
				OnPress: func(PressEvent) { pressed = append(pressed, "second") },
			},
		}}
	})
	h.root.Env().set(Environment{OS: OSAndroid})
	h.commit()

	move := func(want string) {
		t.Helper()
		if !MoveFocus(root, FocusDirDown, false) {
			t.Fatalf("MoveFocus to %s failed", want)
		}
		c := command(h.commit(), driver.ItemFocus)
		if c == nil || c.ID != h.find(want).id {
			t.Fatalf("MoveFocus commanded %+v, want ItemFocus on %s", c, want)
		}
		if f := FocusedRef(root); f != nil && f.n == h.find(want) {
			t.Fatalf("%s took the focus before the platform reported it", want)
		}
		if old := FocusedRef(root); old != nil {
			h.tree.Dispatch(driver.Event{Kind: driver.EventBlur, ID: old.n.id})
		}
		h.tree.Dispatch(driver.Event{Kind: driver.EventFocus, ID: c.ID})
		h.commit()
		if f := FocusedRef(root); f == nil || f.n != h.find(want) {
			t.Fatalf("focused = %v, want %s", f, want)
		}
	}
	move("first")
	move("second")
	if !ActivateFocused(root) {
		t.Fatal("ActivateFocused failed")
	}
	if len(pressed) != 1 || pressed[0] != "second" {
		t.Fatalf("pressed = %v, want [second]", pressed)
	}
	if want := []string{"first:in", "first:out", "second:in"}; !slices.Equal(focused, want) {
		t.Fatalf("focus events = %v, want %v", focused, want)
	}
}

func TestFocusedRefAgreesWithHoldsFocusInSameStep(t *testing.T) {
	var root *Scope
	var panel, a, b Ref
	h := newHost(t, Size{Width: 300, Height: 200}, func(cx *Scope) Node {
		root = cx
		btn := func(id string, ref *Ref) Node {
			return View{
				TestID:  id,
				Ref:     ref,
				Style:   Style{Width: Pt(100), Height: Pt(40)},
				OnPress: func(PressEvent) {},
			}
		}
		return View{Style: Style{Direction: Column, Gap: 8}, Children: []Node{
			View{TestID: "panel", Ref: &panel, FocusScope: true, Style: Style{Direction: Column, Gap: 8}, Children: []Node{
				btn("a", &a),
				btn("b", &b),
			}},
		}}
	})
	h.root.Env().set(Environment{OS: OSMacOS})
	h.commit()

	// Ref.Focus: FocusedRef and HoldsFocus agree immediately before commit.
	a.Focus()
	got := FocusedRef(root)
	if got == nil || got.n != a.n || !a.HoldsFocus() || !panel.HoldsFocus() || b.HoldsFocus() {
		t.Fatalf("after a.Focus() before commit: FocusedRef=%v a.HoldsFocus=%v panel.HoldsFocus=%v b.HoldsFocus=%v",
			got, a.HoldsFocus(), panel.HoldsFocus(), b.HoldsFocus())
	}

	// MoveFocus in the same step sees pending focus on a and moves to b.
	if !MoveFocus(root, FocusDirNext, true) {
		t.Fatal("MoveFocus in same step after a.Focus() returned false")
	}
	got = FocusedRef(root)
	if got == nil || got.n != b.n || !b.HoldsFocus() || !panel.HoldsFocus() || a.HoldsFocus() {
		t.Fatalf("after same-step MoveFocus: FocusedRef=%v a.HoldsFocus=%v b.HoldsFocus=%v",
			got, a.HoldsFocus(), b.HoldsFocus())
	}

	// Same-step Blur on b clears both FocusedRef and HoldsFocus.
	b.Blur()
	if got := FocusedRef(root); got != nil || b.HoldsFocus() || panel.HoldsFocus() {
		t.Fatalf("after same-step b.Blur(): FocusedRef=%v b.HoldsFocus=%v panel.HoldsFocus=%v",
			got, b.HoldsFocus(), panel.HoldsFocus())
	}

	// Commit focus on a via platform event, then test Focus(b) + Blur(b) in one step.
	a.Focus()
	h.commit()
	h.tree.Dispatch(driver.Event{Kind: driver.EventFocus, ID: a.n.id})
	h.commit()
	b.Focus()
	b.Blur()
	if got := FocusedRef(root); got != nil || a.HoldsFocus() || b.HoldsFocus() {
		t.Fatalf("after Focus(b)+Blur(b) in same step: FocusedRef=%v a=%v b=%v",
			got, a.HoldsFocus(), b.HoldsFocus())
	}
}

func TestMoveFocusConfinesToFocusScopeAndNestedScopes(t *testing.T) {
	var root *Scope
	var hud, o1, i1, i2, o2, footer Ref
	h := newHost(t, Size{Width: 400, Height: 400}, func(cx *Scope) Node {
		root = cx
		btn := func(id string, ref *Ref) Node {
			return View{
				TestID:  id,
				Ref:     ref,
				Style:   Style{Width: Pt(120), Height: Pt(36)},
				OnPress: func(PressEvent) {},
			}
		}
		return View{Style: Style{Direction: Column, Gap: 8}, Children: []Node{
			btn("hud", &hud),
			View{TestID: "outer", FocusScope: true, Style: Style{Direction: Column, Gap: 8}, Children: []Node{
				btn("o1", &o1),
				View{TestID: "inner", FocusScope: true, Style: Style{Direction: Column, Gap: 8}, Children: []Node{
					btn("i1", &i1),
					btn("i2", &i2),
				}},
				btn("o2", &o2),
			}},
			btn("footer", &footer),
		}}
	})
	h.root.Env().set(Environment{OS: OSMacOS})
	h.commit()

	setFocus := func(r *Ref) {
		t.Helper()
		h.tree.Dispatch(driver.Event{Kind: driver.EventFocus, ID: r.n.id})
		h.commit()
	}
	move := func(dir FocusDirection, wrap bool) NodeID {
		t.Helper()
		if !MoveFocus(root, dir, wrap) {
			return 0
		}
		c := command(h.commit(), driver.ItemFocus)
		if c == nil {
			t.Fatal("MoveFocus returned true without emitting ItemFocus")
		}
		h.tree.Dispatch(driver.Event{Kind: driver.EventFocus, ID: c.ID})
		h.commit()
		return c.ID
	}

	// Focus inside inner scope: wraps strictly between i1 and i2.
	setFocus(&i1)
	if got := move(FocusDirNext, true); got != i2.n.id {
		t.Fatalf("inner Next from i1 = %d, want i2 (%d)", got, i2.n.id)
	}
	if got := move(FocusDirNext, true); got != i1.n.id {
		t.Fatalf("inner Next wrap from i2 = %d, want i1 (%d)", got, i1.n.id)
	}
	if got := move(FocusDirPrev, true); got != i2.n.id {
		t.Fatalf("inner Prev wrap from i1 = %d, want i2 (%d)", got, i2.n.id)
	}
	if got := move(FocusDirDown, false); got != 0 {
		t.Fatalf("inner Down without wrap from i2 escaped to %d", got)
	}
	if got := move(FocusDirDown, true); got != i1.n.id {
		t.Fatalf("inner Down wrap from i2 = %d, want i1 (%d)", got, i1.n.id)
	}
	if got := move(FocusDirUp, false); got != 0 {
		t.Fatalf("inner Up without wrap from i1 escaped to %d", got)
	}
	if got := move(FocusDirUp, true); got != i2.n.id {
		t.Fatalf("inner Up wrap from i1 = %d, want i2 (%d)", got, i2.n.id)
	}

	// Focus inside outer scope (outside inner): wraps inside outer, never reaches hud or footer.
	setFocus(&o2)
	if got := move(FocusDirNext, true); got != o1.n.id {
		t.Fatalf("outer Next wrap from o2 = %d, want o1 (%d)", got, o1.n.id)
	}
	if got := move(FocusDirPrev, true); got != o2.n.id {
		t.Fatalf("outer Prev wrap from o1 = %d, want o2 (%d)", got, o2.n.id)
	}
	if got := move(FocusDirDown, false); got != 0 {
		t.Fatalf("outer Down without wrap from o2 escaped to %d", got)
	}

	// Focus outside every scope behaves as before across the full tree.
	setFocus(&footer)
	if got := move(FocusDirNext, true); got != hud.n.id {
		t.Fatalf("unscoped Next wrap from footer = %d, want hud (%d)", got, hud.n.id)
	}
	if got := move(FocusDirPrev, true); got != footer.n.id {
		t.Fatalf("unscoped Prev wrap from hud = %d, want footer (%d)", got, footer.n.id)
	}
}

func TestMoveFocusModalPrecedenceAndScopeInsideModal(t *testing.T) {
	var root *Scope
	var showModal *Signal[bool]
	var p1, p2, mOuter, ms1, ms2 Ref
	h := newHost(t, Size{Width: 400, Height: 400}, func(cx *Scope) Node {
		root = cx
		showModal = NewSignal(cx, false)
		btn := func(id string, ref *Ref) Node {
			return View{
				TestID:  id,
				Ref:     ref,
				Style:   Style{Width: Pt(120), Height: Pt(36)},
				OnPress: func(PressEvent) {},
			}
		}
		return View{Style: Style{Direction: Column, Gap: 8}, Children: []Node{
			View{TestID: "outer-panel", FocusScope: true, Style: Style{Direction: Column, Gap: 8}, Children: []Node{
				btn("p1", &p1),
				btn("p2", &p2),
				// Modal logically rendered inside outer-panel must still take precedence over outer-panel.
				Show{
					When: showModal.Get,
					Then: func(*Scope) Node {
						return Modal{
							Children: []Node{
								View{Style: Style{Direction: Column, Gap: 8}, Children: []Node{
									btn("mOuter", &mOuter),
									View{TestID: "modal-scope", FocusScope: true, Style: Style{Direction: Column, Gap: 8}, Children: []Node{
										btn("ms1", &ms1),
										btn("ms2", &ms2),
									}},
								}},
							},
						}
					},
				},
			}},
		}}
	})
	h.root.Env().set(Environment{OS: OSMacOS})
	h.commit()

	move := func(dir FocusDirection, wrap bool) NodeID {
		t.Helper()
		if !MoveFocus(root, dir, wrap) {
			return 0
		}
		c := command(h.commit(), driver.ItemFocus)
		if c == nil {
			t.Fatal("MoveFocus returned true without emitting ItemFocus")
		}
		h.tree.Dispatch(driver.Event{Kind: driver.EventFocus, ID: c.ID})
		h.commit()
		return c.ID
	}

	// Focus p1 in outer-panel, then open modal: modal takes precedence so MoveFocus enters modal.
	h.tree.Dispatch(driver.Event{Kind: driver.EventFocus, ID: p1.n.id})
	h.commit()
	showModal.Set(true)
	h.commit()

	if got := move(FocusDirNext, true); got != mOuter.n.id {
		t.Fatalf("MoveFocus while modal over outer scope = %d, want mOuter (%d)", got, mOuter.n.id)
	}
	// From mOuter (outside modal-scope), Next enters ms1.
	if got := move(FocusDirNext, true); got != ms1.n.id {
		t.Fatalf("MoveFocus from mOuter = %d, want ms1 (%d)", got, ms1.n.id)
	}
	// Inside modal-scope: wraps between ms1 and ms2, never escaping back to mOuter or p1.
	if got := move(FocusDirNext, true); got != ms2.n.id {
		t.Fatalf("MoveFocus inside modal-scope = %d, want ms2 (%d)", got, ms2.n.id)
	}
	if got := move(FocusDirNext, true); got != ms1.n.id {
		t.Fatalf("MoveFocus wrap inside modal-scope = %d, want ms1 (%d)", got, ms1.n.id)
	}
	// Explicit focus back to mOuter stays inside modal (does not escape to p1/p2).
	h.tree.Dispatch(driver.Event{Kind: driver.EventFocus, ID: mOuter.n.id})
	h.commit()
	if got := move(FocusDirPrev, true); got != ms2.n.id {
		t.Fatalf("Prev wrap from mOuter = %d, want ms2 (%d)", got, ms2.n.id)
	}
}

func TestMoveFocusWithin(t *testing.T) {
	var root *Scope
	var showModal *Signal[bool]
	var hidePanel *Signal[bool]
	var hud, panel, a, b, m1 Ref
	h := newHost(t, Size{Width: 400, Height: 400}, func(cx *Scope) Node {
		root = cx
		showModal = NewSignal(cx, false)
		hidePanel = NewSignal(cx, false)
		btn := func(id string, ref *Ref) Node {
			return View{
				TestID:  id,
				Ref:     ref,
				Style:   Style{Width: Pt(120), Height: Pt(36)},
				OnPress: func(PressEvent) {},
			}
		}
		return View{Style: Style{Direction: Column, Gap: 8}, Children: []Node{
			btn("hud", &hud),
			View{
				TestID: "panel",
				Ref:    &panel,
				StyleFunc: func() Style {
					if hidePanel.Get() {
						return Style{Display: DisplayNone}
					}
					return Style{Direction: Column, Gap: 8}
				},
				Children: []Node{
					btn("a", &a),
					btn("b", &b),
				},
			},
			Show{
				When: showModal.Get,
				Then: func(*Scope) Node {
					return Modal{
						Children: []Node{btn("m1", &m1)},
					}
				},
			},
		}}
	})
	h.root.Env().set(Environment{OS: OSMacOS})
	h.commit()

	moveWithin := func(ref *Ref, dir FocusDirection, wrap bool) NodeID {
		t.Helper()
		if !MoveFocusWithin(root, ref, dir, wrap) {
			return 0
		}
		c := command(h.commit(), driver.ItemFocus)
		if c == nil {
			t.Fatal("MoveFocusWithin returned true without emitting ItemFocus")
		}
		h.tree.Dispatch(driver.Event{Kind: driver.EventFocus, ID: c.ID})
		h.commit()
		return c.ID
	}

	// From outside (hud), MoveFocusWithin enters panel at a (Next) or b (Prev).
	h.tree.Dispatch(driver.Event{Kind: driver.EventFocus, ID: hud.n.id})
	h.commit()
	if got := moveWithin(&panel, FocusDirNext, true); got != a.n.id {
		t.Fatalf("MoveFocusWithin from outside (Next) = %d, want a (%d)", got, a.n.id)
	}
	if got := moveWithin(&panel, FocusDirNext, true); got != b.n.id {
		t.Fatalf("MoveFocusWithin Next = %d, want b (%d)", got, b.n.id)
	}
	if got := moveWithin(&panel, FocusDirNext, true); got != a.n.id {
		t.Fatalf("MoveFocusWithin wrap = %d, want a (%d)", got, a.n.id)
	}
	if got := moveWithin(&panel, FocusDirPrev, false); got != 0 {
		t.Fatalf("MoveFocusWithin Prev without wrap moved to %d", got)
	}

	// Hidden panel returns false.
	hidePanel.Set(true)
	h.commit()
	if MoveFocusWithin(root, &panel, FocusDirNext, true) {
		t.Fatal("MoveFocusWithin succeeded on a DisplayNone panel")
	}
	hidePanel.Set(false)
	h.commit()

	// Modal over panel blocks MoveFocusWithin on panel.
	showModal.Set(true)
	h.commit()
	if MoveFocusWithin(root, &panel, FocusDirNext, true) {
		t.Fatal("MoveFocusWithin succeeded on a panel covered by a modal")
	}
}

func TestFocusScopeEdgeCasesDisabledHiddenRemovedAndProgrammaticExit(t *testing.T) {
	var root *Scope
	var disableScope, hideScope, removeItem *Signal[bool]
	var hud, a, b Ref
	h := newHost(t, Size{Width: 300, Height: 300}, func(cx *Scope) Node {
		root = cx
		disableScope = NewSignal(cx, false)
		hideScope = NewSignal(cx, false)
		removeItem = NewSignal(cx, false)
		btn := func(id string, ref *Ref) Node {
			return View{
				TestID:  id,
				Ref:     ref,
				Style:   Style{Width: Pt(120), Height: Pt(36)},
				OnPress: func(PressEvent) {},
			}
		}
		return View{Style: Style{Direction: Column, Gap: 8}, Children: []Node{
			btn("hud", &hud),
			View{
				TestID:     "panel",
				FocusScope: true,
				Disabled:   disableScope.Get,
				StyleFunc: func() Style {
					if hideScope.Get() {
						return Style{Display: DisplayNone}
					}
					return Style{Direction: Column, Gap: 8}
				},
				Children: []Node{
					Show{
						When: func() bool { return !removeItem.Get() },
						Then: func(*Scope) Node { return btn("a", &a) },
					},
					btn("b", &b),
				},
			},
		}}
	})
	h.root.Env().set(Environment{OS: OSMacOS})
	h.commit()

	setFocus := func(r *Ref) {
		t.Helper()
		h.tree.Dispatch(driver.Event{Kind: driver.EventFocus, ID: r.n.id})
		h.commit()
	}

	// Disabling the scope leaves no enabled stops inside it: MoveFocus does not escape to hud.
	setFocus(&a)
	disableScope.Set(true)
	h.commit()
	if MoveFocus(root, FocusDirNext, true) {
		t.Fatal("MoveFocus escaped a disabled FocusScope")
	}
	disableScope.Set(false)
	h.commit()

	// Hiding the scope falls back to the active modal host (root) so navigation reaches hud.
	setFocus(&a)
	hideScope.Set(true)
	h.commit()
	if !MoveFocus(root, FocusDirNext, true) {
		t.Fatal("MoveFocus failed after FocusScope became DisplayNone")
	}
	if c := command(h.commit(), driver.ItemFocus); c == nil || c.ID != hud.n.id {
		t.Fatalf("after hiding FocusScope, ItemFocus = %+v, want hud (%d)", c, hud.n.id)
	}
	hideScope.Set(false)
	h.commit()

	// Unmounting the focused item inside the scope clears focus so navigation falls back cleanly.
	setFocus(&a)
	removeItem.Set(true)
	h.commit()
	if FocusedRef(root) != nil {
		t.Fatal("unmounting focused item did not clear FocusedRef")
	}
	if !MoveFocus(root, FocusDirNext, true) {
		t.Fatal("MoveFocus failed after focused item unmounted")
	}
	if c := command(h.commit(), driver.ItemFocus); c == nil || c.ID != hud.n.id {
		t.Fatalf("after unmounting focused item, ItemFocus = %+v, want hud (%d)", c, hud.n.id)
	}
	removeItem.Set(false)
	h.commit()

	// Explicit Ref.Focus moves freely out of a FocusScope.
	setFocus(&b)
	hud.Focus()
	if f := FocusedRef(root); f == nil || f.n != hud.n {
		t.Fatalf("programmatic hud.Focus() from FocusScope: FocusedRef = %v, want hud", f)
	}
}

// MoveFocus reaches what Tab does while a modal shows: the modal's stops, then those of an overlay the page opened over it, and never the page's.
func TestMoveFocusReachesOverlaysAboveAModal(t *testing.T) {
	var root *Scope
	var modal, over *Signal[bool]
	var page, scope Ref
	btn := func(id string) Node {
		return View{TestID: id, Style: Style{Width: Pt(40), Height: Pt(20)}, OnPress: func(PressEvent) {}}
	}
	h := newHost(t, Size{Width: 300, Height: 300}, func(cx *Scope) Node {
		root = cx
		modal, over = NewSignal(cx, false), NewSignal(cx, false)
		return View{Children: []Node{
			View{Ref: &page, Children: []Node{btn("page")}},
			Show{When: modal.Get, Then: func(*Scope) Node { return Modal{Children: []Node{btn("inside")}} }},
			Show{When: over.Get, Then: func(*Scope) Node {
				return Overlay{Children: []Node{btn("above"), View{Ref: &scope, FocusScope: true, Children: []Node{btn("a"), btn("b")}}}}
			}},
		}}
	})
	h.root.Env().set(Environment{OS: OSMacOS})
	h.commit()
	modal.Set(true)
	h.commit()
	over.Set(true)
	h.commit()
	move := func(want string, moved bool) {
		t.Helper()
		c := command(h.commit(), driver.ItemFocus)
		if !moved || c == nil || c.ID != h.find(want).id {
			t.Fatalf("the focus moved %t with %+v, want to %s", moved, c, want)
		}
		h.tree.Dispatch(driver.Event{Kind: driver.EventFocus, ID: c.ID})
		h.commit()
	}
	for _, want := range []string{"inside", "above", "a", "b", "a"} {
		move(want, MoveFocus(root, FocusDirNext, true))
	}
	h.tree.Dispatch(driver.Event{Kind: driver.EventFocus, ID: h.find("above").id})
	h.commit()
	move("inside", MoveFocus(root, FocusDirPrev, true))
	move("a", MoveFocusWithin(root, &scope, FocusDirNext, true))
	if MoveFocusWithin(root, &page, FocusDirNext, true) {
		t.Error("the focus moved to the page under the modal")
	}
}
