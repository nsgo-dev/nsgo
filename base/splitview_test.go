package base_test

import (
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// splitStack is a column's navigation stack: its routes' pages, each
// with a TestID of its route.
func splitStack(nav *base.Nav[string]) core.Node {
	return nav.Stack(core.Style{FlexGrow: 1}, func(_ *core.Scope, route string, _ func() int) base.NavPage {
		return base.NavPage{TestID: route, Title: route}
	})
}

func TestSplitViewColumnsStandSideBySideAndFollowTheirVisibility(t *testing.T) {
	var visibility *core.Signal[base.ColumnVisibility]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		visibility = core.NewSignal(cx, base.AllColumns)
		return base.SplitView{TestID: "split", HandleLabel: "Resize", Visibility: visibility.Get,
			Sidebar: splitStack(base.NewNav(cx, "folders")),
			Content: splitStack(base.NewNav(cx, "messages")),
			Detail:  splitStack(base.NewNav(cx, "message"))}
	}, nsgotest.Size(1000, 600))
	width := func(id string) core.Points { return app.FindMounted("id:split-" + id).Frame.Size.Width }
	check := func(name string, sidebar, content, detail core.Points) {
		t.Helper()
		for id, want := range map[string]core.Points{"sidebar": sidebar, "content": content, "detail": detail} {
			if want == 0 {
				if app.Exists("id:split-" + id) {
					t.Errorf("%s: the %s shows", name, id)
				}
				continue
			}
			if got := width(id); got != want || !app.Exists("id:split-"+id) {
				t.Errorf("%s: the %s is %v wide (shown %v), want %v", name, id, got, app.Exists("id:split-"+id), want)
			}
		}
	}
	check("all", 200, 320, 480)
	for _, id := range []string{"folders", "messages", "message"} {
		if !app.Exists("id:" + id) {
			t.Errorf("the %s page does not show", id)
		}
	}
	if !app.Exists("id:split-handle-0") || !app.Exists("id:split-center-handle-0") {
		t.Fatal("no handle between the columns")
	}
	app.Pan("id:split-handle-0", core.Point{X: 40})
	check("the sidebar dragged", 240, 320, 440)
	app.Pan("id:split-center-handle-0", core.Point{X: -20})
	check("the content dragged", 240, 300, 460)

	visibility.Set(base.DoubleColumn)
	app.Settle()
	check("double column", 0, 300, 700)
	visibility.Set(base.DetailOnly)
	app.Settle()
	check("detail only", 0, 0, 1000)
	visibility.Set(base.AllColumns)
	app.Settle()
	check("all again", 240, 300, 460)
}

func TestSplitViewShowsOneColumnBelowItsCompactWidthKeepingEachStack(t *testing.T) {
	var visibility *core.Signal[base.ColumnVisibility]
	var detail *base.Nav[string]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		visibility = core.NewSignal(cx, base.AllColumns)
		detail = base.NewNav(cx, "message")
		return base.SplitView{TestID: "split", Visibility: visibility.Get, CompactWidth: 600,
			Sidebar: splitStack(base.NewNav(cx, "folders")),
			Content: splitStack(base.NewNav(cx, "messages")),
			Detail:  splitStack(detail)}
	}, nsgotest.Size(1000, 600))
	app.Post(func() { detail.Push("reply") })
	app.Settle()
	if !app.Exists("id:reply") {
		t.Fatal("the detail's pushed page does not show")
	}

	app.Resize(400, 600)
	alone := func(name, id string) {
		t.Helper()
		for _, other := range []string{"sidebar", "content", "detail"} {
			if shows := app.Exists("id:split-" + other); shows != (other == id) {
				t.Errorf("%s: the %s shows %v", name, other, shows)
			}
		}
		if w := app.Find("id:split-" + id).Frame.Size.Width; w != 400 {
			t.Errorf("%s: the %s is %v wide, want the view's 400", name, id, w)
		}
		if app.Exists("id:split-handle-0") || app.Exists("id:split-center-handle-0") {
			t.Errorf("%s: a handle shows beside one column", name)
		}
	}
	alone("all", "sidebar")
	visibility.Set(base.DoubleColumn)
	app.Settle()
	alone("double column", "content")
	visibility.Set(base.DetailOnly)
	app.Settle()
	alone("detail only", "detail")
	if !app.Exists("id:reply") {
		t.Error("the detail lost its pushed page as one column")
	}

	app.Resize(1000, 600)
	if !app.Exists("id:reply") || app.Exists("id:split-sidebar") {
		t.Error("widened under DetailOnly, the detail lost its page or the sidebar shows")
	}
	visibility.Set(base.AllColumns)
	app.Settle()
	if w := app.Find("id:split-sidebar").Frame.Size.Width; w != base.SplitSidebarWidth {
		t.Errorf("the sidebar is %v wide again, want %v", w, base.SplitSidebarWidth)
	}
	if got := detail.Routes(); !slices.Equal(got, []string{"message", "reply"}) {
		t.Errorf("the detail's routes are %v", got)
	}
}

func TestSplitViewWithTwoColumnsTreatsDoubleColumnAsAll(t *testing.T) {
	var visibility *core.Signal[base.ColumnVisibility]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		visibility = core.NewSignal(cx, base.DoubleColumn)
		return base.SplitView{TestID: "split", Visibility: visibility.Get, CompactWidth: 600,
			Sidebar: splitStack(base.NewNav(cx, "folders")),
			Detail:  splitStack(base.NewNav(cx, "message"))}
	}, nsgotest.Size(800, 600))
	if len(app.QueryMounted("id:split-content")) > 0 {
		t.Error("a content column without Content")
	}
	if w, d := app.Find("id:split-sidebar").Frame.Size.Width, app.Find("id:split-detail").Frame.Size.Width; w != 200 || d != 600 {
		t.Errorf("sidebar %v and detail %v, want 200 and 600", w, d)
	}
	app.Resize(500, 600)
	if !app.Exists("id:split-sidebar") || app.Exists("id:split-detail") {
		t.Error("one column under DoubleColumn of two is not the sidebar")
	}
	visibility.Set(base.DetailOnly)
	app.Settle()
	if app.Exists("id:split-sidebar") || !app.Exists("id:split-detail") {
		t.Error("one column under DetailOnly is not the detail")
	}
}

func TestSplitViewColumnsKeepTheirWidthBounds(t *testing.T) {
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return base.SplitView{TestID: "split",
			SidebarWidth: base.SplitColumnWidth{Min: 150, Ideal: 250, Max: 300},
			ContentWidth: base.SplitColumnWidth{Ideal: 72},
			Sidebar:      splitStack(base.NewNav(cx, "folders")),
			Content:      splitStack(base.NewNav(cx, "messages")),
			Detail:       splitStack(base.NewNav(cx, "message"))}
	}, nsgotest.Size(1000, 600))
	width := func(id string) core.Points { return app.Find("id:split-" + id).Frame.Size.Width }
	if s, c := width("sidebar"), width("content"); s != 250 || c != 72 {
		t.Fatalf("sidebar %v and content %v, want their ideals 250 and 72", s, c)
	}
	app.Pan("id:split-handle-0", core.Point{X: 200})
	if s := width("sidebar"); s != 300 {
		t.Errorf("dragged past its maximum: %v", s)
	}
	app.Pan("id:split-handle-0", core.Point{X: -300})
	if s := width("sidebar"); s != 150 {
		t.Errorf("dragged past its minimum: %v", s)
	}
	// An ideal below PanelMinSize alone lowers the minimum to it.
	app.Pan("id:split-center-handle-0", core.Point{X: -40})
	if c := width("content"); c != 72 {
		t.Errorf("a narrow content column dragged below its ideal: %v", c)
	}
}
