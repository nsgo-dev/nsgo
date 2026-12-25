package nsgotest_test

import (
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestSearchIndexAndOpenIndexedItem(t *testing.T) {
	var opened []string
	var canIndex bool
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		canIndex = cx.Env().CanIndexItems()
		cx.OnOpenLinks(func(links []string) {
			opened = append(opened, links...)
		})
		return core.View{Children: []core.Node{
			core.View{
				TestID: "index",
				Style:  core.Style{Height: core.Pt(40)},
				OnPress: func(core.PressEvent) {
					if err := core.IndexItems(
						core.SearchItem{ID: "srv-prod", Title: "Production", Subtitle: "us-east-1", Keywords: []string{"prod", "api"}, Link: "myapp://servers/prod"},
						core.SearchItem{ID: "srv-staging", Title: "Staging", Link: "myapp://servers/staging"},
					); err != nil {
						t.Errorf("IndexItems: %v", err)
					}
				},
			},
			core.View{
				TestID: "remove",
				Style:  core.Style{Height: core.Pt(40)},
				OnPress: func(core.PressEvent) {
					if err := core.RemoveIndexedItems("srv-staging"); err != nil {
						t.Errorf("RemoveIndexedItems: %v", err)
					}
				},
			},
			core.View{
				TestID: "clear",
				Style:  core.Style{Height: core.Pt(40)},
				OnPress: func(core.PressEvent) {
					if err := core.RemoveAllIndexedItems(); err != nil {
						t.Errorf("RemoveAllIndexedItems: %v", err)
					}
				},
			},
		}}
	}, nsgotest.SearchIndex())

	if !canIndex {
		t.Fatal("Env.CanIndexItems() = false with nsgotest.SearchIndex()")
	}
	app.Press("id:index")
	items := app.IndexedItems()
	if len(items) != 2 || items[0].ID != "srv-prod" || !slices.Equal(items[0].Keywords, []string{"prod", "api"}) {
		t.Fatalf("IndexedItems = %+v", items)
	}

	app.OpenIndexedItem("srv-prod")
	if !slices.Equal(opened, []string{"myapp://servers/prod"}) {
		t.Fatalf("opened links = %v, want [myapp://servers/prod]", opened)
	}

	app.Press("id:remove")
	if got := app.IndexedItems(); len(got) != 1 || got[0].ID != "srv-prod" {
		t.Fatalf("after remove IndexedItems = %+v", got)
	}

	app.Press("id:clear")
	if got := app.IndexedItems(); len(got) != 0 {
		t.Fatalf("after clear IndexedItems = %+v", got)
	}
}

func TestAppShortcutsStaticAndDynamic(t *testing.T) {
	var opened []string
	var canSet bool
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		canSet = cx.Env().CanSetShortcuts()
		cx.OnOpenLinks(func(links []string) {
			opened = append(opened, links...)
		})
		return core.View{Children: []core.Node{
			core.View{
				TestID: "set",
				Style:  core.Style{Height: core.Pt(40)},
				OnPress: func(core.PressEvent) {
					if err := core.SetShortcuts(
						core.Shortcut{ID: "recent", Title: "Recent Project", Subtitle: "nsgo", Icon: "folder", Link: "myapp://projects/nsgo"},
					); err != nil {
						t.Errorf("SetShortcuts: %v", err)
					}
				},
			},
			core.View{
				TestID: "clear",
				Style:  core.Style{Height: core.Pt(40)},
				OnPress: func(core.PressEvent) {
					if err := core.SetShortcuts(); err != nil {
						t.Errorf("SetShortcuts clear: %v", err)
					}
				},
			},
		}}
	}, nsgotest.AppShortcuts(core.Shortcut{ID: "new", Title: "New Note", Icon: "square.and.pencil", Link: "myapp://notes/new"}))

	if !canSet {
		t.Fatal("Env.CanSetShortcuts() = false with nsgotest.AppShortcuts()")
	}

	// Static shortcut works even before dynamic shortcuts are set.
	app.OpenShortcut("new")
	if !slices.Equal(opened, []string{"myapp://notes/new"}) {
		t.Fatalf("opened = %v, want [myapp://notes/new]", opened)
	}

	app.Press("id:set")
	if got := app.Shortcuts(); len(got) != 1 || got[0].ID != "recent" || got[0].Link != "myapp://projects/nsgo" {
		t.Fatalf("Shortcuts = %+v", got)
	}
	app.OpenShortcut("recent")
	if !slices.Equal(opened, []string{"myapp://notes/new", "myapp://projects/nsgo"}) {
		t.Fatalf("opened = %v", opened)
	}

	// Clearing dynamic shortcuts leaves static shortcuts intact.
	app.Press("id:clear")
	if got := app.Shortcuts(); len(got) != 0 {
		t.Fatalf("after clear Shortcuts = %+v", got)
	}
	app.OpenShortcut("new")
	if len(opened) != 3 || opened[2] != "myapp://notes/new" {
		t.Fatalf("static shortcut after clear opened = %v", opened)
	}
}
