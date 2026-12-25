package nsgotest

import (
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestActiveDescendantArrowNavigationKeepsInputFocusValueCaretAndSelection(t *testing.T) {
	if Target() != "" {
		t.Skip("headless accessibility relation model test")
	}
	popupRef := new(core.Ref)
	optRefs := []*core.Ref{new(core.Ref), new(core.Ref), new(core.Ref)}
	labels := []string{"Alpha", "Alpine", "Alps"}
	var open *core.Signal[bool]
	var activeIdx *core.Signal[int]
	var value *core.Signal[string]
	committed := "initial"

	app := Start(t, func(cx *core.Scope) core.Node {
		open = core.NewSignal(cx, true)
		activeIdx = core.NewSignal(cx, 0)
		value = core.NewSignal(cx, "alp")
		cx.OnKeyWith("down", core.KeyOptions{When: core.KeyAlways}, func() {
			if !open.GetUntracked() {
				return
			}
			activeIdx.Update(func(i int) int { return (i + 1) % len(optRefs) })
		})
		cx.OnKeyWith("up", core.KeyOptions{When: core.KeyAlways}, func() {
			if !open.GetUntracked() {
				return
			}
			activeIdx.Update(func(i int) int { return (i + len(optRefs) - 1) % len(optRefs) })
		})
		return core.View{
			Style: core.Style{Width: core.Pt(300), Height: core.Pt(240)},
			Children: []core.Node{
				core.Input{
					TestID:   "search",
					Role:     core.RoleCombobox,
					Value:    value.Get,
					OnChange: value.Set,
					Expanded: open.Get,
					ActiveDescendantFunc: func() *core.Ref {
						if !open.Get() {
							return nil
						}
						return optRefs[activeIdx.Get()]
					},
					Controls: []*core.Ref{popupRef},
					Style:    core.Style{Height: core.Pt(36)},
				},
				core.Show{When: open.Get, Then: func(*core.Scope) core.Node {
					return core.Overlay{
						TestID: "popup",
						Ref:    popupRef,
						Role:   core.RoleListbox,
						Style:  core.Style{Top: core.Pt(40), Width: core.Pt(200), Height: core.Pt(120)},
						Children: []core.Node{
							core.View{TestID: "opt-0", Ref: optRefs[0], Role: core.RoleOption, Label: labels[0], Style: core.Style{Height: core.Pt(32)}},
							core.View{TestID: "opt-1", Ref: optRefs[1], Role: core.RoleOption, Label: labels[1], Style: core.Style{Height: core.Pt(32)}},
							core.View{TestID: "opt-2", Ref: optRefs[2], Role: core.RoleOption, Label: labels[2], Style: core.Style{Height: core.Pt(32)}},
						},
					}
				}},
			},
		}
	}, Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))

	app.Focus("id:search")
	app.Select("id:search", 1, 2)
	checkState := func(wantOptID, wantLabel string) {
		t.Helper()
		search := app.Find("id:search")
		if !search.Focused {
			t.Fatal("input lost keyboard focus")
		}
		if search.Text != "alp" {
			t.Fatalf("input value = %q, want %q", search.Text, "alp")
		}
		if search.Selection != (driver.TextRange{Start: 1, End: 2}) {
			t.Fatalf("input selection = %+v, want {1 2}", search.Selection)
		}
		if committed != "initial" {
			t.Fatalf("committed selection changed to %q", committed)
		}
		active := app.ActiveDescendant("id:search")
		if active == nil || active.Props.TestID != wantOptID || active.Props.Label != wantLabel || active.Props.Role != core.RoleOption {
			t.Fatalf("ActiveDescendant = %+v, want %s (%s)", active, wantOptID, wantLabel)
		}
		if active.Focused {
			t.Fatalf("option %s stole keyboard focus", wantOptID)
		}
		controlled := app.Controls("id:search")
		if len(controlled) != 1 || controlled[0].Props.TestID != "popup" {
			t.Fatalf("Controls = %+v, want [popup]", controlled)
		}
	}

	checkState("opt-0", "Alpha")
	app.Key("down")
	checkState("opt-1", "Alpine")
	app.Key("down")
	checkState("opt-2", "Alps")
	app.Key("up")
	checkState("opt-1", "Alpine")

	// Closing the popup clears both active descendant and controlled targets while keeping input state intact.
	app.Post(func() { open.Set(false) })
	app.Settle()
	if got := app.ActiveDescendant("id:search"); got != nil {
		t.Fatalf("ActiveDescendant after close = %+v, want nil", got)
	}
	if got := app.Controls("id:search"); len(got) != 0 {
		t.Fatalf("Controls after close = %+v, want empty", got)
	}
	search := app.Find("id:search")
	if !search.Focused || search.Text != "alp" || search.Selection != (driver.TextRange{Start: 1, End: 2}) {
		t.Fatalf("input state disturbed on close: focused=%v text=%q sel=%+v", search.Focused, search.Text, search.Selection)
	}
}

func TestActiveDescendantLateMountOrderAndRecycleInNsgotest(t *testing.T) {
	if Target() != "" {
		t.Skip("headless accessibility relation model test")
	}
	listRef, statusRef, lateOptRef := new(core.Ref), new(core.Ref), new(core.Ref)
	var open, showStatus *core.Signal[bool]
	var activeRef *core.Signal[*core.Ref]
	var row0Ref *core.Ref
	app := Start(t, func(cx *core.Scope) core.Node {
		open = core.NewSignal(cx, false)
		showStatus = core.NewSignal(cx, false)
		activeRef = core.NewSignal[*core.Ref](cx, lateOptRef)
		return core.View{
			Style: core.Style{Width: core.Pt(240), Height: core.Pt(180)},
			Children: []core.Node{
				core.Input{
					TestID:               "search",
					Role:                 core.RoleCombobox,
					Style:                core.Style{Height: core.Pt(30)},
					ActiveDescendantFunc: activeRef.Get,
					Controls:             []*core.Ref{statusRef, nil, listRef, statusRef},
				},
				core.Show{When: showStatus.Get, Then: func(*core.Scope) core.Node {
					return core.Text{TestID: "status", Ref: statusRef, Content: "Ready", Style: core.Style{Height: core.Pt(20)}}
				}},
				core.Show{When: open.Get, Then: func(*core.Scope) core.Node {
					return core.View{
						Style: core.Style{Height: core.Pt(120)},
						Children: []core.Node{
							core.View{TestID: "late-opt", Ref: lateOptRef, Role: core.RoleOption, Label: "Late", Style: core.Style{Height: core.Pt(30)}},
							core.List{
								TestID:        "list",
								Ref:           listRef,
								Style:         core.Style{Height: core.Pt(90)},
								Count:         func() int { return 40 },
								EstimatedSize: 30,
								Row: func(cx *core.Scope, r core.ListRow) core.Node {
									ref := new(core.Ref)
									if r.Index() == 0 && row0Ref == nil {
										row0Ref = ref
									}
									return core.View{Ref: ref, Role: core.RoleOption, Style: core.Style{Height: core.Pt(30)}}
								},
							},
						},
					}
				}},
			},
		}
	}, Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))

	app.Focus("id:search")
	if app.ActiveDescendant("id:search") != nil || len(app.Controls("id:search")) != 0 {
		t.Fatal("unmounted targets should not resolve")
	}

	// Late-mounted targets appear in declared order without refocusing the input.
	app.Post(func() { open.Set(true) })
	app.Settle()
	if got := app.ActiveDescendant("id:search"); got == nil || got.Props.TestID != "late-opt" {
		t.Fatalf("late active descendant = %+v, want late-opt", got)
	}
	if got := app.Controls("id:search"); len(got) != 1 || got[0].Props.TestID != "list" {
		t.Fatalf("Controls before status mounts = %+v, want [list]", got)
	}
	app.Post(func() { showStatus.Set(true) })
	app.Settle()
	var ids []string
	for _, v := range app.Controls("id:search") {
		ids = append(ids, v.Props.TestID)
	}
	if !slices.Equal(ids, []string{"status", "list"}) {
		t.Fatalf("Controls order = %v, want [status list]", ids)
	}
	if !app.Find("id:search").Focused {
		t.Fatal("input lost focus during late mount")
	}

	// Point active descendant at list row 0, then scroll far away so its cell recycles.
	if row0Ref == nil {
		t.Fatal("row 0 did not mount")
	}
	app.Post(func() { activeRef.Set(row0Ref) })
	app.Settle()
	if app.ActiveDescendant("id:search") == nil {
		t.Fatal("row 0 active descendant did not resolve")
	}
	app.DragScroll("id:list", driver.Point{Y: 900}, 0)
	if got := app.ActiveDescendant("id:search"); got != nil {
		t.Fatalf("recycled list row retained stale ActiveDescendant = %+v, want nil", got)
	}
}
