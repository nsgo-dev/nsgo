package dock_test

import (
	"slices"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/base/dock"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// surface is v's frame in the surface.
func surface(v *nsgotest.View) core.Bounds {
	b := v.Frame
	for p := v.Parent; p != nil; p = p.Parent {
		b.Origin.X += p.Frame.Origin.X - p.Offset.X
		b.Origin.Y += p.Frame.Origin.Y - p.Offset.Y
	}
	return b
}

func center(b core.Bounds) core.Point {
	return core.Point{X: b.Origin.X + b.Size.Width/2, Y: b.Origin.Y + b.Size.Height/2}
}

func dockApp(t *testing.T, width core.Points, layouts *[]dock.Layout, events *[]string) (*nsgotest.App, *dock.AreaRef) {
	ref := new(dock.AreaRef)
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return dock.Area{Ref: ref, TestID: "dock", Style: core.Style{Width: core.Pt(width), Height: core.Pt(600)},
			Compact: func() bool { return width < 600 },
			DefaultLayout: dock.Layout{
				Center: dock.Split(base.Horizontal, dock.Tabs("editor", "notes"), dock.Tabs("preview")),
				Left:   &dock.Region{Root: dock.Tabs("files"), Size: 200},
			},
			Panels: map[string]dock.PanelOptions{"editor": {NoClose: true}, "preview": {NoClose: true}, "files": {NoClose: true}},
			RenderPanel: func(cx *core.Scope, key string) core.Node {
				return core.View{TestID: "panel-" + key, Style: core.Style{FlexGrow: 1},
					Children: []core.Node{base.Input{TestID: "input-" + key}}}
			},
			OnLayoutChange:      func(l dock.Layout) { *layouts = append(*layouts, l) },
			OnPanelActiveChange: func(k string, on bool) { *events = append(*events, k+map[bool]string{true: "+", false: "-"}[on]) },
			OnPanelRemove:       func(k string) { *events = append(*events, "remove "+k) },
			OnDockOpenChange: func(p dock.Placement, open bool) {
				*events = append(*events, p.String()+map[bool]string{true: " open", false: " closed"}[open])
			},
		}
	}, nsgotest.Size(width, 600), nsgotest.Environment(core.Environment{Idiom: core.IdiomDesktop}))
	return app, ref
}

func TestDockAreaShowsItsRegionsAndRearrangesThem(t *testing.T) {
	var layouts []dock.Layout
	var events []string
	app, ref := dockApp(t, 1000, &layouts, &events)
	if w := app.Find("id:panel-files").Parent.Parent.Frame.Size.Width; w != 200 {
		t.Errorf("left dock content %v wide", w)
	}
	if app.Exists("id:panel-notes") || !app.Exists("id:panel-editor") || !app.Exists("id:panel-preview") {
		t.Fatal("each group shows its displayed panel only")
	}
	app.Type("id:input-editor", "kept")
	app.Press("label:notes")
	if !app.Exists("id:panel-notes") || len(layouts) != 1 || layouts[0].Center.Children[0].Active != 1 {
		t.Fatalf("selecting a tab: layouts %d", len(layouts))
	}
	if !slices.Equal(events, []string{"editor-", "notes+"}) {
		t.Errorf("events %q", events)
	}
	app.Press("label:editor")
	if got := app.Find("id:input-editor").Text; got != "kept" {
		t.Errorf("the editor has %q after switching tabs, want its state kept", got)
	}

	// A drag into the middle of the other group's content merges.
	from := center(surface(app.Find("label:editor")))
	to := center(surface(app.Find("id:panel-preview")))
	app.Drag("label:editor", core.Point{X: 10}, core.Point{X: to.X - from.X, Y: to.Y - from.Y})
	last := layouts[len(layouts)-1]
	if g := last.Center.Children[1]; !slices.Equal(g.Panels, []string{"preview", "editor"}) || g.Active != 1 {
		t.Fatalf("after a merge: %+v", last.Center)
	}
	// A drag to the bottom of the left dock's content splits it.
	from = center(surface(app.Find("label:notes")))
	files := surface(app.Find("id:panel-files"))
	to = core.Point{X: files.Origin.X + files.Size.Width/2, Y: files.Origin.Y + files.Size.Height - 10}
	app.Drag("label:notes", core.Point{X: 10}, core.Point{X: to.X - from.X, Y: to.Y - from.Y})
	last = layouts[len(layouts)-1]
	if last.Left.Root.Tabs || last.Left.Root.Axis != base.Vertical || last.Left.Root.Children[1].Panels[0] != "notes" {
		t.Fatalf("after a split in the dock: %+v", last.Left.Root)
	}

	ref.ToggleDock(dock.Left)
	app.Settle()
	if app.Exists("id:panel-files") || !layouts[len(layouts)-1].Left.Closed {
		t.Error("the closed dock still shows")
	}
	if events[len(events)-1] != "left closed" {
		t.Errorf("events %q", events)
	}
	ref.ToggleZoom(group(ref, "preview"))
	app.Settle()
	if app.Exists("id:panel-preview") == app.Exists("id:panel-editor") || zoomed(ref) != group(ref, "preview") {
		t.Error("zooming shows more than one group")
	}
	ref.ToggleZoom(0)
	app.Settle()
	ref.ClosePanel("editor") // not closable
	app.Settle()
	if !app.Exists("label:editor") {
		t.Error("a panel that is not closable closed")
	}
}

func TestDockAreaIsCompactWhenTheAppSaysSo(t *testing.T) {
	var layouts []dock.Layout
	var events []string
	app, ref := dockApp(t, 390, &layouts, &events)
	if app.Exists("id:panel-files") {
		t.Error("the dock shows at compact width")
	}
	if !slices.Equal(events, []string{"left closed"}) {
		t.Errorf("events %q, want the dock reported hidden", events)
	}
	if app.Exists("id:panel-preview") || !app.Exists("id:panel-editor") || !app.Exists("label:preview") {
		t.Fatal("the compact center does not show one group with every center panel's tab")
	}
	app.Press("label:preview")
	if !app.Exists("id:panel-preview") || app.Exists("id:panel-editor") {
		t.Error("selecting another group's panel did not make its group the current one")
	}
	ref.ToggleDock(dock.Left)
	app.Settle()
	app.Advance(300 * time.Millisecond)
	if !app.Exists("id:panel-files") {
		t.Error("the dock is not presented as a drawer")
	}
	for _, l := range layouts {
		if l.Left.Closed {
			t.Error("presenting a drawer changed the layout's open")
		}
	}
}

func TestDockPanelsKeepTheirStateAsTheyMove(t *testing.T) {
	var layouts []dock.Layout
	var events []string
	app, ref := dockApp(t, 1000, &layouts, &events)
	app.Type("id:input-editor", "kept")
	editor := app.Find("id:panel-editor").ID
	kept := func(when string) {
		t.Helper()
		if v := app.Find("id:panel-editor"); v.ID != editor || app.Find("id:input-editor").Text != "kept" {
			t.Errorf("%s: the editor was made again (%v) or lost its text %q", when, v.ID != editor, app.Find("id:input-editor").Text)
		}
	}
	// Merged into the other group.
	from := center(surface(app.Find("label:editor")))
	to := center(surface(app.Find("id:panel-preview")))
	app.Drag("label:editor", core.Point{X: 10}, core.Point{X: to.X - from.X, Y: to.Y - from.Y})
	kept("merged into another group")
	// Split off into the left dock.
	from = center(surface(app.Find("label:editor")))
	files := surface(app.Find("id:panel-files"))
	to = core.Point{X: files.Origin.X + files.Size.Width/2, Y: files.Origin.Y + files.Size.Height - 10}
	app.Drag("label:editor", core.Point{X: 10}, core.Point{X: to.X - from.X, Y: to.Y - from.Y})
	if last := layouts[len(layouts)-1]; last.Left.Root.Tabs {
		t.Fatalf("the editor did not move into the dock: %+v", last.Left.Root)
	}
	kept("moved into a dock")
	ref.ToggleZoom(group(ref, "editor"))
	app.Settle()
	ref.ToggleZoom(group(ref, "editor"))
	app.Settle()
	kept("zoomed and back")

	// A closed panel goes for good.
	ref.ClosePanel("notes")
	app.Settle()
	ref.AddPanel("notes", dock.Center, 0)
	app.Settle()
	ref.SelectPanel("notes")
	app.Settle()
	if app.Find("id:input-notes").Text != "" {
		t.Error("a panel added again kept the state of the one closed")
	}
}

func TestDockAreaRefEditsTheLayout(t *testing.T) {
	var layouts []dock.Layout
	var events []string
	app, ref := dockApp(t, 1000, &layouts, &events)
	app.Type("id:input-editor", "kept")
	left, right := group(ref, "editor"), group(ref, "preview")
	if left == 0 || right == 0 || left == right || group(ref, "missing") != 0 {
		t.Fatalf("groups %v %v", left, right)
	}
	last := func() dock.Layout { return layouts[len(layouts)-1] }
	ref.MovePanel("editor", dock.Target{Group: right, Before: "preview"})
	app.Settle()
	if g := last().Center.Children[1]; !slices.Equal(g.Panels, []string{"editor", "preview"}) || g.Active != 0 {
		t.Fatalf("moved before preview: %+v", last().Center)
	}
	if app.Find("id:input-editor").Text != "kept" {
		t.Error("a moved panel lost its state")
	}
	ref.MovePanel("notes", dock.Target{Group: right, NoActivate: true})
	app.Settle()
	if g := last().Center; len(g.Children) != 1 || !slices.Equal(g.Children[0].Panels, []string{"editor", "preview", "notes"}) || g.Children[0].Active != 0 {
		t.Fatalf("moved last without displaying it: %+v", g)
	}
	ref.SplitAt(right, "notes", core.PlaceBottom)
	app.Settle()
	if c := last().Center.Children[0]; c.Tabs || c.Axis != base.Vertical || c.Children[1].Panels[0] != "notes" {
		t.Fatalf("split below: %+v", c)
	}
	ref.MovePanel("files", dock.Target{Group: group(ref, "notes"), Side: core.PlaceRight, Size: 120})
	app.Settle()
	if c := last().Center.Children[0].Children[1]; c.Tabs || c.Axis != base.Horizontal || c.Sizes[1] != 120 || last().Left != nil && len(last().Left.Root.Panels) != 0 {
		t.Fatalf("split right of notes at 120: %+v, left %+v", c, last().Left)
	}
	ref.SelectTab(right, 1)
	app.Settle()
	if !app.Exists("id:panel-preview") || app.Exists("id:panel-editor") {
		t.Error("selecting the second tab did not display preview")
	}
	ref.RemovePanel("editor") // not closable, removed all the same
	app.Settle()
	if group(ref, "editor") != 0 || events[len(events)-1] != "remove editor" {
		t.Errorf("removing: events %q", events)
	}
	ref.AddPanel("terminal", dock.Bottom, 150)
	app.Settle()
	if b := last().Bottom; b == nil || b.Size != 150 || b.Root.Panels[0] != "terminal" {
		t.Fatalf("a new bottom dock: %+v", b)
	}
	ref.SetDockSize(dock.Bottom, 40)
	app.Settle()
	if b := last().Bottom; b.Size != base.PanelMinSize {
		t.Errorf("dock size %v, want at least the minimum", b.Size)
	}
	ref.AddPanel("preview", dock.Bottom, 0)
	app.Settle()
	if b := last().Bottom; !slices.Equal(b.Root.Panels, []string{"terminal", "preview"}) || group(ref, "preview") != group(ref, "terminal") {
		t.Errorf("a held panel added to a dock moves there: %+v", b.Root)
	}
}

func TestDockPanelsKeepTheirStateAcrossTheCompactPresentation(t *testing.T) {
	ref := new(dock.AreaRef)
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return dock.Area{Ref: ref, TestID: "dock", Style: core.Style{FlexGrow: 1},
			Compact: func() bool { return cx.Env().Window().Width < 600 },
			DefaultLayout: dock.Layout{
				Center: dock.Tabs("editor"),
				Left:   &dock.Region{Root: dock.Tabs("files"), Size: 200},
			},
			RenderPanel: func(cx *core.Scope, key string) core.Node {
				return core.View{TestID: "panel-" + key, Style: core.Style{FlexGrow: 1},
					Children: []core.Node{base.Input{TestID: "input-" + key}}}
			},
		}
	}, nsgotest.Size(1000, 600), nsgotest.Environment(core.Environment{Idiom: core.IdiomDesktop}))
	app.Type("id:input-files", "kept")
	files := app.Find("id:panel-files").ID
	kept := func(when string) {
		t.Helper()
		if v := app.Find("id:panel-files"); v.ID != files || app.Find("id:input-files").Text != "kept" {
			t.Errorf("%s: the dock's panel was made again (%v) or lost its text %q", when, v.ID != files, app.Find("id:input-files").Text)
		}
	}
	app.Resize(390, 600)
	app.Settle()
	if app.Exists("id:panel-files") {
		t.Fatal("the dock shows at compact width")
	}
	ref.ToggleDock(dock.Left)
	app.Settle()
	app.Advance(300 * time.Millisecond)
	kept("in the drawer")
	ref.ToggleDock(dock.Left)
	app.Settle()
	app.Advance(300 * time.Millisecond)
	ref.ToggleDock(dock.Left)
	app.Settle()
	app.Advance(300 * time.Millisecond)
	kept("in the drawer again")
	app.Resize(1000, 600)
	app.Settle()
	kept("back at full width")
}

// group is the tab group holding key, 0 for none.
func group(ref *dock.AreaRef, key string) uint64 {
	g, _ := ref.GroupOf(key)
	return g
}

// zoomed is the zoomed tab group, 0 for none.
func zoomed(ref *dock.AreaRef) uint64 {
	g, _ := ref.ZoomedGroup()
	return g
}

// adjustableHandles returns every adjustable handle view under dock sorted by surface origin.
func adjustableHandles(app *nsgotest.App) []*nsgotest.View {
	var out []*nsgotest.View
	var walk func(*nsgotest.View)
	walk = func(v *nsgotest.View) {
		if v.Props.Role == core.RoleAdjustable {
			out = append(out, v)
		}
		for _, c := range v.Children {
			walk(c)
		}
	}
	walk(app.Find("id:dock"))
	slices.SortFunc(out, func(a, b *nsgotest.View) int {
		fa, fb := surface(a), surface(b)
		if fa.Origin.X != fb.Origin.X {
			if fa.Origin.X < fb.Origin.X {
				return -1
			}
			return 1
		}
		if fa.Origin.Y < fb.Origin.Y {
			return -1
		}
		if fa.Origin.Y > fb.Origin.Y {
			return 1
		}
		return 0
	})
	return out
}

func TestDockAreaReportsSplitDividerDragProgress(t *testing.T) {
	var drags []dock.DividerDrag
	var layouts []dock.Layout
	var order []string
	ref := new(dock.AreaRef)
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		center := dock.Split(base.Horizontal, dock.Tabs("editor"), dock.Tabs("preview"), dock.Tabs("outline"))
		center.Sizes = []core.Points{300, 300, 200}
		return dock.Area{Ref: ref, TestID: "dock", Style: core.Style{Width: core.Pt(800), Height: core.Pt(600)},
			DefaultLayout: dock.Layout{Center: center},
			HandleLabel:   "Resize",
			RenderPanel: func(cx *core.Scope, key string) core.Node {
				return core.View{TestID: "panel-" + key, Style: core.Style{FlexGrow: 1}}
			},
			OnDividerDrag: func(d dock.DividerDrag) {
				order = append(order, "drag")
				drags = append(drags, dock.DividerDrag{
					Region: d.Region, ID: d.ID, Index: d.Index, Axis: d.Axis, Phase: d.Phase,
					Sizes: slices.Clone(d.Sizes),
				})
			},
			OnLayoutChange: func(l dock.Layout) {
				order = append(order, "layout")
				layouts = append(layouts, l)
			},
		}
	}, nsgotest.Size(800, 600), nsgotest.Environment(core.Environment{Idiom: core.IdiomDesktop}))

	splitID := ref.Layout().Center.ID
	handles := adjustableHandles(app)
	if len(handles) != 2 {
		t.Fatalf("got %d split handles, want 2", len(handles))
	}
	dockOrigin := surface(app.Find("id:dock")).Origin
	handlePoint := func(h *nsgotest.View) core.Point {
		c := center(surface(h))
		return core.Point{X: c.X - dockOrigin.X, Y: c.Y - dockOrigin.Y}
	}

	// Plain click on a split handle does not emit OnDividerDrag or OnLayoutChange.
	pt0 := handlePoint(handles[0])
	f := app.Touch("id:dock", pt0)
	f.Lift()
	if len(drags) != 0 || len(layouts) != 0 {
		t.Fatalf("plain click emitted drags=%+v layouts=%d, want none", drags, len(layouts))
	}

	// Dragging the first split divider emits live progress and commits once at drag end.
	f = app.Touch("id:dock", pt0)
	f.Move(core.Point{X: pt0.X + 40, Y: pt0.Y})
	if len(layouts) != 0 {
		t.Fatalf("OnLayoutChange fired mid-drag (%d times), want only at drag end", len(layouts))
	}
	if len(drags) != 1 || drags[0].Phase != core.GestureBegan {
		t.Fatalf("after first move: drags = %+v, want 1 GestureBegan", drags)
	}
	f.Move(core.Point{X: pt0.X + 80, Y: pt0.Y})
	if len(layouts) != 0 {
		t.Fatalf("OnLayoutChange fired on second move (%d times), want only at drag end", len(layouts))
	}
	if len(drags) != 2 || drags[1].Phase != core.GestureChanged {
		t.Fatalf("after second move: drags = %+v, want GestureChanged", drags)
	}
	f.Lift()

	if len(layouts) != 1 {
		t.Fatalf("got %d OnLayoutChange calls, want 1", len(layouts))
	}
	if len(drags) != 3 {
		t.Fatalf("got %d OnDividerDrag calls (%+v), want 3", len(drags), drags)
	}
	wantPhases := []core.GesturePhase{core.GestureBegan, core.GestureChanged, core.GestureEnded}
	wantSizes := [][]core.Points{{340, 260, 200}, {380, 220, 200}, {380, 220, 200}}
	for i := range drags {
		d := drags[i]
		if d.Region != dock.Center || d.ID != splitID || d.Index != 0 || d.Axis != base.Horizontal || d.Phase != wantPhases[i] || !slices.Equal(d.Sizes, wantSizes[i]) {
			t.Errorf("drag[%d] = %+v, want region=Center id=%d index=0 horizontal phase=%v sizes=%v",
				i, d, splitID, wantPhases[i], wantSizes[i])
		}
	}
	if !slices.Equal(layouts[0].Center.Sizes, []core.Points{380, 220, 200}) {
		t.Errorf("committed sizes = %v, want [380 220 200]", layouts[0].Center.Sizes)
	}
	if !slices.Equal(order, []string{"drag", "drag", "layout", "drag"}) {
		t.Errorf("callback order = %v, want [drag drag layout drag]", order)
	}

	// Dragging out and back to the starting size emits GestureEnded without OnLayoutChange.
	drags, layouts = nil, nil
	handles = adjustableHandles(app)
	pt1 := handlePoint(handles[1])
	f = app.Touch("id:dock", pt1)
	f.Move(core.Point{X: pt1.X - 30, Y: pt1.Y})
	f.Move(pt1)
	f.Lift()
	if len(layouts) != 0 {
		t.Errorf("dragging back to start fired OnLayoutChange %d times, want 0", len(layouts))
	}
	if len(drags) != 3 || drags[0].Index != 1 || drags[0].Phase != core.GestureBegan || drags[1].Phase != core.GestureChanged || drags[2].Phase != core.GestureEnded ||
		!slices.Equal(drags[2].Sizes, []core.Points{380, 220, 200}) {
		t.Errorf("round-trip drags = %+v, want index=1 began/changed/ended at [380 220 200]", drags)
	}

	// Escape during a split divider drag cancels cleanly without firing OnLayoutChange.
	drags, layouts = nil, nil
	f = app.Touch("id:dock", pt1)
	f.Move(core.Point{X: pt1.X - 50, Y: pt1.Y})
	app.Key("escape")
	f.Move(core.Point{X: pt1.X - 90, Y: pt1.Y})
	f.Lift()
	if len(layouts) != 0 {
		t.Errorf("Escape fired OnLayoutChange %d times, want 0", len(layouts))
	}
	if len(drags) != 2 || drags[0].Phase != core.GestureBegan || drags[1].Phase != core.GestureCancelled ||
		!slices.Equal(drags[1].Sizes, []core.Points{380, 220, 200}) {
		t.Errorf("escape drags = %+v, want began then cancelled at [380 220 200]", drags)
	}
}

func TestDockAreaReportsDockEdgeDividerDragProgress(t *testing.T) {
	var drags []dock.DividerDrag
	var layouts []dock.Layout
	var order []string
	ref := new(dock.AreaRef)
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return dock.Area{Ref: ref, TestID: "dock", Style: core.Style{Width: core.Pt(1000), Height: core.Pt(600)},
			DefaultLayout: dock.Layout{
				Center: dock.Tabs("editor"),
				Left:   &dock.Region{Root: dock.Tabs("files"), Size: 200},
				Bottom: &dock.Region{Root: dock.Tabs("terminal"), Size: 150},
			},
			HandleLabel: "Resize",
			RenderPanel: func(cx *core.Scope, key string) core.Node {
				return core.View{TestID: "panel-" + key, Style: core.Style{FlexGrow: 1}}
			},
			OnDividerDrag: func(d dock.DividerDrag) {
				order = append(order, "drag")
				drags = append(drags, dock.DividerDrag{
					Region: d.Region, ID: d.ID, Index: d.Index, Axis: d.Axis, Phase: d.Phase,
					Sizes: slices.Clone(d.Sizes),
				})
			},
			OnLayoutChange: func(l dock.Layout) {
				order = append(order, "layout")
				layouts = append(layouts, l)
			},
		}
	}, nsgotest.Size(1000, 600), nsgotest.Environment(core.Environment{Idiom: core.IdiomDesktop}))

	findHandle := func(cursor core.Cursor) *nsgotest.View {
		for _, h := range adjustableHandles(app) {
			if h.Style.Cursor == cursor {
				return h
			}
		}
		t.Fatalf("no adjustable handle with cursor %v", cursor)
		return nil
	}
	dockOrigin := surface(app.Find("id:dock")).Origin
	handlePoint := func(h *nsgotest.View) core.Point {
		c := center(surface(h))
		return core.Point{X: c.X - dockOrigin.X, Y: c.Y - dockOrigin.Y}
	}

	// Plain click on left dock edge handle emits nothing.
	leftPt := handlePoint(findHandle(core.CursorColResize))
	f := app.Touch("id:dock", leftPt)
	f.Lift()
	if len(drags) != 0 || len(layouts) != 0 {
		t.Fatalf("plain click on dock edge emitted drags=%+v layouts=%d, want none", drags, len(layouts))
	}

	// Dragging left dock edge emits live progress and commits once at drag end.
	f = app.Touch("id:dock", leftPt)
	f.Move(core.Point{X: leftPt.X + 30, Y: leftPt.Y})
	if len(layouts) != 0 {
		t.Fatalf("OnLayoutChange fired mid-drag on dock edge")
	}
	f.Move(core.Point{X: leftPt.X + 60, Y: leftPt.Y})
	f.Lift()
	if len(layouts) != 1 || layouts[0].Left.Size != 260 {
		t.Fatalf("left dock layouts = %+v, want one commit at 260", layouts)
	}
	wantLeft := []dock.DividerDrag{
		{Region: dock.Left, ID: 0, Index: 0, Axis: base.Horizontal, Phase: core.GestureBegan, Sizes: []core.Points{230}},
		{Region: dock.Left, ID: 0, Index: 0, Axis: base.Horizontal, Phase: core.GestureChanged, Sizes: []core.Points{260}},
		{Region: dock.Left, ID: 0, Index: 0, Axis: base.Horizontal, Phase: core.GestureEnded, Sizes: []core.Points{260}},
	}
	if len(drags) != len(wantLeft) {
		t.Fatalf("left dock drags = %+v, want %+v", drags, wantLeft)
	}
	for i, w := range wantLeft {
		if drags[i].Region != w.Region || drags[i].ID != w.ID || drags[i].Index != w.Index || drags[i].Axis != w.Axis ||
			drags[i].Phase != w.Phase || !slices.Equal(drags[i].Sizes, w.Sizes) {
			t.Errorf("left drag[%d] = %+v, want %+v", i, drags[i], w)
		}
	}
	if !slices.Equal(order, []string{"drag", "drag", "layout", "drag"}) {
		t.Errorf("callback order = %v, want [drag drag layout drag]", order)
	}

	// Dragging bottom dock edge upward grows it vertically.
	drags, layouts = nil, nil
	bottomPt := handlePoint(findHandle(core.CursorRowResize))
	f = app.Touch("id:dock", bottomPt)
	f.Move(core.Point{X: bottomPt.X, Y: bottomPt.Y - 25})
	f.Move(core.Point{X: bottomPt.X, Y: bottomPt.Y - 50})
	f.Lift()
	if len(layouts) != 1 || layouts[0].Bottom.Size != 200 {
		t.Fatalf("bottom dock layouts = %+v, want one commit at 200", layouts)
	}
	if len(drags) != 3 || drags[0].Region != dock.Bottom || drags[0].Axis != base.Vertical ||
		!slices.Equal(drags[0].Sizes, []core.Points{175}) || !slices.Equal(drags[1].Sizes, []core.Points{200}) ||
		drags[2].Phase != core.GestureEnded || !slices.Equal(drags[2].Sizes, []core.Points{200}) {
		t.Errorf("bottom dock drags = %+v", drags)
	}

	// Dragging left dock edge out and back to its starting size still emits GestureEnded without OnLayoutChange.
	drags, layouts = nil, nil
	leftPt = handlePoint(findHandle(core.CursorColResize))
	f = app.Touch("id:dock", leftPt)
	f.Move(core.Point{X: leftPt.X + 40, Y: leftPt.Y})
	f.Move(leftPt)
	f.Lift()
	if len(layouts) != 0 {
		t.Errorf("round-trip dock drag fired OnLayoutChange %d times, want 0", len(layouts))
	}
	if len(drags) != 3 || drags[0].Phase != core.GestureBegan || drags[1].Phase != core.GestureChanged ||
		drags[2].Phase != core.GestureEnded || !slices.Equal(drags[2].Sizes, []core.Points{260}) {
		t.Errorf("round-trip dock drags = %+v", drags)
	}
}

func TestDockAreaCancelsActiveDividerDragOnUnmount(t *testing.T) {
	var drags []dock.DividerDrag
	var compact *core.Signal[bool]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		compact = core.NewSignal(cx, false)
		return dock.Area{TestID: "dock", Style: core.Style{Width: core.Pt(800), Height: core.Pt(600)},
			Compact: compact.Get,
			DefaultLayout: dock.Layout{
				Center: dock.Tabs("editor"),
				Left:   &dock.Region{Root: dock.Tabs("files"), Size: 200},
			},
			HandleLabel: "Resize",
			RenderPanel: func(cx *core.Scope, key string) core.Node {
				return core.View{TestID: "panel-" + key, Style: core.Style{FlexGrow: 1}}
			},
			OnDividerDrag: func(d dock.DividerDrag) {
				drags = append(drags, dock.DividerDrag{
					Region: d.Region, ID: d.ID, Index: d.Index, Axis: d.Axis, Phase: d.Phase,
					Sizes: slices.Clone(d.Sizes),
				})
			},
		}
	}, nsgotest.Size(800, 600), nsgotest.Environment(core.Environment{Idiom: core.IdiomDesktop}))

	handles := adjustableHandles(app)
	if len(handles) != 1 {
		t.Fatalf("got %d handles, want 1", len(handles))
	}
	dockOrigin := surface(app.Find("id:dock")).Origin
	c := center(surface(handles[0]))
	pt := core.Point{X: c.X - dockOrigin.X, Y: c.Y - dockOrigin.Y}
	f := app.Touch("id:dock", pt)
	f.Move(core.Point{X: pt.X + 30, Y: pt.Y})
	if len(drags) != 1 || drags[0].Phase != core.GestureBegan {
		t.Fatalf("before unmount: drags = %+v", drags)
	}
	// Switching to compact presentation unmounts the full dock view mid-drag.
	compact.Set(true)
	app.Settle()
	f.Lift()
	if len(drags) != 2 || drags[1].Region != dock.Left || drags[1].Phase != core.GestureCancelled || !slices.Equal(drags[1].Sizes, []core.Points{200}) {
		t.Fatalf("after unmount: drags = %+v, want GestureCancelled at [200]", drags)
	}
}
