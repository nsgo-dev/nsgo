package base_test

import (
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func queryFruit() []base.SelectItem {
	return []base.SelectItem{{Value: "apple", Title: "Apple"}, {Value: "banana", Title: "Banana"}, {Value: "cherry", Title: "Cherry"}}
}

func TestSelectReportsItsQuery(t *testing.T) {
	var typed []string
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return base.Select{Items: queryFruit, Label: "Fruit", TestID: "select", Trigger: core.Text{Content: "Pick"},
			Searchable: func() bool { return true }, SearchLabel: "Filter", DefaultQuery: "an",
			OnQueryChange: func(q string) { typed = append(typed, q) },
			Style:         core.Style{Width: core.Pt(140), Height: core.Pt(28)}}
	}, nsgotest.Environment(core.Environment{Idiom: core.IdiomDesktop, OS: core.OSMacOS}))

	app.Press("id:select")
	if got := app.Find("label:Filter").Text; got != "an" {
		t.Fatalf("the search field opened with %q, want DefaultQuery %q", got, "an")
	}
	if app.Exists("text:Apple") || !app.Exists("text:Banana") {
		t.Fatal("DefaultQuery did not filter the rows")
	}
	app.Type("label:Filter", "a")
	if !slices.Equal(typed, []string{"ana"}) {
		t.Fatalf("OnQueryChange got %q, want [ana]", typed)
	}
	if !app.Exists("text:Banana") {
		t.Fatal("the field's own query did not keep filtering")
	}
}

func TestSelectTakesTheAppsQuery(t *testing.T) {
	var query *core.Signal[string]
	var typed []string
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		query = core.NewSignal(cx, "ch")
		return base.Select{Items: queryFruit, Label: "Fruit", TestID: "select", Trigger: core.Text{Content: "Pick"},
			Searchable: func() bool { return true }, SearchLabel: "Filter",
			Query:         func() *string { q := query.Get(); return &q },
			OnQueryChange: func(q string) { typed = append(typed, q) },
			Style:         core.Style{Width: core.Pt(140), Height: core.Pt(28)}}
	}, nsgotest.Environment(core.Environment{Idiom: core.IdiomDesktop, OS: core.OSMacOS}))

	app.Press("id:select")
	if got := app.Find("label:Filter").Text; got != "ch" {
		t.Fatalf("the search field shows %q, want the app's %q", got, "ch")
	}
	if !app.Exists("text:Cherry") || app.Exists("text:Banana") {
		t.Fatal("the app's query did not filter the rows")
	}
	app.Type("label:Filter", "x")
	if !slices.Equal(typed, []string{"chx"}) {
		t.Fatalf("OnQueryChange got %q, want [chx]", typed)
	}
	if !app.Exists("text:Cherry") {
		t.Fatal("typing changed an app-owned query the app kept")
	}
	app.Post(func() { query.Set("ban") })
	app.Settle()
	if app.Exists("text:Cherry") || !app.Exists("text:Banana") {
		t.Fatal("the rows did not follow the app's new query")
	}
}

func TestSelectHighlightsFirstItemWhenItemsArriveForEmptyList(t *testing.T) {
	var (
		items  *core.Signal[[]base.SelectItem]
		chosen *string
	)
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		items = core.NewSignalFunc(cx, queryFruit(), nil)
		return base.Select{
			Items:       items.Get,
			Label:       "Fruit",
			TestID:      "select",
			Trigger:     core.Text{Content: "Pick"},
			Searchable:  func() bool { return true },
			SearchLabel: "Filter",
			Empty:       core.Text{Content: "No match"},
			OnChange:    func(v *string) { chosen = v },
			Style:       core.Style{Width: core.Pt(140), Height: core.Pt(28)},
		}
	}, nsgotest.Environment(core.Environment{Idiom: core.IdiomDesktop, OS: core.OSMacOS}))

	// 1. Query matches nothing, then matching items arrive: first enabled item is highlighted.
	app.Press("id:select")
	app.Type("label:Filter", "ki")
	app.Find("text:No match")
	app.Post(func() {
		items.Set([]base.SelectItem{
			{Value: "disabled", Title: "Kiwano", Disabled: true},
			{Value: "kiwi", Title: "Kiwi"},
			{Value: "kumquat", Title: "Kumquat"},
		})
	})
	app.Settle()
	app.Find("text:Kiwi")
	app.Key("enter")
	if chosen == nil || *chosen != "kiwi" {
		t.Fatalf("Enter after items arrived for empty search chose %v, want kiwi", chosen)
	}

	// 2. Opening a non-empty list by press has no highlight; replacing items while
	// still non-empty must keep no highlight.
	chosen = nil
	app.Post(func() { items.Set(queryFruit()) })
	app.Settle()
	app.Press("id:select")
	app.Post(func() {
		items.Set([]base.SelectItem{{Value: "pear", Title: "Pear"}, {Value: "plum", Title: "Plum"}})
	})
	app.Settle()
	app.Find("text:Pear")
	app.Key("enter")
	if chosen != nil {
		t.Fatalf("Enter on a non-empty list opened by press chose %q after items changed, want nil", *chosen)
	}
}

func TestComboboxHighlightsFirstItemWhenItemsArriveForEmptyList(t *testing.T) {
	var (
		items  *core.Signal[[]base.SelectItem]
		chosen []string
	)
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		items = core.NewSignalFunc(cx, []base.SelectItem(nil), nil)
		return base.Combobox{
			Items:    items.Get,
			NoFilter: true,
			Label:    "Fruit",
			TestID:   "combo",
			Empty:    core.Text{Content: "No match"},
			OnChange: func(v []string) { chosen = v },
			Style:    core.Style{Width: core.Pt(180), Height: core.Pt(28)},
		}
	}, nsgotest.Environment(core.Environment{Idiom: core.IdiomDesktop, OS: core.OSMacOS}))

	app.Type("label:Fruit", "ki")
	app.Find("text:No match")
	app.Post(func() {
		items.Set([]base.SelectItem{{Value: "kiwi", Title: "Kiwi"}})
	})
	app.Settle()
	app.Find("text:Kiwi")
	app.Key("enter")
	if !slices.Equal(chosen, []string{"kiwi"}) {
		t.Fatalf("Enter after async Combobox items arrived chose %v, want [kiwi]", chosen)
	}
}
