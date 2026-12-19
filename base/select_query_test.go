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
