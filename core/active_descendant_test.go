package core

import (
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestActiveDescendantAndControlsOnViewAndInput(t *testing.T) {
	optA, optB, listRef, statusRef := new(Ref), new(Ref), new(Ref), new(Ref)
	var active *Signal[*Ref]
	var controls *Signal[[]*Ref]
	h := newHost(t, Size{Width: 300, Height: 300}, func(cx *Scope) Node {
		active = NewSignal(cx, optA)
		controls = NewSignalFunc(cx, []*Ref{listRef, statusRef}, slices.Equal)
		return View{Children: []Node{
			Input{
				TestID:               "search",
				Role:                 RoleCombobox,
				ActiveDescendantFunc: active.Get,
				ControlsFunc:         controls.Get,
			},
			View{
				TestID:           "trigger",
				Role:             RoleCombobox,
				ActiveDescendant: optB,
				Controls:         []*Ref{listRef},
			},
			View{TestID: "listbox", Ref: listRef, Role: RoleListbox, Children: []Node{
				View{TestID: "opt-a", Ref: optA, Role: RoleOption, Label: "Alpha"},
				View{TestID: "opt-b", Ref: optB, Role: RoleOption, Label: "Beta"},
			}},
			Text{TestID: "status", Ref: statusRef, Content: "2 results"},
		}}
	})
	h.commit()
	search := h.find("search")
	trigger := h.find("trigger")
	if p := search.sent.props; p.ActiveDescendant != optA.n.id || !slices.Equal(p.ControlsList(), []NodeID{listRef.n.id, statusRef.n.id}) {
		t.Fatalf("search props = %+v, want active=%d controls=[%d %d]", p, optA.n.id, listRef.n.id, statusRef.n.id)
	}
	if p := trigger.sent.props; p.ActiveDescendant != optB.n.id || !slices.Equal(p.ControlsList(), []NodeID{listRef.n.id}) {
		t.Fatalf("trigger props = %+v, want active=%d controls=[%d]", p, optB.n.id, listRef.n.id)
	}

	// Updating active descendant emits no focus or blur command and settles cleanly.
	active.Set(optB)
	b := h.commit()
	if command(b, driver.ItemFocus) != nil || command(b, driver.ItemBlur) != nil {
		t.Fatalf("active-descendant change emitted focus command: %+v", b.Items)
	}
	if got := search.sent.props.ActiveDescendant; got != optB.n.id {
		t.Fatalf("updated ActiveDescendant = %d, want %d", got, optB.n.id)
	}
	if len(h.commit().Items) != 0 {
		t.Fatal("unchanged active-descendant did not settle")
	}

	// Clearing both reactive props clears driver IDs cleanly.
	active.Set(nil)
	controls.Set(nil)
	h.commit()
	if p := search.sent.props; p.ActiveDescendant != 0 || p.Controls != nil {
		t.Fatalf("cleared search props = %+v, want active=0 controls=nil", p)
	}
}

func TestActiveDescendantAndControlsViaElementSet(t *testing.T) {
	optA, optB, popup := new(Ref), new(Ref), new(Ref)
	var root, viewEl, inputEl *Element
	h := newHost(t, Size{Width: 300, Height: 300}, func(cx *Scope) Node {
		root = NewElement(cx, View{})
		viewEl = NewElement(cx, View{TestID: "view", ActiveDescendant: optA, Controls: []*Ref{popup}})
		inputEl = NewElement(cx, Input{TestID: "input", ActiveDescendant: optA, Controls: []*Ref{popup}})
		root.Insert(viewEl, nil)
		root.Insert(inputEl, nil)
		root.Insert(NewElement(cx, View{Ref: popup, Role: RoleListbox}), nil)
		root.Insert(NewElement(cx, View{Ref: optA, Role: RoleOption}), nil)
		root.Insert(NewElement(cx, View{Ref: optB, Role: RoleOption}), nil)
		return root
	})
	h.commit()
	if viewEl.n.sent.props.ActiveDescendant != optA.n.id || !slices.Equal(viewEl.n.sent.props.ControlsList(), []NodeID{popup.n.id}) {
		t.Fatalf("initial view element props = %+v", viewEl.n.sent.props)
	}
	if inputEl.n.sent.props.ActiveDescendant != optA.n.id || !slices.Equal(inputEl.n.sent.props.ControlsList(), []NodeID{popup.n.id}) {
		t.Fatalf("initial input element props = %+v", inputEl.n.sent.props)
	}

	viewEl.Set(View{TestID: "view", ActiveDescendant: optB})
	inputEl.Set(Input{TestID: "input"})
	h.commit()
	if viewEl.n.sent.props.ActiveDescendant != optB.n.id || viewEl.n.sent.props.Controls != nil {
		t.Fatalf("updated view element props = %+v", viewEl.n.sent.props)
	}
	if inputEl.n.sent.props.ActiveDescendant != 0 || inputEl.n.sent.props.Controls != nil {
		t.Fatalf("cleared input element props = %+v", inputEl.n.sent.props)
	}
}

func TestActiveDescendantLateMountHideAndUnmountWithoutRefocus(t *testing.T) {
	popupRef, optRef := new(Ref), new(Ref)
	var open, hidden, a11yHidden *Signal[bool]
	h := newHost(t, Size{Width: 300, Height: 300}, func(cx *Scope) Node {
		open = NewSignal(cx, false)
		hidden = NewSignal(cx, false)
		a11yHidden = NewSignal(cx, false)
		return View{Children: []Node{
			Input{
				TestID:           "search",
				Role:             RoleCombobox,
				ActiveDescendant: optRef,
				Controls:         []*Ref{popupRef},
			},
			Show{When: open.Get, Then: func(*Scope) Node {
				return View{
					TestID: "popup",
					Ref:    popupRef,
					Role:   RoleListbox,
					StyleFunc: func() Style {
						if hidden.Get() {
							return Style{Display: DisplayNone}
						}
						return Style{}
					},
					AccessibilityElementsHidden: a11yHidden.Get,
					Children: []Node{
						View{TestID: "opt", Ref: optRef, Role: RoleOption, Label: "Late option"},
					},
				}
			}},
		}}
	})
	h.commit()
	search := h.find("search")
	if p := search.sent.props; p.ActiveDescendant != 0 || p.Controls != nil {
		t.Fatalf("before popup opens: props = %+v, want empty refs", p)
	}

	// Late-mounted targets resolve automatically without refocusing the input.
	open.Set(true)
	b := h.commit()
	if command(b, driver.ItemFocus) != nil || command(b, driver.ItemBlur) != nil {
		t.Fatalf("late mount emitted unexpected focus command: %+v", b.Items)
	}
	firstOptID, firstPopupID := optRef.n.id, popupRef.n.id
	if p := search.sent.props; p.ActiveDescendant != firstOptID || !slices.Equal(p.ControlsList(), []NodeID{firstPopupID}) {
		t.Fatalf("after late mount: props = %+v, want active=%d controls=[%d]", p, firstOptID, firstPopupID)
	}

	// Hiding via DisplayNone clears both references immediately.
	hidden.Set(true)
	h.commit()
	if p := search.sent.props; p.ActiveDescendant != 0 || p.Controls != nil {
		t.Fatalf("while DisplayNone: props = %+v, want cleared", p)
	}
	hidden.Set(false)
	h.commit()
	if p := search.sent.props; p.ActiveDescendant != firstOptID || !slices.Equal(p.ControlsList(), []NodeID{firstPopupID}) {
		t.Fatalf("after unhiding: props = %+v, want restored", p)
	}

	// Hiding from assistive technology clears both references.
	a11yHidden.Set(true)
	h.commit()
	if p := search.sent.props; p.ActiveDescendant != 0 || p.Controls != nil {
		t.Fatalf("while AccessibilityElementsHidden: props = %+v, want cleared", p)
	}
	a11yHidden.Set(false)
	h.commit()

	// Closing/unmounting clears references and never retains dead IDs.
	open.Set(false)
	h.commit()
	if p := search.sent.props; p.ActiveDescendant != 0 || p.Controls != nil {
		t.Fatalf("after unmount: props = %+v, want cleared", p)
	}

	// Remounting binds to the fresh node IDs without refocus.
	open.Set(true)
	b = h.commit()
	if command(b, driver.ItemFocus) != nil || command(b, driver.ItemBlur) != nil {
		t.Fatalf("remount emitted unexpected focus command: %+v", b.Items)
	}
	if p := search.sent.props; p.ActiveDescendant != optRef.n.id || optRef.n.id == firstOptID || !slices.Equal(p.ControlsList(), []NodeID{popupRef.n.id}) {
		t.Fatalf("after remount: props = %+v, want new active=%d (was %d) controls=[%d]", p, optRef.n.id, firstOptID, popupRef.n.id)
	}
}

func TestControlsOrderDeduplicationBoundariesAndClose(t *testing.T) {
	selfRef, a, b, late, foreign, confinedRef := new(Ref), new(Ref), new(Ref), new(Ref), new(Ref), new(Ref)
	other := newHost(t, Size{Width: 100, Height: 100}, func(*Scope) Node {
		return View{Ref: foreign, Role: RoleListbox}
	})
	other.commit()

	var showLate, showAll *Signal[bool]
	h := newHost(t, Size{Width: 300, Height: 300}, func(cx *Scope) Node {
		showLate = NewSignal(cx, false)
		showAll = NewSignal(cx, true)
		return View{Children: []Node{
			Input{
				TestID:           "search",
				Ref:              selfRef,
				ActiveDescendant: foreign,
				Controls:         []*Ref{b, nil, late, b, a, selfRef, foreign, confinedRef, a},
			},
			Show{When: showAll.Get, Then: func(*Scope) Node {
				return View{Children: []Node{
					View{TestID: "a", Ref: a, Role: RoleListbox},
					View{TestID: "b", Ref: b, Role: RoleListbox},
					Show{When: showLate.Get, Then: func(*Scope) Node {
						return View{TestID: "late", Ref: late, Role: RoleRegion}
					}},
				}}
			}},
			Func(func(cx *Scope) Node {
				cx.Confine()
				return View{TestID: "confined", Ref: confinedRef, Role: RoleListbox, ActiveDescendant: a, Controls: []*Ref{a}}
			}),
		}}
	})
	h.commit()
	search := h.find("search")
	if search.sent.props.ActiveDescendant != 0 {
		t.Fatalf("cross-surface ActiveDescendant survived: %d", search.sent.props.ActiveDescendant)
	}
	if got, want := search.sent.props.ControlsList(), []NodeID{b.n.id, a.n.id}; !slices.Equal(got, want) {
		t.Fatalf("Controls = %v, want %v", got, want)
	}
	if confined := h.find("confined"); confined.sent.props.ActiveDescendant != 0 || confined.sent.props.Controls != nil {
		t.Fatalf("confinement boundary breached: %+v", confined.sent.props)
	}

	// Late target appears in its declared position between b and a.
	showLate.Set(true)
	h.commit()
	if got, want := search.sent.props.ControlsList(), []NodeID{b.n.id, late.n.id, a.n.id}; !slices.Equal(got, want) {
		t.Fatalf("Controls after late mount = %v, want %v", got, want)
	}

	// Closing the popup clears all controlled targets.
	showAll.Set(false)
	h.commit()
	if search.sent.props.Controls != nil {
		t.Fatalf("Controls after popup close = %v, want nil", search.sent.props.ControlsList())
	}
}

func TestActiveDescendantClearsOnListRowRecycleAndFollowsKeyedShift(t *testing.T) {
	listRef := new(Ref)
	var items *Signal[[]string]
	var activeRef *Signal[*Ref]
	var row0Ref *Ref
	var cellRefs []*Ref
	h := newHost(t, Size{Width: 200, Height: 120}, func(cx *Scope) Node {
		init := make([]string, 40)
		for i := range init {
			init[i] = string(rune('A' + i%26))
		}
		items = NewSignalFunc(cx, init, slices.Equal)
		activeRef = NewSignal[*Ref](cx, nil)
		return View{Style: Style{Width: Pt(200), Height: Pt(120)}, Children: []Node{
			Input{
				TestID:               "search",
				Role:                 RoleCombobox,
				Style:                Style{Height: Pt(30)},
				ActiveDescendantFunc: activeRef.Get,
				Controls:             []*Ref{listRef},
			},
			List{
				Ref:           listRef,
				Style:         Style{Height: Pt(90)},
				Count:         func() int { return len(items.Get()) },
				Key:           func(i int) any { return items.GetUntracked()[i] },
				EstimatedSize: 30,
				Row: func(cx *Scope, r ListRow) Node {
					ref := new(Ref)
					cellRefs = append(cellRefs, ref)
					if r.Index() == 0 && row0Ref == nil {
						row0Ref = ref
					}
					return View{
						Ref:   ref,
						Role:  RoleOption,
						Style: Style{Height: Pt(30)},
						LabelFunc: func() string {
							list := items.Get()
							if i := r.Index(); i < len(list) {
								return list[i]
							}
							return ""
						},
					}
				},
			},
		}}
	})
	h.commit()
	if row0Ref == nil || row0Ref.n == nil {
		t.Fatal("row 0 did not mount")
	}
	search := h.find("search")
	activeRef.Set(row0Ref)
	h.commit()
	origID := row0Ref.n.id
	if search.sent.props.ActiveDescendant != origID {
		t.Fatalf("initial active descendant = %d, want %d", search.sent.props.ActiveDescendant, origID)
	}

	// Inserting an item ahead of row 0 shifts its keyed cell in place without recycling; ActiveDescendant stays bound.
	shifted := append([]string{"NEW"}, items.GetUntracked()...)
	items.Set(shifted)
	h.commit()
	if search.sent.props.ActiveDescendant != origID {
		t.Fatalf("keyed shift cleared ActiveDescendant = %d, want %d", search.sent.props.ActiveDescendant, origID)
	}

	// Scroll far enough so row 0 leaves the viewport and its cell is recycled for a later row.
	// Note that activeRef still holds row0Ref without being updated by the app.
	h.tree.Dispatch(driver.Event{Kind: driver.EventScroll, ID: listRef.n.id, Point: Point{Y: 900}})
	h.commit()
	h.commit()
	if search.sent.props.ActiveDescendant != 0 {
		t.Fatalf("recycled list cell leaked stale ActiveDescendant = %d (orig %d), want 0", search.sent.props.ActiveDescendant, origID)
	}

	// Explicitly binding ActiveDescendant to a currently visible recycled cell resolves cleanly.
	var visibleCell *Ref
	for _, r := range cellRefs {
		if r.n != nil && !r.n.deleted && labelVisible(r.n) {
			visibleCell = r
			break
		}
	}
	if visibleCell == nil {
		t.Fatal("expected a visible recycled cell after scrolling")
	}
	// Reset via nil then bind so Signal.Set notifies even if visibleCell == row0Ref.
	activeRef.Set(nil)
	h.commit()
	activeRef.Set(visibleCell)
	h.commit()
	if search.sent.props.ActiveDescendant != visibleCell.n.id {
		t.Fatalf("freshly bound recycled cell ActiveDescendant = %d, want %d", search.sent.props.ActiveDescendant, visibleCell.n.id)
	}
}

func TestActiveDescendantDoesNotResurrectRecycledCellOnReevaluation(t *testing.T) {
	listRef := new(Ref)
	var showList *Signal[bool]
	var tick *Signal[int]
	var activeRef *Signal[*Ref]
	var row0Ref *Ref
	h := newHost(t, Size{Width: 200, Height: 120}, func(cx *Scope) Node {
		showList = NewSignal(cx, true)
		tick = NewSignal(cx, 0)
		activeRef = NewSignal[*Ref](cx, nil)
		return View{Style: Style{Width: Pt(200), Height: Pt(120)}, Children: []Node{
			Input{
				TestID: "search",
				Role:   RoleCombobox,
				Style:  Style{Height: Pt(30)},
				ActiveDescendantFunc: func() *Ref {
					_ = tick.Get()
					return activeRef.Get()
				},
			},
			Show{When: showList.Get, Then: func(*Scope) Node {
				return List{
					Ref:           listRef,
					Style:         Style{Height: Pt(90)},
					Count:         func() int { return 40 },
					EstimatedSize: 30,
					Row: func(cx *Scope, r ListRow) Node {
						ref := new(Ref)
						if r.Index() == 0 && row0Ref == nil {
							row0Ref = ref
						}
						return View{Ref: ref, Role: RoleOption, Style: Style{Height: Pt(30)}}
					},
				}
			}},
		}}
	})
	h.commit()
	if row0Ref == nil || row0Ref.n == nil {
		t.Fatal("row 0 did not mount")
	}
	search := h.find("search")
	activeRef.Set(row0Ref)
	h.commit()
	if search.sent.props.ActiveDescendant != row0Ref.n.id {
		t.Fatalf("initial active descendant = %d, want %d", search.sent.props.ActiveDescendant, row0Ref.n.id)
	}

	// Scroll so row 0's cell is spared and recycled to a later row.
	h.tree.Dispatch(driver.Event{Kind: driver.EventScroll, ID: listRef.n.id, Point: Point{Y: 900}})
	h.commit()
	h.commit()
	if search.sent.props.ActiveDescendant != 0 {
		t.Fatalf("recycled cell ActiveDescendant = %d, want 0", search.sent.props.ActiveDescendant)
	}

	// Re-evaluating ActiveDescendantFunc due to an unrelated signal returning the same stale ref
	// must not re-adopt the recycled cell's new generation.
	tick.Set(1)
	h.commit()
	if search.sent.props.ActiveDescendant != 0 {
		t.Fatalf("re-evaluated ActiveDescendantFunc resurrected recycled cell = %d, want 0", search.sent.props.ActiveDescendant)
	}

	// Unmounting the list releases the deleted activeCell pointer.
	showList.Set(false)
	h.commit()
	if search.labels.activeCell != nil || search.labels.activeCellGen != 0 {
		t.Fatalf("unmounted list retained deleted activeCell = %v (gen %d)", search.labels.activeCell, search.labels.activeCellGen)
	}
}

func TestActiveDescendantTwinGuardPanics(t *testing.T) {
	ref := new(Ref)
	checkErr := func(name string, build func(*Scope) Node) {
		t.Helper()
		h := newHost(t, Size{Width: 100, Height: 100}, build)
		h.commit()
		if len(h.errs) == 0 {
			t.Errorf("%s: expected twin error, got none", name)
		}
	}
	checkErr("View ActiveDescendant+Func", func(*Scope) Node {
		return View{ActiveDescendant: ref, ActiveDescendantFunc: func() *Ref { return ref }}
	})
	checkErr("View Controls+Func", func(*Scope) Node {
		return View{Controls: []*Ref{ref}, ControlsFunc: func() []*Ref { return []*Ref{ref} }}
	})
	checkErr("Input ActiveDescendant+Func", func(*Scope) Node {
		return Input{ActiveDescendant: ref, ActiveDescendantFunc: func() *Ref { return ref }}
	})
	checkErr("Input Controls+Func", func(*Scope) Node {
		return Input{Controls: []*Ref{ref}, ControlsFunc: func() []*Ref { return []*Ref{ref} }}
	})
}
