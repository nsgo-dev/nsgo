package core

import (
	"slices"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestLabelForNamesAndActivatesControl(t *testing.T) {
	field, toggle := new(Ref), new(Ref)
	var name *Signal[string]
	var events []PressEvent
	h := newHost(t, Size{Width: 300, Height: 300}, func(cx *Scope) Node {
		name = NewSignal(cx, "Email")
		return View{Children: []Node{
			Text{TestID: "label", ContentFunc: name.Get, LabelFor: field},
			Input{TestID: "field", Ref: field},
			View{TestID: "switch-label", LabelFor: toggle, Children: []Node{Text{Content: "Updates"}}},
			View{TestID: "switch", Ref: toggle, Role: RoleSwitch, OnPress: func(e PressEvent) { events = append(events, e) }},
		}}
	})
	h.commit()
	label, input := h.find("label"), h.find("field")
	if p := input.sent.props; p.Label != "Email" || p.LabelledBy == nil || !slices.Equal(*p.LabelledBy, []NodeID{label.id}) {
		t.Fatalf("field = %+v", p)
	}
	if p := label.sent.props; p.Role != RoleText || !p.NoFocus || !p.LabelPress || p.LabelFor != input.id || !label.sent.events.Has(driver.EventPress) {
		t.Fatalf("label = %+v, events %v", p, label.sent.events)
	}
	h.tree.Dispatch(driver.Event{Kind: driver.EventPress, ID: label.id, Index: -1})
	if c := command(h.commit(), driver.ItemFocus); c == nil || c.ID != input.id {
		t.Fatalf("pressing label did not focus the input: %+v", c)
	}
	h.tree.Dispatch(driver.Event{Kind: driver.EventInputModality, Count: driver.ModalityKeyboard})
	h.tree.Dispatch(driver.Event{Kind: driver.EventPress, ID: h.find("switch-label").id, Index: -1, Point: Point{X: 12, Y: 5}, Modifiers: Modifiers{Shift: true}})
	if c := command(h.commit(), driver.ItemFocus); c == nil || c.ID != toggle.n.id || len(events) != 1 || !events[0].Keyboard || !events[0].Modifiers.Shift || events[0].Position != (Point{}) {
		t.Fatalf("label activation = %+v, focus %+v", events, c)
	}
	name.Set("E-mail address")
	h.commit()
	if got := input.sent.props.Label; got != "E-mail address" {
		t.Fatalf("updated name = %q", got)
	}
}

func TestLabelledByPrecedenceOrderAndVisibleText(t *testing.T) {
	a, b, field := new(Ref), new(Ref), new(Ref)
	var content *Signal[string]
	h := newHost(t, Size{Width: 300, Height: 300}, func(cx *Scope) Node {
		content = NewSignal(cx, "Name")
		return View{Children: []Node{
			Text{Ref: a, SpansFunc: func() []Span {
				return []Span{{Content: content.Get()}, {Content: " secret", Style: Style{Visibility: VisibilityHidden}}}
			}},
			View{Ref: b, Children: []Node{Text{Content: "Required"}}},
			Text{Content: "Implicit", LabelFor: field},
			Input{Ref: field, TestID: "field", Label: "Fallback", LabelledBy: []*Ref{b, nil, b, a}},
		}}
	})
	h.commit()
	p := field.n.sent.props
	if p.Label != "Required Name" || p.LabelledBy == nil || !slices.Equal(*p.LabelledBy, []NodeID{b.n.id, a.n.id}) {
		t.Fatalf("named field = %+v", p)
	}
	content.Set("Nom")
	h.commit()
	if p := field.n.sent.props; p.Label != "Required Nom" {
		t.Fatalf("renamed field = %+v", p)
	}
}

func TestLabelStatesFollowControlAndRestoreOwnProps(t *testing.T) {
	ref := new(Ref)
	var off, bad, show *Signal[bool]
	presses := 0
	h := newHost(t, Size{Width: 300, Height: 300}, func(cx *Scope) Node {
		off, bad, show = NewSignal(cx, false), NewSignal(cx, false), NewSignal(cx, true)
		return View{Children: []Node{
			View{TestID: "label", LabelFor: ref, Class: "disabled:opacity-50 aria-invalid:text-red-500", Children: []Node{Text{Content: "Choice"}}},
			Show{When: show.Get, Then: func(*Scope) Node {
				return View{TestID: "control", Ref: ref, Role: RoleCheckbox, Disabled: off.Get, Invalid: bad.Get, OnPress: func(PressEvent) { presses++ }}
			}},
		}}
	})
	h.commit()
	label := h.find("label")
	off.Set(true)
	bad.Set(true)
	h.commit()
	if p := label.sent.props; !p.Disabled || !p.Invalid || label.style.Opacity != Alpha(.5) || label.style.Color == 0 {
		t.Fatalf("projected label = %+v, style %+v", p, label.style)
	}
	h.tree.Dispatch(driver.Event{Kind: driver.EventPress, ID: label.id, Index: -1})
	if command(h.commit(), driver.ItemFocus) != nil || presses != 0 {
		t.Fatal("disabled label activated control")
	}
	off.Set(false)
	bad.Set(false)
	h.commit()
	if p := label.sent.props; p.Disabled || p.Invalid || label.style.Opacity == Alpha(.5) {
		t.Fatalf("states stuck after reset: %+v", p)
	}
	off.Set(true)
	bad.Set(true)
	h.commit()
	show.Set(false)
	h.commit()
	if p := label.sent.props; p.Disabled || p.Invalid || p.LabelFor != 0 || p.LabelPress || label.sent.events.Has(driver.EventPress) {
		t.Fatalf("states or activation stuck after removal: %+v", p)
	}
	show.Set(true)
	h.commit()
	if p := label.sent.props; !p.Disabled || !p.Invalid || p.LabelFor != ref.n.id {
		t.Fatalf("states lost after remount: %+v", p)
	}
}

func TestLabelAssociationChangesAndDetachedRefs(t *testing.T) {
	a, b := new(Ref), new(Ref)
	var root, label, target *Element
	h := newHost(t, Size{Width: 300, Height: 300}, func(cx *Scope) Node {
		root = NewElement(cx, View{})
		label = NewElement(cx, Text{Content: "First", LabelFor: a})
		target = NewElement(cx, Input{Ref: a, Label: "Own"})
		root.Insert(label, nil)
		root.Insert(target, nil)
		root.Insert(NewElement(cx, Input{Ref: b}), nil)
		return root
	})
	h.commit()
	if a.n.sent.props.Label != "Own" || a.n.sent.props.LabelledBy != nil {
		t.Fatal("implicit label replaced explicit name")
	}
	label.Set(Text{Content: "Second", LabelFor: b})
	h.commit()
	if b.n.sent.props.Label != "Second" || a.n.sent.props.Label != "Own" {
		t.Fatal("changing target did not clear old association")
	}
	root.Remove(label)
	h.commit()
	if p := b.n.sent.props; p.Label != "" || p.LabelledBy != nil {
		t.Fatalf("detached label still names target: %+v", p)
	}
	root.Insert(label, nil)
	h.commit()
	if b.n.sent.props.Label != "Second" {
		t.Fatal("reattached label did not name target")
	}
	label.Set(Text{Content: "Third", LabelFor: a})
	target.Set(Input{Ref: a})
	h.commit()
	if a.n.sent.props.Label != "Third" || b.n.sent.props.Label != "" {
		t.Fatal("updating element props left an old name")
	}
	root.Remove(target)
	h.commit()
	if label.n.sent.props.LabelFor != 0 {
		t.Fatal("detached target remained activatable")
	}
	root.Insert(target, nil)
	h.commit()
	if a.n.sent.props.Label != "Third" {
		t.Fatal("reattached target did not recover name")
	}
}

func TestImplicitLabelsFollowTreeOrder(t *testing.T) {
	field := new(Ref)
	var root, a, b *Element
	h := newHost(t, Size{Width: 300, Height: 300}, func(cx *Scope) Node {
		root = NewElement(cx, View{})
		a = NewElement(cx, Text{Content: "Alpha", LabelFor: field})
		b = NewElement(cx, Text{Content: "Beta", LabelFor: field})
		root.Insert(a, nil)
		root.Insert(b, nil)
		root.Insert(NewElement(cx, Input{Ref: field}), nil)
		return root
	})
	h.commit()
	if field.n.sent.props.Label != "Alpha Beta" {
		t.Fatal(field.n.sent.props.Label)
	}
	root.Insert(b, a)
	h.commit()
	if field.n.sent.props.Label != "Beta Alpha" {
		t.Fatal(field.n.sent.props.Label)
	}
}

func TestLabelCyclesAndCrossTreeRefsAreIgnored(t *testing.T) {
	a, b, foreign := new(Ref), new(Ref), new(Ref)
	other := newHost(t, Size{Width: 100, Height: 100}, func(*Scope) Node { return Text{Ref: foreign, Content: "Other window"} })
	other.commit()
	h := newHost(t, Size{Width: 300, Height: 300}, func(*Scope) Node {
		return View{Children: []Node{
			Text{Ref: a, Content: "Alpha", LabelledBy: []*Ref{b}},
			Text{Ref: b, Content: "Beta", LabelledBy: []*Ref{a}},
			Input{TestID: "field", Label: "Fallback", LabelledBy: []*Ref{foreign, a, a}},
			Text{TestID: "foreign-label", Content: "Leak", LabelFor: foreign},
		}}
	})
	h.commit()
	if a.n.sent.props.LabelledBy != nil || b.n.sent.props.LabelledBy != nil {
		t.Fatal("cyclic native relationships survived")
	}
	if p := h.find("field").sent.props; p.Label != "Alpha" || p.LabelledBy == nil || len(*p.LabelledBy) != 1 {
		t.Fatalf("field = %+v", p)
	}
	if h.find("foreign-label").sent.props.LabelFor != 0 {
		t.Fatal("cross-tree activation survived")
	}
	if len(h.commit().Items) != 0 {
		t.Fatal("cyclic relationships never settled")
	}
}

func TestLabelCannotCrossConfinementOrActivateBelowModal(t *testing.T) {
	outside := new(Ref)
	presses := 0
	h := newHost(t, Size{Width: 300, Height: 300}, func(*Scope) Node {
		return View{Children: []Node{
			View{Ref: outside, OnPress: func(PressEvent) { presses++ }},
			Func(func(cx *Scope) Node {
				cx.Confine()
				return Text{TestID: "confined", Content: "Label", LabelFor: outside, LabelledBy: []*Ref{outside}}
			}),
			Modal{Children: []Node{Text{TestID: "modal-label", Content: "Outside", LabelFor: outside}}},
		}}
	})
	h.commit()
	if p := h.find("confined").sent.props; p.LabelFor != 0 || p.LabelledBy != nil {
		t.Fatalf("confinement bypass: %+v", p)
	}
	h.tree.Dispatch(driver.Event{Kind: driver.EventPress, ID: h.find("modal-label").id, Index: -1})
	if command(h.commit(), driver.ItemFocus) != nil || presses != 0 {
		t.Fatal("modal label activated a covered control")
	}
}

func TestUpdateLabelsDynamicRefsTabPanelsAndDeletedNodes(t *testing.T) {
	t.Run("tab panel naming switches with selected tab and respects explicit LabelFor", func(t *testing.T) {
		panel, tabA, tabB := new(Ref), new(Ref), new(Ref)
		var active *Signal[int]
		var showExplicit *Signal[bool]
		h := newHost(t, Size{Width: 300, Height: 300}, func(cx *Scope) Node {
			active = NewSignal(cx, 0)
			showExplicit = NewSignal(cx, false)
			return View{Children: []Node{
				View{TestID: "tab-a", Ref: tabA, Role: RoleTab, Controls: []*Ref{panel}, Selected: func() bool { return active.Get() == 0 }, Children: []Node{Text{Content: "General"}}},
				View{TestID: "tab-b", Ref: tabB, Role: RoleTab, Controls: []*Ref{panel}, Selected: func() bool { return active.Get() == 1 }, Children: []Node{Text{Content: "Security"}}},
				Show{When: showExplicit.Get, Then: func(*Scope) Node {
					return Text{TestID: "panel-label", Content: "Custom Panel", LabelFor: panel}
				}},
				View{TestID: "panel", Ref: panel, Role: RoleTabPanel},
			}}
		})
		h.commit()
		p := h.find("panel")
		if p.sent.props.Label != "General" || p.sent.props.LabelledBy == nil || !slices.Equal(*p.sent.props.LabelledBy, []NodeID{tabA.n.id}) {
			t.Fatalf("panel initially = %+v", p.sent.props)
		}
		active.Set(1)
		h.commit()
		if p.sent.props.Label != "Security" || p.sent.props.LabelledBy == nil || !slices.Equal(*p.sent.props.LabelledBy, []NodeID{tabB.n.id}) {
			t.Fatalf("panel after tab switch = %+v", p.sent.props)
		}
		showExplicit.Set(true)
		h.commit()
		if p.sent.props.Label != "Custom Panel" {
			t.Fatalf("panel with explicit LabelFor = %q, want Custom Panel", p.sent.props.Label)
		}
		showExplicit.Set(false)
		h.commit()
		if p.sent.props.Label != "Security" {
			t.Fatalf("panel after removing LabelFor = %q, want Security", p.sent.props.Label)
		}
	})

	t.Run("deleted label and target cleanup and scratch cleared", func(t *testing.T) {
		field, descA, descB := new(Ref), new(Ref), new(Ref)
		var showLabel, showDesc, showField *Signal[bool]
		h := newHost(t, Size{Width: 300, Height: 300}, func(cx *Scope) Node {
			showLabel = NewSignal(cx, true)
			showDesc = NewSignal(cx, true)
			showField = NewSignal(cx, true)
			return View{Children: []Node{
				Show{When: showLabel.Get, Then: func(*Scope) Node {
					return Text{TestID: "lbl", Content: "Username", LabelFor: field}
				}},
				Show{When: showDesc.Get, Then: func(*Scope) Node {
					return View{Children: []Node{
						Text{Ref: descA, Content: "Letters"},
						Text{Ref: descB, Content: "only"},
					}}
				}},
				Show{When: showField.Get, Then: func(*Scope) Node {
					return View{TestID: "ctrl", Ref: field, Role: RoleCheckbox, DescribedBy: []*Ref{descA, descB}}
				}},
			}}
		})
		h.commit()
		ctrl := h.find("ctrl")
		if ctrl.sent.props.Label != "Username" || ctrl.sent.props.Description != "Letters only" {
			t.Fatalf("initial ctrl = %+v", ctrl.sent.props)
		}
		// Deleting label and descriptions clears target naming and description.
		showLabel.Set(false)
		showDesc.Set(false)
		h.commit()
		if ctrl.sent.props.Label != "" || ctrl.sent.props.LabelledBy != nil || ctrl.sent.props.Description != "" {
			t.Fatalf("after deleting label & desc = %+v", ctrl.sent.props)
		}
		// Deleting the control itself empties t.labels and t.labelled and leaves scratch empty.
		showField.Set(false)
		h.commit()
		if len(h.tree.labels) != 0 || len(h.tree.labelled) != 0 {
			t.Fatalf("labels=%d labelled=%d after unmounting all, want 0/0", len(h.tree.labels), len(h.tree.labelled))
		}
		if s := h.tree.labelScratch; s != nil {
			if len(s.by) != 0 || len(s.targets) != 0 || len(s.described) != 0 || len(s.controlled) != 0 || len(s.involved) != 0 || len(s.tabs) != 0 || len(s.acyclic) != 0 || len(s.seen) != 0 {
				t.Fatalf("labelScratch retained entries after updateLabels")
			}
		}
	})

	t.Run("steady state updateLabels allocates zero objects", func(t *testing.T) {
		root := NewRoot(RootOptions{Post: func(func()) {}, Clock: NewManualClock(time.Unix(0, 0)), RequestFrame: func() {}})
		defer root.Dispose()
		tree := NewTree(root, ApproxTextEngine{})
		tree.Resize(Size{Width: 800, Height: 600}, Geometry{})
		tree.Mount(func(cx *Scope) Node {
			children := make([]Node, 0, 36)
			for i := range 6 {
				field := new(Ref)
				descA, descB := new(Ref), new(Ref)
				panel := new(Ref)
				selected := i == 0
				children = append(children,
					Text{Content: "Field", LabelFor: field},
					Text{Content: "Part A", Ref: descA},
					Text{Content: "Part B", Ref: descB},
					View{Role: RoleCheckbox, Ref: field, DescribedBy: []*Ref{descA, descB}},
					View{Role: RoleTab, Controls: []*Ref{panel}, Selected: func() bool { return selected }, Children: []Node{Text{Content: "Tab"}}},
					View{Role: RoleTabPanel, Ref: panel},
				)
			}
			return View{Children: children}
		})
		tree.Commit()
		// Warm up scratch maps/pools once.
		tree.updateLabels()
		allocs := testing.AllocsPerRun(50, func() {
			if tree.updateLabels() {
				t.Fatal("steady-state updateLabels unexpectedly reported change")
			}
		})
		if allocs != 0 {
			t.Fatalf("steady-state updateLabels allocated %.2f times/run, want 0", allocs)
		}
	})
}

func BenchmarkTreeUpdateLabelsUnchangedCommit(b *testing.B) {
	root := NewRoot(RootOptions{Post: func(func()) {}, Clock: NewManualClock(time.Unix(0, 0)), RequestFrame: func() {}})
	defer root.Dispose()
	tree := NewTree(root, ApproxTextEngine{})
	tree.Resize(Size{Width: 800, Height: 600}, Geometry{})
	var counter *Signal[string]
	tree.Mount(func(cx *Scope) Node {
		counter = NewSignal(cx, "0")
		children := make([]Node, 0, 62)
		children = append(children, Text{ContentFunc: counter.Get})
		for i := range 10 {
			field := new(Ref)
			descA, descB := new(Ref), new(Ref)
			panel := new(Ref)
			selected := i == 0
			children = append(children,
				Text{Content: "Field", LabelFor: field},
				Text{Content: "Help", Ref: descA},
				Text{Content: "text", Ref: descB},
				View{Role: RoleCheckbox, Ref: field, DescribedBy: []*Ref{descA, descB}},
				View{Role: RoleTab, Controls: []*Ref{panel}, Selected: func() bool { return selected }, Children: []Node{Text{Content: "Tab"}}},
				View{Role: RoleTabPanel, Ref: panel},
			)
		}
		return View{Children: children}
	})
	tree.Commit()

	b.Run("DirectUpdateLabels", func(b *testing.B) {
		b.ReportAllocs()
		for range b.N {
			tree.updateLabels()
		}
	})

	b.Run("UnchangedCommit", func(b *testing.B) {
		vals := [2]string{"1", "2"}
		b.ReportAllocs()
		for i := range b.N {
			counter.Set(vals[i&1])
			tree.Commit()
		}
	})
}
