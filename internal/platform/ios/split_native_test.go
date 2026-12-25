//go:build ios && !tvos && nsgotest

package ios_test

import (
	"slices"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/platform/ios"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// splitStack is a column's stack, its pages titled and identified by
// their routes.
func splitStack(nav *base.Nav[string]) core.Node {
	return nav.Stack(core.Style{FlexGrow: 1}, func(_ *core.Scope, route string, _ func() int) base.NavPage {
		return base.NavPage{TestID: route, Title: route}
	})
}

// splitApp mounts a split of three columns whose visibility and compact
// width the test sets, recording what it reports.
type splitApp struct {
	app        *nsgotest.App
	visibility *core.Signal[base.ColumnVisibility]
	compact    *core.Signal[core.Points]
	reported   []base.ColumnVisibility
	keep       bool
	env        *core.Env
}

// reports are what the split reported.
func (sa *splitApp) reports() []base.ColumnVisibility {
	var r []base.ColumnVisibility
	sa.set(func() { r = slices.Clone(sa.reported) })
	return r
}

// shown is the app's visibility.
func (sa *splitApp) shown() base.ColumnVisibility {
	var v base.ColumnVisibility
	sa.set(func() { v = sa.visibility.Get() })
	return v
}

// width is the window's width.
func (sa *splitApp) width() core.Points {
	var w core.Points
	sa.set(func() { w = sa.env.Window().Width })
	return w
}

func startSplit(t *testing.T, keep bool) *splitApp {
	sa := &splitApp{keep: keep}
	sa.app = nsgotest.Start(t, func(cx *core.Scope) core.Node {
		sa.env = cx.Env()
		sa.visibility = core.NewSignal(cx, base.AllColumns)
		sa.compact = core.NewSignal(cx, core.Points(0))
		return core.Dynamic(func(cx *core.Scope) core.Node {
			return base.SplitView{TestID: "split", Visibility: sa.visibility.Get, CompactWidth: sa.compact.Get(),
				OnVisibilityChange: func(v base.ColumnVisibility) {
					sa.reported = append(sa.reported, v)
					if !sa.keep {
						sa.visibility.Set(v)
					}
				},
				SidebarWidth: base.SplitColumnWidth{Min: 240, Ideal: 280, Max: 360},
				ContentWidth: base.SplitColumnWidth{Ideal: 300},
				Sidebar:      splitStack(base.NewNav(cx, "folders")),
				Content:      splitStack(base.NewNav(cx, "messages")),
				Detail:       splitStack(base.NewNav(cx, "message")),
				Style:        core.Style{Width: core.Pct(100), Height: core.Pct(100)}}
		})
	})
	return sa
}

func (sa *splitApp) set(f func()) {
	sa.app.Post(f)
	sa.app.Settle()
}

func (sa *splitApp) wait(t *testing.T, what string, ok func(ios.SplitState) bool) ios.SplitState {
	t.Helper()
	var st ios.SplitState
	deadline := time.Now().Add(5 * time.Second)
	for {
		sa.app.Settle()
		st = ios.Split()
		if ok(st) {
			return st
		}
		if time.Now().After(deadline) {
			t.Fatalf("%s: %+v, reported %v", what, st, sa.reports())
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// On a window wide enough, the columns stand side by side in a
// UISplitViewController, each its box's view under the split, with only
// the pages' own headers; the widths are the column widths; the app's
// visibility is the display mode, and what the user shows is reported.
func TestSplitViewIsAUISplitViewController(t *testing.T) {
	sa := startSplit(t, false)
	if sa.width() < 700 {
		t.Skip("needs a window as wide as an iPad's")
	}
	st := sa.wait(t, "the split shows its columns", func(st ios.SplitState) bool {
		// All columns: beside the detail, or over it where the window is narrow.
		return st.Found && !st.Collapsed && st.Adopted && st.DisplayMode >= 4
	})
	if st.Primary != [3]float64{240, 280, 360} {
		t.Errorf("primary column widths %v, want 240, 280, 360", st.Primary)
	}
	if st.Supplementary[1] != 300 {
		t.Errorf("supplementary column's preferred width %v, want 300", st.Supplementary[1])
	}
	if st.Bars != 0 {
		t.Errorf("UIKit shows %d navigation bars of its own over the pages'", st.Bars)
	}
	sa.wait(t, "the sidebar's page carries the sidebar button", func(st ios.SplitState) bool { return st.Button == "folders" })
	for _, id := range []string{"folders", "messages", "message"} {
		if !sa.app.Exists("id:" + id) {
			t.Errorf("the %s page does not show", id)
		}
	}
	sidebar := sa.app.Find("id:split-sidebar").Bounds()
	detail := sa.app.Find("id:split-detail").Bounds()
	if sidebar.Size.Width < 240 || sidebar.Size.Width > 360 || detail.Origin.X < sidebar.Size.Width {
		t.Errorf("the sidebar is laid out at %v and the detail at %v", sidebar, detail)
	}

	sa.set(func() { sa.visibility.Set(base.DetailOnly) })
	sa.wait(t, "detail only hides the sidebar and the content", func(st ios.SplitState) bool { return st.DisplayMode == 1 })
	sa.wait(t, "the detail's page carries the sidebar button", func(st ios.SplitState) bool { return st.Button == "message" })
	if r := sa.reports(); len(r) != 0 {
		t.Errorf("the app's own visibility was reported: %v", r)
	}

	if st := ios.Split(); st.ButtonLabel != "Show Sidebar" {
		t.Errorf("the sidebar button says %q, want Show Sidebar", st.ButtonLabel)
	}
	ios.SplitToggleSidebar()
	sa.wait(t, "the user's sidebar shows", func(ios.SplitState) bool { return len(sa.reports()) > 0 })
	if r := sa.reports(); r[len(r)-1] == base.DetailOnly {
		t.Errorf("showing the sidebar reported %v", r)
	}
	if sa.shown() == base.DetailOnly {
		t.Error("the app did not follow")
	}
}

// An expanded split shows the columns its visibility says at any width, a phone's too, and so does the next one the app mounts.
func TestSplitShowsItsColumnsAtAnyWidth(t *testing.T) {
	sa := startSplit(t, false)
	for i := range 3 {
		// Another CompactWidth mounts the split anew.
		sa.set(func() { sa.compact.Set(core.Points(i)) })
		for v, ok := range map[base.ColumnVisibility]func(int) bool{
			base.AllColumns:   func(mode int) bool { return mode >= 4 },
			base.DoubleColumn: func(mode int) bool { return mode == 2 || mode == 3 },
			base.DetailOnly:   func(mode int) bool { return mode == 1 },
		} {
			sa.set(func() { sa.visibility.Set(v) })
			sa.wait(t, "the split shows "+v.String(), func(st ios.SplitState) bool {
				return st.Found && !st.Collapsed && st.Adopted && ok(st.DisplayMode)
			})
		}
		sa.set(func() { sa.visibility.Set(base.AllColumns) })
	}
	if r := sa.reports(); len(r) != 0 {
		t.Errorf("the app's own visibility was reported: %v", r)
	}
}

// Below CompactWidth the split collapses into one stack of the columns'
// pages, up to the first the visibility shows; going back from a column's
// first page shows the column before and reports it.
func TestSplitViewCollapsesIntoOneStack(t *testing.T) {
	sa := startSplit(t, false)
	sa.set(func() { sa.compact.Set(100000) })
	sa.wait(t, "the split collapses onto the sidebar", func(st ios.SplitState) bool {
		return st.Found && st.Collapsed && st.Adopted && st.Pages == 1
	})
	sa.set(func() { sa.visibility.Set(base.DetailOnly) })
	st := sa.wait(t, "detail only pushes the content and the detail", func(st ios.SplitState) bool {
		return st.Pages == 3 && st.Adopted && st.BackTitles[2] == "messages"
	})
	if st.BackTitles[1] != "folders" {
		t.Errorf("the content's first page goes back to %q, want folders", st.BackTitles[1])
	}
	if st.Button != "" {
		t.Errorf("the collapsed split shows the sidebar button on %q", st.Button)
	}
	if w, window := sa.app.Find("id:split-detail").Bounds().Size.Width, sa.width(); w != window {
		t.Errorf("the detail is %v wide, want the window's %v", w, window)
	}
	if !ios.SplitGoBack() {
		t.Fatal("the detail's first page did not go back")
	}
	sa.wait(t, "back shows the content", func(st ios.SplitState) bool { return st.Pages == 2 })
	sa.wait(t, "going back reports the content", func(ios.SplitState) bool { return len(sa.reports()) > 0 })
	if r := sa.reports(); !slices.Equal(r, []base.ColumnVisibility{base.DoubleColumn}) {
		t.Errorf("reported %v, want double column", r)
	}

	// An app that keeps its visibility shows it again.
	sa.set(func() { sa.keep = true })
	ios.SplitGoBack()
	sa.wait(t, "the kept visibility shows again", func(st ios.SplitState) bool {
		return len(sa.reports()) == 2 && st.Pages == 2
	})

	sa.set(func() { sa.keep = false })
	sa.set(func() { sa.compact.Set(0) })
	sa.wait(t, "the split expands", func(st ios.SplitState) bool { return !st.Collapsed && st.Adopted })
}

// A phone's split collapses in portrait and expands in landscape, and the stacks move with their columns, those of a hidden column too, whose controllers are in no window, and those in a page of another stack.
func TestSplitTurnsWithItsHiddenColumns(t *testing.T) {
	var scope *core.Scope
	var folders *base.Nav[string]
	sa := &splitApp{}
	sa.app = nsgotest.Start(t, func(cx *core.Scope) core.Node {
		scope, sa.env = cx, cx.Env()
		sa.visibility = core.NewSignal(cx, base.AllColumns)
		folders = base.NewNav(cx, "folders")
		cx.RequestOrientation(core.OrientationLandscape)
		return base.SplitView{TestID: "split", Visibility: sa.visibility.Get, OnVisibilityChange: sa.visibility.Set, CompactWidth: 600,
			Sidebar: folders.Stack(core.Style{FlexGrow: 1}, func(cx *core.Scope, route string, _ func() int) base.NavPage {
				return base.NavPage{TestID: route, Title: route, Children: []core.Node{splitStack(base.NewNav(cx, "in "+route))}}
			}),
			Content: splitStack(base.NewNav(cx, "messages")),
			Detail:  splitStack(base.NewNav(cx, "message")),
			Style:   core.Style{Width: core.Pct(100), Height: core.Pct(100)}}
	})
	phone := false
	sa.set(func() { phone = sa.env.Idiom() == core.IdiomPhone })
	if !phone {
		t.Skip("needs an iPhone, whose orientation the app sets")
	}
	expanded := func(what string, mode func(int) bool) {
		t.Helper()
		sa.wait(t, what, func(st ios.SplitState) bool {
			return st.Found && !st.Collapsed && st.Adopted && mode(st.DisplayMode)
		})
	}
	all := func(mode int) bool { return mode >= 4 }
	detail := func(mode int) bool { return mode == 1 }
	expanded("landscape shows the columns", all)
	for i := range 2 {
		sa.set(func() { sa.visibility.Set(base.DetailOnly) })
		expanded("detail only hides the others", detail)
		sa.set(func() { folders.Push("folder") })
		sa.set(func() { scope.RequestOrientation(core.OrientationPortrait) })
		sa.wait(t, "portrait collapses the split", func(st ios.SplitState) bool { return st.Collapsed && st.Adopted && st.Pages == 3 })
		sa.set(func() { scope.RequestOrientation(core.OrientationLandscape) })
		expanded("landscape expands it again", detail)
		sa.set(func() { sa.visibility.Set(base.AllColumns) })
		expanded("all columns show again", all)
		if !sa.app.Exists("id:in folder") {
			t.Errorf("turn %d: the folder's own stack does not show", i)
		}
	}
}

// A column's page that carries the sidebar button pops with the button
// moving to the page under it.
func TestSplitMovesItsButtonOffAPoppedPage(t *testing.T) {
	nav := new(*base.Nav[string])
	sa := &splitApp{}
	sa.app = nsgotest.Start(t, func(cx *core.Scope) core.Node {
		sa.env = cx.Env()
		*nav = base.NewNav(cx, "folders")
		return base.SplitView{TestID: "split", Sidebar: splitStack(*nav), Detail: splitStack(base.NewNav(cx, "message")),
			Style: core.Style{Width: core.Pct(100), Height: core.Pct(100)}}
	})
	if sa.width() < 700 {
		t.Skip("needs a window as wide as an iPad's")
	}
	carries := func(title string) {
		t.Helper()
		sa.wait(t, title+" carries the sidebar button", func(st ios.SplitState) bool { return st.Found && st.Button == title })
	}
	carries("folders")
	for range 3 {
		sa.set(func() { (*nav).Push("folder") })
		carries("folder")
		sa.set(func() { (*nav).Pop(1) })
		carries("folders")
	}
}
