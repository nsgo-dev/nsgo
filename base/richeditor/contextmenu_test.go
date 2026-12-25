package richeditor_test

import (
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/base/richeditor"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func popupLabels(app *nsgotest.App) []string {
	var got []string
	for _, it := range app.PopupMenu {
		if it.Separator {
			got = append(got, "-")
			continue
		}
		got = append(got, it.Label)
	}
	return got
}

func TestRightClickKeepsSelectionAndRunsTheMenu(t *testing.T) {
	s := session(t, "one two three\n")
	app := nsgotest.Start(t, view(s), desktop())
	app.Settle()

	two := contentPoint(t, app, s, 6)
	app.PressAt("id:rich-editor-content", two)
	app.PressAt("id:rich-editor-content", two)
	if got := selected(s); got != "two" {
		t.Fatalf("selected %q, want two", got)
	}

	// Inside the selection: it stays, and Cut and Copy act on it.
	app.RightClickAt("id:rich-editor-content", two)
	if got := selected(s); got != "two" {
		t.Fatalf("right click inside the selection left %q selected", got)
	}
	if got := popupLabels(app); !slices.Equal(got, []string{"Cut", "Copy", "Paste", "-", "Select All"}) {
		t.Fatalf("menu = %v", got)
	}
	app.ChoosePopup("Copy")
	if app.Clipboard != "two" || s.Text() != "one two three" {
		t.Fatalf("after Copy: clipboard=%q text=%q", app.Clipboard, s.Text())
	}

	app.RightClickAt("id:rich-editor-content", two)
	app.ChoosePopup("Cut")
	if app.Clipboard != "two" || s.Text() != "one  three" {
		t.Fatalf("after Cut: clipboard=%q text=%q", app.Clipboard, s.Text())
	}
	if !s.Run(richeditor.Undo) || s.Text() != "one two three" {
		t.Fatalf("undo after Cut left %q", s.Text())
	}

	// Elsewhere: the caret moves there, and only Paste and Select All apply.
	app.RightClickAt("id:rich-editor-content", contentPoint(t, app, s, 2))
	if sel := s.State().Selection; !sel.Empty() || sel.Head() != 2 {
		t.Fatalf("right click outside the selection left %+v", sel)
	}
	if got := popupLabels(app); !slices.Equal(got, []string{"Paste", "-", "Select All"}) {
		t.Fatalf("menu at the caret = %v", got)
	}
	app.ChoosePopup("Select All")
	if got := selected(s); got != "one two three" {
		t.Fatalf("after Select All: selected %q", got)
	}

	// Everything selected: no Select All, and Paste replaces it.
	app.RightClickAt("id:rich-editor-content", two)
	if got := popupLabels(app); !slices.Equal(got, []string{"Cut", "Copy", "Paste"}) {
		t.Fatalf("menu with everything selected = %v", got)
	}
	app.Clipboard = "replaced"
	app.ChoosePopup("Paste")
	if got := s.Text(); got != "replaced" {
		t.Fatalf("after Paste: text=%q, want replaced", got)
	}
}

func TestRightClickInAReadOnlyEditor(t *testing.T) {
	s := session(t, "one two three\n")
	s.SetEditable(false)
	app := nsgotest.Start(t, view(s), desktop())
	app.Settle()

	app.RightClickAt("id:rich-editor-content", contentPoint(t, app, s, 2))
	if got := popupLabels(app); !slices.Equal(got, []string{"Select All"}) {
		t.Fatalf("read-only menu at the caret = %v", got)
	}
	app.ChoosePopup("Select All")
	app.RightClickAt("id:rich-editor-content", contentPoint(t, app, s, 6))
	if got := popupLabels(app); !slices.Equal(got, []string{"Copy"}) {
		t.Fatalf("read-only menu with everything selected = %v", got)
	}
}

func TestRightClickOpensTheAppsMenuAroundTheEditor(t *testing.T) {
	s := session(t, "one two three\n")
	opened := 0
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return base.ContextMenu{OnOpen: func() { opened++ }, Trigger: view(s)(cx),
			Children: []core.Node{base.MenuItem{Children: []core.Node{core.Text{Content: "Mine"}}}}}
	}, desktop())
	app.Settle()

	app.RightClickAt("id:rich-editor-content", contentPoint(t, app, s, 6))
	if opened != 1 {
		t.Fatalf("the app's menu opened %d times, want 1", opened)
	}
	if app.PopupMenu != nil {
		t.Fatalf("the editor opened its own menu too: %v", popupLabels(app))
	}
}

func TestRightClickLeavesTheBrowsersMenu(t *testing.T) {
	s := session(t, "one two three\n")
	app := nsgotest.Start(t, view(s), nsgotest.Environment(core.Environment{OS: core.OSWeb, Idiom: core.IdiomDesktop}))
	app.Settle()
	if app.Find("id:rich-editor-content").Events.Has(nsgotest.EventContextMenu) {
		t.Fatal("the content takes right clicks where the platform shows no context menu of its own")
	}
}

func TestRightClickKeepsACellSelectionOnAnyOfItsCells(t *testing.T) {
	s := session(t, "| a | b |\n| --- | --- |\n| c | d |\n")
	app := nsgotest.Start(t, view(s), desktop())
	app.Settle()

	// The anchor is a's cell and the head b's, so b's range comes first.
	doc := s.State().Doc
	first := 2
	s.Run(richeditor.SetCellSelection(first, first+doc.Child(0).Child(0).Child(0).NodeSize()))
	app.Settle()
	app.RightClickAt("id:rich-editor-content", contentPoint(t, app, s, first+2))
	if _, ok := s.State().Selection.(*richeditor.CellSelection); !ok {
		t.Fatalf("right click on a selected cell left %T", s.State().Selection)
	}
	if got := popupLabels(app); !slices.Equal(got, []string{"Cut", "Copy", "Paste", "-", "Select All"}) {
		t.Fatalf("menu on a selected cell = %v", got)
	}
}
