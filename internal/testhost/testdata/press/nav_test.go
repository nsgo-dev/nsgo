package press_test

import (
	"math"
	"slices"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/mobile"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/nsgo-dev/nsgo/ui"
)

// A press on a page that a press just pushed, where the pushing button was, is a single click that reaches the new page's button, and so is one on the page below right after a pop (#854). The window system counts a second press there within its double-click time as a double click and may send it to the view that took the first.
func TestPressAfterNavigationPushAndPop(t *testing.T) {
	opened, pressed := 0, 0
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		nav := base.NewNav(cx, "home")
		return nav.Stack(core.Style{FlexGrow: 1}, func(cx *core.Scope, route string, _ func() int) base.NavPage {
			if route == "home" {
				return ui.NavPage(cx, base.NavPage{Title: "Home", Children: []core.Node{
					ui.Button{Text: "Open", TestID: "open", OnPress: func() { opened++; nav.Push("next") }},
				}}, ui.NavHeader{})
			}
			return ui.NavPage(cx, base.NavPage{Title: "Next", Children: []core.Node{
				ui.Button{Text: "Target", TestID: "target", OnPress: func() { pressed++ }},
			}}, ui.NavHeader{OnBack: func() { nav.Pop(1) }, BackLabel: "Back"})
		})
	})
	for i := 1; i <= 20; i++ {
		app.Press("id:open")
		if opened != i {
			t.Fatalf("round %d: the press after a pop opened %d pages, want %d", i, opened, i)
		}
		app.WaitFor("id:target", time.Second)
		app.Press("id:target")
		if pressed != i {
			t.Fatalf("round %d: the press after a push reached the page %d times, want %d", i, pressed, i)
		}
		app.Back()
		app.WaitFor("id:open", time.Second)
	}
}

func TestSelectTabChangesNativeTabPage(t *testing.T) {
	switch nsgotest.Target() {
	case "", "ios", "ios_simulator", "android":
	default:
		t.Skip("the target has no native tab bar")
	}
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		selected := core.NewSignal(cx, 0)
		return core.View{Children: []core.Node{
			core.Show{When: func() bool { return selected.Get() == 1 },
				Then: func(*core.Scope) core.Node { return core.Text{Content: "Second page"} },
				Else: func(*core.Scope) core.Node { return core.Text{Content: "First page"} }},
			mobile.TabBar{TestID: "tabs", Items: []mobile.TabBarItem{{Title: "First"}, {Title: "Second"}},
				Selected: selected.Get, OnChange: selected.Set, Style: core.Style{Height: core.Pt(0)}},
		}}
	}, nsgotest.Environment(core.Environment{OS: core.OSIOS, Idiom: core.IdiomPhone}))
	app.Find("text:First page")
	app.SelectTab("id:tabs", 1)
	app.WaitFor("text:Second page", time.Second)
	if nsgotest.Target() == "" {
		app.Emit("id:tabs", "change", 0)
	} else {
		app.SelectTab("id:tabs", 0)
	}
	app.WaitFor("text:First page", time.Second)
}

// The system's bar places a screen's header views, so a press must go where the bar has them rather than to the corner their own frames start at (#6063).
func TestPressReachesTheScreenHeader(t *testing.T) {
	switch nsgotest.Target() {
	case "", "ios", "ios_simulator", "android":
	default:
		t.Skip("the target has no system header")
	}
	var got []string
	var at []core.Point
	button := func(id string) core.Node {
		return core.View{TestID: id, Label: id, Role: core.RoleButton, Style: core.Style{Width: core.Pt(44), Height: core.Pt(44)},
			OnPress: func(e core.PressEvent) { got, at = append(got, id), append(at, e.Position) }}
	}
	app := nsgotest.Start(t, func(*core.Scope) core.Node {
		return core.Stack{Style: core.Style{FlexGrow: 1}, Children: []core.Node{
			core.Screen{Title: "Inbox", HeaderLeft: button("close"), HeaderRight: button("add"), Children: []core.Node{
				core.View{TestID: "page", Style: core.Style{FlexGrow: 1}, OnPress: func(core.PressEvent) { got = append(got, "page") }},
			}},
		}}
	}, nsgotest.Environment(core.Environment{OS: core.OSIOS, Idiom: core.IdiomPhone, HeaderHeight: 44, LargeHeaderHeight: 96}))
	app.Press("id:close")
	app.Press("id:add")
	if want := []string{"close", "add"}; !slices.Equal(got, want) {
		t.Fatalf("pressing the header's views reached %q, want %q", got, want)
	}
	app.PressAt("id:add", core.Point{X: 10, Y: 10})
	app.Press("id:page")
	if want := []string{"close", "add", "add", "page"}; !slices.Equal(got, want) {
		t.Fatalf("the presses reached %q, want %q", got, want)
	}
	for i, want := range []core.Point{{X: 22, Y: 22}, {X: 22, Y: 22}, {X: 10, Y: 10}} {
		if math.Abs(float64(at[i].X-want.X)) > 1 || math.Abs(float64(at[i].Y-want.Y)) > 1 {
			t.Errorf("press %d landed at %v in its view, want %v", i, at[i], want)
		}
	}
	if nsgotest.Target() == "" {
		return
	}
	page, left, right := app.Find("id:page").Bounds(), app.Find("id:close").Bounds(), app.Find("id:add").Bounds()
	if left.Origin.Y+left.Size.Height > page.Origin.Y+1 || right.Origin.X < page.Size.Width/2 || left.Origin.X > page.Size.Width/2 {
		t.Errorf("the header's views are at %v and %v over the page at %v", left, right, page)
	}
}

// UIKit shows one column of a collapsed split, over or without the others, so only its page may show and take steps, and Back goes as the system's back button does: down the shown column's own stack, then to the column before with that one's pages as they were (#6129).
func TestCollapsedSplitShowsOneColumn(t *testing.T) {
	if target := nsgotest.Target(); target != "ios" && target != "ios_simulator" {
		t.Skip("the target has no split view of its own")
	}
	var got []string
	var reported []base.ColumnVisibility
	routes := []string{"folders", "folder", "message", "reply"}
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		visibility := core.NewSignal(cx, base.AllColumns)
		sidebar, detail := base.NewNav(cx, "folders"), base.NewNav(cx, "message")
		// Each page has its row at the same place, which leads to the next one.
		press := map[string]func(){
			"folders": func() { sidebar.Push("folder") },
			"folder":  func() { visibility.Set(base.DetailOnly) },
			"message": func() { detail.Push("reply") },
			"reply":   func() {},
		}
		stack := func(nav *base.Nav[string]) core.Node {
			return nav.Stack(core.Style{FlexGrow: 1}, func(_ *core.Scope, route string, _ func() int) base.NavPage {
				return base.NavPage{Title: route, Children: []core.Node{core.View{TestID: route, Style: core.Style{Height: core.Pt(60)},
					OnPress: func(core.PressEvent) { got = append(got, route); press[route]() }}}}
			})
		}
		return base.SplitView{CompactWidth: 100000, Sidebar: stack(sidebar), Detail: stack(detail), Visibility: visibility.Get,
			OnVisibilityChange: func(v base.ColumnVisibility) { reported = append(reported, v); visibility.Set(v) }}
	})
	shows := func(want string) {
		t.Helper()
		app.WaitFor("id:"+want, 5*time.Second)
		for _, route := range routes {
			if shown := app.Exists("id:" + route); shown != (route == want) {
				t.Fatalf("with %s on top, %s shows: %v", want, route, shown)
			}
		}
	}
	shows("folders")
	for _, next := range routes[1:] {
		app.Press("id:" + routes[slices.Index(routes, next)-1])
		shows(next)
	}
	app.Press("id:reply")
	for _, before := range []string{"message", "folder"} {
		app.Back()
		shows(before)
	}
	if want := []base.ColumnVisibility{base.AllColumns}; !slices.Equal(reported, want) {
		t.Errorf("going back a column reported %v, want %v", reported, want)
	}
	app.Press("id:folder")
	shows("message")
	for _, before := range []string{"folder", "folders"} {
		app.Back()
		shows(before)
	}
	if app.BackUnhandled != 0 {
		t.Errorf("%d backs were unhandled", app.BackUnhandled)
	}
	app.Back()
	shows("folders")
	if want := append(slices.Clone(routes), "folder"); !slices.Equal(got, want) || app.BackUnhandled != 1 {
		t.Errorf("the presses reached %q, want %q; %d backs were unhandled, want the last", got, want, app.BackUnhandled)
	}
}
