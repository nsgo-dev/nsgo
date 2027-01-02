package base_test

import (
	"slices"
	"strings"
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

// resizableSplit skips a test of the resizable columns where SplitView is
// the platform's own (UISplitViewController on iOS, NSSplitViewController on
// macOS), and returns headless environment options so host runs on macOS still
// test the ResizablePanelGroup fallback.
func resizableSplit(t *testing.T) []nsgotest.Option {
	if target := nsgotest.Target(); target == "macos" || strings.HasPrefix(target, "ios") {
		t.Skipf("SplitView is the system split view on %s", target)
	}
	if nsgotest.Target() == "" {
		return []nsgotest.Option{nsgotest.Environment(core.Environment{OS: core.OSLinux, Idiom: core.IdiomDesktop})}
	}
	return nil
}

func TestSplitViewColumnsStandSideBySideAndFollowTheirVisibility(t *testing.T) {
	opts := append(resizableSplit(t), nsgotest.Size(1000, 600))
	var visibility *core.Signal[base.ColumnVisibility]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		visibility = core.NewSignal(cx, base.AllColumns)
		return base.SplitView{TestID: "split", HandleLabel: "Resize", Visibility: visibility.Get,
			Sidebar: splitStack(base.NewNav(cx, "folders")),
			Content: splitStack(base.NewNav(cx, "messages")),
			Detail:  splitStack(base.NewNav(cx, "message"))}
	}, opts...)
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
	opts := append(resizableSplit(t), nsgotest.Size(1000, 600))
	var visibility *core.Signal[base.ColumnVisibility]
	var detail *base.Nav[string]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		visibility = core.NewSignal(cx, base.AllColumns)
		detail = base.NewNav(cx, "message")
		return base.SplitView{TestID: "split", Visibility: visibility.Get, CompactWidth: 600,
			Sidebar: splitStack(base.NewNav(cx, "folders")),
			Content: splitStack(base.NewNav(cx, "messages")),
			Detail:  splitStack(detail)}
	}, opts...)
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
	opts := append(resizableSplit(t), nsgotest.Size(800, 600))
	var visibility *core.Signal[base.ColumnVisibility]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		visibility = core.NewSignal(cx, base.DoubleColumn)
		return base.SplitView{TestID: "split", Visibility: visibility.Get, CompactWidth: 600,
			Sidebar: splitStack(base.NewNav(cx, "folders")),
			Detail:  splitStack(base.NewNav(cx, "message"))}
	}, opts...)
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
	opts := append(resizableSplit(t), nsgotest.Size(1000, 600))
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return base.SplitView{TestID: "split",
			SidebarWidth: base.SplitColumnWidth{Min: 150, Ideal: 250, Max: 300},
			ContentWidth: base.SplitColumnWidth{Ideal: 72},
			Sidebar:      splitStack(base.NewNav(cx, "folders")),
			Content:      splitStack(base.NewNav(cx, "messages")),
			Detail:       splitStack(base.NewNav(cx, "message"))}
	}, opts...)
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

// iosSplit runs a split of three columns as iOS shows it, its visibility
// the app's when held, recording what it reports.
func iosSplit(t *testing.T, held bool) (app *nsgotest.App, visibility *core.Signal[base.ColumnVisibility], reported *[]base.ColumnVisibility) {
	if nsgotest.Target() != "" {
		t.Skip("checks the headless model of iOS's split")
	}
	reported = new([]base.ColumnVisibility)
	app = nsgotest.Start(t, func(cx *core.Scope) core.Node {
		visibility = core.NewSignal(cx, base.AllColumns)
		split := base.SplitView{TestID: "split", CompactWidth: 600,
			OnVisibilityChange: func(v base.ColumnVisibility) { *reported = append(*reported, v) },
			SidebarWidth:       base.SplitColumnWidth{Min: 300, Ideal: 250, Max: 280},
			SidebarStyle:       core.Style{Background: core.RGB(0x112233)},
			Sidebar:            splitStack(base.NewNav(cx, "folders")),
			Content:            splitStack(base.NewNav(cx, "messages")),
			Detail:             splitStack(base.NewNav(cx, "message"))}
		if held {
			split.Visibility = visibility.Get
		}
		return split
	}, nsgotest.Size(1000, 600), nsgotest.Environment(core.Environment{OS: core.OSIOS, Idiom: core.IdiomTablet}))
	return app, visibility, reported
}

func TestSplitViewOnIOSIsTheSystemSplitOfTheColumnsBoxes(t *testing.T) {
	app, visibility, reported := iosSplit(t, true)
	split := app.FindMounted("id:split-split")
	if split.Component != core.SplitViewComponent {
		t.Fatalf("the split is %q", split.Component)
	}
	props := split.NativeProps
	for _, column := range []string{"sidebar", "content", "detail"} {
		if id, ok := props[column].(core.NodeID); !ok || id != app.FindMounted("id:split-"+column).ID {
			t.Errorf("the %s prop is %v, want its box's view", column, props[column])
		}
	}
	if props["visibility"] != "all" || props["compact"] != false || props["revision"] != 0 {
		t.Errorf("props %v", props)
	}
	if w, _ := props["sidebarWidth"].([]float64); !slices.Equal(w, []float64{280, 280, 280}) {
		t.Errorf("the sidebar's widths %v, want them normalized", w)
	}
	if w, _ := props["contentWidth"].([]float64); w != nil {
		t.Errorf("an unset content width is %v", props["contentWidth"])
	}
	if app.Exists("role:adjustable") {
		t.Error("a handle shows beside UIKit's split")
	}
	if got := app.FindMounted("id:split-sidebar").Style.Background; got != core.RGB(0x112233) {
		t.Errorf("the sidebar's box is on %x", got)
	}
	if f := app.FindMounted("id:split-detail").Frame; f.Size.Width != 1000 || f.Size.Height != 600 {
		t.Errorf("before the split lays them out the boxes fill the view: %v", f)
	}
	for _, id := range []string{"folders", "messages", "message"} {
		if !app.Exists("id:" + id) {
			t.Errorf("the %s page does not show", id)
		}
	}

	// The boxes go where the split puts the columns.
	app.Emit("id:split-split", "layout", map[string][]float64{
		"sidebar": {0, 0, 280, 600}, "content": {280, 0, 320, 600}, "detail": {600, 0, 400, 600}})
	if f := app.FindMounted("id:split-detail").Frame; f != (core.Bounds{Origin: core.Point{X: 600}, Size: core.Size{Width: 400, Height: 600}}) {
		t.Errorf("the detail's box is at %v", f)
	}

	// The user's change is reported, and the app's value shows again
	// when it keeps it.
	app.Emit("id:split-split", "visibility", "detailOnly")
	if !slices.Equal(*reported, []base.ColumnVisibility{base.DetailOnly}) {
		t.Errorf("reported %v", *reported)
	}
	if got := app.FindMounted("id:split-split").NativeProps["revision"]; got != 1 {
		t.Errorf("a kept visibility is not shown again: revision %v", got)
	}
	app.Emit("id:split-split", "visibility", "doubleColumn")
	app.Post(func() { visibility.Set(base.DoubleColumn) })
	app.Settle()
	props = app.FindMounted("id:split-split").NativeProps
	if props["visibility"] != "doubleColumn" {
		t.Errorf("the app's new visibility is %v", props["visibility"])
	}

	// Going back a column in the collapsed split.
	app.Resize(500, 600)
	if app.FindMounted("id:split-split").NativeProps["compact"] != true {
		t.Error("below CompactWidth the split does not collapse")
	}
	app.Emit("id:split-split", "compactColumn", 0)
	if got := (*reported)[len(*reported)-1]; got != base.AllColumns {
		t.Errorf("going back to the sidebar reported %v", got)
	}
}

func TestSplitViewOnIOSKeepsWhatTheUserShowsWithoutVisibility(t *testing.T) {
	app, _, reported := iosSplit(t, false)
	app.Emit("id:split-split", "compactColumn", 1)
	props := app.FindMounted("id:split-split").NativeProps
	if props["visibility"] != "doubleColumn" || props["revision"] != 0 {
		t.Errorf("the view's own visibility is %v, revision %v", props["visibility"], props["revision"])
	}
	if !slices.Equal(*reported, []base.ColumnVisibility{base.DoubleColumn}) {
		t.Errorf("reported %v", *reported)
	}
}

func TestSplitViewOnMacOSIsTheSystemSplitOfTheColumnsBoxes(t *testing.T) {
	if nsgotest.Target() != "" {
		t.Skip("checks the headless model of macOS's split")
	}
	var reported []base.ColumnVisibility
	var visibility *core.Signal[base.ColumnVisibility]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		visibility = core.NewSignal(cx, base.AllColumns)
		return base.SplitView{TestID: "split", Visibility: visibility.Get, CompactWidth: 600,
			OnVisibilityChange: func(v base.ColumnVisibility) { reported = append(reported, v) },
			SidebarWidth:       base.SplitColumnWidth{Min: 180, Ideal: 240, Max: 320},
			ContentWidth:       base.SplitColumnWidth{Min: 220, Ideal: 300, Max: 420},
			Sidebar:            splitStack(base.NewNav(cx, "folders")),
			Content:            splitStack(base.NewNav(cx, "messages")),
			Detail:             splitStack(base.NewNav(cx, "message"))}
	}, nsgotest.Size(1000, 600), nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))

	split := app.FindMounted("id:split-split")
	if split.Component != core.SplitViewComponent {
		t.Fatalf("the split is %q, want %q", split.Component, core.SplitViewComponent)
	}
	if app.Exists("role:adjustable") {
		t.Error("a ResizablePanelGroup handle shows beside AppKit's split")
	}
	props := split.NativeProps
	if w, _ := props["sidebarWidth"].([]float64); !slices.Equal(w, []float64{180, 240, 320}) {
		t.Errorf("sidebarWidth = %v", w)
	}
	if w, _ := props["contentWidth"].([]float64); !slices.Equal(w, []float64{220, 300, 420}) {
		t.Errorf("contentWidth = %v", w)
	}
	app.Emit("id:split-split", "layout", map[string][]float64{
		"sidebar": {0, 0, 240, 600}, "content": {240, 0, 300, 600}, "detail": {541, 0, 459, 600}})
	if f := app.FindMounted("id:split-detail").Frame; f != (core.Bounds{Origin: core.Point{X: 541}, Size: core.Size{Width: 459, Height: 600}}) {
		t.Errorf("detail frame = %v", f)
	}
	app.Emit("id:split-split", "visibility", "doubleColumn")
	if !slices.Equal(reported, []base.ColumnVisibility{base.DoubleColumn}) {
		t.Errorf("reported = %v", reported)
	}
	if rev := app.FindMounted("id:split-split").NativeProps["revision"]; rev != 1 {
		t.Errorf("revision = %v, want 1 after controlled visibility kept AllColumns", rev)
	}
	app.Post(func() { visibility.Set(base.DetailOnly) })
	app.Settle()
	if got := app.FindMounted("id:split-split").NativeProps["visibility"]; got != "detailOnly" {
		t.Errorf("visibility prop = %v, want detailOnly", got)
	}

	// Simulated macOS (web preview) falls back to ResizablePanelGroup.
	sim := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return base.SplitView{TestID: "split", Sidebar: splitStack(base.NewNav(cx, "folders")), Detail: splitStack(base.NewNav(cx, "message"))}
	}, nsgotest.Size(1000, 600), nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop, Simulated: true}))
	if len(sim.QueryMounted("id:split-split")) > 0 || !sim.Exists("id:split-handle-0") {
		t.Error("simulated macOS should not use SplitViewComponent")
	}
}
