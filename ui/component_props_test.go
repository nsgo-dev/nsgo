package ui_test

import (
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/mobile"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/nsgo-dev/nsgo/ui"
)

func TestUIComboboxProps(t *testing.T) {
	var ref base.ComboboxRef
	var loading *core.Signal[bool]
	var opts *core.Signal[[]ui.Option[string]]
	var queries []string
	var chosen []string
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		loading = core.NewSignal(cx, false)
		opts = core.NewSignalFunc(cx, []ui.Option[string]{
			{Value: "a", Label: "Alpha"},
			{Value: "b", Label: "Beta"},
		}, func(a, b []ui.Option[string]) bool { return len(a) == len(b) && len(a) == 0 })
		return ui.Combobox[string]{
			Ref:           &ref,
			TestID:        "combo",
			Label:         "Search",
			AutoFocus:     true,
			NoFilter:      true,
			Loading:       loading.Get,
			OptionsFunc:   opts.Get,
			Empty:         "Empty state",
			OnQueryChange: func(q string) { queries = append(queries, q) },
			OnChange:      func(v []string) { chosen = v },
		}
	}, nsgotest.Environment(core.Environment{OS: core.OSWindows, Idiom: core.IdiomDesktop, HardwareKeyboard: true}))

	if !app.Find("role:combobox").Focused {
		t.Fatal("ui.Combobox with AutoFocus did not focus its input")
	}
	app.Type("role:combobox", "zzz")
	if len(queries) == 0 || queries[len(queries)-1] != "zzz" {
		t.Fatalf("OnQueryChange = %v, want zzz", queries)
	}
	if app.Query("role:option Alpha") == nil {
		t.Fatal("ui.Combobox with NoFilter hid non-matching options")
	}
	app.Key("enter")
	if !slices.Equal(chosen, []string{"a"}) {
		t.Fatalf("chosen = %v, want [a]", chosen)
	}

	app.Post(func() {
		opts.Set(nil)
		loading.Set(true)
	})
	app.Settle()
	app.Press("id:combo >> role:button")
	if !app.FindMounted("role:listbox").Props.Busy || app.Query("text:Empty state") != nil {
		t.Fatal("ui.Combobox Loading did not mark listbox busy and hide Empty")
	}
	app.Post(func() { loading.Set(false) })
	app.Settle()
	if app.Query("text:Empty state") == nil {
		t.Fatal("ui.Combobox Empty did not appear after Loading turned false")
	}
}

func TestUIToastContentRoleOverride(t *testing.T) {
	var toaster *ui.Toaster
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		toaster = ui.NewToaster(cx)
		return core.View{Style: core.Style{FlexGrow: 1}, Children: []core.Node{
			ui.Toasts{Toaster: toaster, TestID: "toasts"},
		}}
	}, nsgotest.Size(500, 400))
	app.Post(func() {
		toaster.Show(ui.ToastContent{ID: "status-toast", Title: "Saved draft", Role: core.RoleStatus, Duration: -1})
	})
	app.Settle()
	v := app.Find("id:status-toast")
	if v.Props.Role != core.RoleStatus || v.Props.LiveRegion != core.LiveRegionPolite {
		t.Fatalf("toast role=%v live=%v, want RoleStatus + LiveRegionPolite", v.Props.Role, v.Props.LiveRegion)
	}
	if slices.Contains(app.Announced, "Saved draft") {
		t.Fatalf("RoleStatus toast triggered duplicate Announce: %v", app.Announced)
	}
}

func TestUITabShellLabelVisibility(t *testing.T) {
	t.Run("mobile native tab bar forwards labelVisibility", func(t *testing.T) {
		var vis *core.Signal[mobile.TabLabelVisibility]
		app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
			vis = core.NewSignal(cx, mobile.TabLabelHidden)
			sel := core.NewSignal(cx, 0)
			return ui.TabShell{
				Selected:            sel.Get,
				OnChange:            sel.Set,
				LabelVisibilityFunc: vis.Get,
				Tabs: []ui.ShellTab{
					{Text: "Home", Icon: lucide.House, SystemIcon: "house", Content: func(*core.Scope) core.Node { return core.Text{Content: "Home page"} }},
					{Text: "Search", Icon: lucide.Search, SystemIcon: "magnifyingglass", Content: func(*core.Scope) core.Node { return core.Text{Content: "Search page"} }},
				},
			}
		}, nsgotest.Environment(core.Environment{OS: core.OSIOS, Idiom: core.IdiomPhone}))
		if got := app.FindMounted("id:tab-bar").NativeProps["labelVisibility"]; got != "hidden" {
			t.Fatalf("native TabBar labelVisibility = %v, want hidden", got)
		}
		app.Post(func() { vis.Set(mobile.TabLabelVisible) })
		app.Settle()
		if got := app.FindMounted("id:tab-bar").NativeProps["labelVisibility"]; got != "visible" {
			t.Fatalf("restored native TabBar labelVisibility = %v, want visible", got)
		}
	})

	t.Run("drawn bar hides label text while preserving accessible label", func(t *testing.T) {
		var vis *core.Signal[mobile.TabLabelVisibility]
		app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
			vis = core.NewSignal(cx, mobile.TabLabelHidden)
			sel := core.NewSignal(cx, 0)
			return ui.TabShell{
				Selected:            sel.Get,
				OnChange:            sel.Set,
				LabelVisibilityFunc: vis.Get,
				Tabs: []ui.ShellTab{
					{Text: "Home", Icon: lucide.House, TestID: "tab-home", Content: func(*core.Scope) core.Node { return core.Text{Content: "Home page"} }},
					{Text: "Search", Icon: lucide.Search, TestID: "tab-search", Content: func(*core.Scope) core.Node { return core.Text{Content: "Search page"} }},
				},
			}
		}, nsgotest.Environment(core.Environment{OS: core.OSWindows, Idiom: core.IdiomDesktop}))
		if app.Query("id:tab-home >> text:Home") != nil {
			t.Fatal("drawn tab bar showed label text while LabelVisibility is TabLabelHidden")
		}
		if got := app.Find("id:tab-home").Props.Label; got != "Home" {
			t.Fatalf("drawn tab accessible label = %q, want Home", got)
		}
		app.Post(func() { vis.Set(mobile.TabLabelVisible) })
		app.Settle()
		if app.Query("id:tab-home >> text:Home") == nil {
			t.Fatal("drawn tab bar did not restore label text when LabelVisibility turned TabLabelVisible")
		}
	})
}
