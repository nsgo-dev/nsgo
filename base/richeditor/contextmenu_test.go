package richeditor_test

import (
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/base/richeditor"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/i18n"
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

func TestRightClickOpensTheEditMenuOnTheWeb(t *testing.T) {
	for _, tc := range []struct {
		name string
		env  core.Environment
	}{
		{"web-desktop", core.Environment{OS: core.OSWeb, Idiom: core.IdiomDesktop}},
		{"web-tablet", core.Environment{OS: core.OSWeb, Idiom: core.IdiomTablet}},
		{"web-simulated-ipad", core.Environment{OS: core.OSIOS, Idiom: core.IdiomTablet, Simulated: true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := session(t, "one two three\n")
			app := nsgotest.Start(t, view(s), nsgotest.Environment(tc.env))
			app.Settle()

			if !app.Find("role:textbox").Events.Has(nsgotest.EventContextMenu) {
				t.Fatal("hidden sink does not take context menus on the web")
			}

			// Select "two" programmatically so both desktop and touch idioms start identically.
			app.Post(func() {
				s.Dispatch(s.State().Tr().SetSelection(richeditor.TextSelectionAt(s.State().Doc, 5, 8)))
			})
			app.Settle()

			two := contentPoint(t, app, s, 6)
			origin := app.Find("id:rich-editor-content").Bounds().Origin
			app.RightClickAt("id:rich-editor-content", two)
			if got := selected(s); got != "two" {
				t.Fatalf("right click inside selection left %q", got)
			}
			if got := popupLabels(app); !slices.Equal(got, []string{"Cut", "Copy", "Paste", "-", "Select All"}) {
				t.Fatalf("menu = %v", got)
			}
			wantAt := core.Point{X: origin.X + two.X, Y: origin.Y + two.Y}
			if math.Abs(float64(app.PopupAt.X-wantAt.X)) > 1 || math.Abs(float64(app.PopupAt.Y-wantAt.Y)) > 1 {
				t.Fatalf("PopupAt = %+v, want %+v", app.PopupAt, wantAt)
			}

			// Dismissing leaves the document and selection unchanged.
			app.ClosePopup()
			if app.PopupMenu != nil {
				t.Fatalf("menu stayed open after dismiss: %v", popupLabels(app))
			}
			if got := selected(s); got != "two" || s.Text() != "one two three" {
				t.Fatalf("after dismiss: selected=%q text=%q", got, s.Text())
			}

			// Cut and undo work through the web popup menu.
			app.RightClickAt("id:rich-editor-content", two)
			app.ChoosePopup("Cut")
			if app.Clipboard != "two" || s.Text() != "one  three" {
				t.Fatalf("after Cut: clipboard=%q text=%q", app.Clipboard, s.Text())
			}
			if !s.Run(richeditor.Undo) || s.Text() != "one two three" {
				t.Fatalf("undo after Cut left %q", s.Text())
			}

			// Clicking outside selection moves caret and offers Paste + Select All.
			app.RightClickAt("id:rich-editor-content", contentPoint(t, app, s, 2))
			if sel := s.State().Selection; !sel.Empty() || sel.Head() != 2 {
				t.Fatalf("right click outside selection left %+v", sel)
			}
			if got := popupLabels(app); !slices.Equal(got, []string{"Paste", "-", "Select All"}) {
				t.Fatalf("caret menu = %v", got)
			}
			app.ChoosePopup("Select All")
			if got := selected(s); got != "one two three" {
				t.Fatalf("after Select All: selected=%q", got)
			}

			app.Clipboard = "web-pasted"
			app.RightClickAt("id:rich-editor-content", two)
			app.ChoosePopup("Paste")
			if got := s.Text(); got != "web-pasted" {
				t.Fatalf("after Paste: text=%q, want web-pasted", got)
			}
		})
	}
}

func TestRightClickOnIPadPointerOpensEditMenu(t *testing.T) {
	ipad := nsgotest.Environment(core.Environment{OS: core.OSIOS, Idiom: core.IdiomTablet})
	s := session(t, "one two three\n")
	app := nsgotest.Start(t, view(s), ipad)
	app.Settle()

	// The hidden sink keeps EventContextMenu off on iOS so UIEditMenuInteraction stays intact.
	if app.Find("role:textbox").Events.Has(nsgotest.EventContextMenu) {
		t.Fatal("hidden sink on iPad unexpectedly set EventContextMenu")
	}
	if !app.Find("id:rich-editor-content").Events.Has(nsgotest.EventContextMenu) {
		t.Fatal("content on iPad does not listen for pointer secondary clicks")
	}

	// Right-click at a caret places it and opens the system edit menu.
	app.Clipboard = "clip"
	app.RightClickAt("id:rich-editor-content", contentPoint(t, app, s, 2))
	if sel := s.State().Selection; !sel.Empty() || sel.Head() != 2 {
		t.Fatalf("caret after right click = %+v, want 2", sel)
	}
	if app.EditMenu == nil {
		t.Fatal("iPad right click did not open EditMenu")
	}
	if app.PopupMenu != nil {
		t.Fatalf("iPad right click opened PopupMenu instead of EditMenu: %v", popupLabels(app))
	}
	if got := app.EditMenuItems(); !slices.Equal(got, []string{"Paste", "Select All"}) {
		t.Fatalf("iPad caret EditMenuItems = %v, want [Paste Select All]", got)
	}

	// Select "two" and right-click inside it: keeps selection and offers Cut/Copy/Paste/Select All.
	app.Post(func() {
		s.Dispatch(s.State().Tr().SetSelection(richeditor.TextSelectionAt(s.State().Doc, 5, 8)))
	})
	app.Settle()
	two := contentPoint(t, app, s, 6)
	app.RightClickAt("id:rich-editor-content", two)
	if got := selected(s); got != "two" {
		t.Fatalf("iPad right click inside selection left %q", got)
	}
	if got := app.EditMenuItems(); !slices.Equal(got, []string{"Cut", "Copy", "Paste", "Select All"}) {
		t.Fatalf("iPad selection EditMenuItems = %v", got)
	}
	app.ChooseEditAction(core.EditCut)
	if app.Clipboard != "two" || s.Text() != "one  three" {
		t.Fatalf("after iPad Cut: clipboard=%q text=%q", app.Clipboard, s.Text())
	}
	if !s.Run(richeditor.Undo) || s.Text() != "one two three" {
		t.Fatalf("undo after iPad Cut left %q", s.Text())
	}

	// Select All then Paste replaces the whole document.
	app.RightClickAt("id:rich-editor-content", two)
	app.ChooseEditAction(core.EditSelectAll)
	if got := selected(s); got != "one two three" {
		t.Fatalf("after iPad Select All: selected=%q", got)
	}
	app.Clipboard = "ipad-pasted"
	app.ChooseEditAction(core.EditPaste)
	if got := s.Text(); got != "ipad-pasted" {
		t.Fatalf("after iPad Paste: text=%q, want ipad-pasted", got)
	}

	// Read-only iPad editor offers only Select All (and Copy once selected).
	s.SetEditable(false)
	app.Settle()
	app.RightClickAt("id:rich-editor-content", contentPoint(t, app, s, 2))
	if got := app.EditMenuItems(); !slices.Equal(got, []string{"Select All"}) {
		t.Fatalf("read-only iPad caret EditMenuItems = %v, want [Select All]", got)
	}
	app.ChooseEditAction(core.EditSelectAll)
	if got := app.EditMenuItems(); !slices.Equal(got, []string{"Copy"}) {
		t.Fatalf("read-only iPad all-selected EditMenuItems = %v, want [Copy]", got)
	}
}

func TestRightClickOnIPadOpensEnclosingContextMenu(t *testing.T) {
	s := session(t, "one two three\n")
	opened := 0
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return base.ContextMenu{OnOpen: func() { opened++ }, Trigger: view(s)(cx),
			Children: []core.Node{base.MenuItem{Children: []core.Node{core.Text{Content: "Mine"}}}}}
	}, nsgotest.Environment(core.Environment{OS: core.OSIOS, Idiom: core.IdiomTablet}))
	app.Settle()

	app.RightClickAt("id:rich-editor-content", contentPoint(t, app, s, 6))
	if opened != 1 {
		t.Fatalf("enclosing ContextMenu opened %d times, want 1", opened)
	}
	if app.EditMenu != nil {
		t.Fatalf("iPad editor opened EditMenu alongside enclosing ContextMenu: %+v", app.EditMenu)
	}
}

func TestRightClickNotWiredOnTVWithoutAppMenu(t *testing.T) {
	s := session(t, "one two three\n")
	app := nsgotest.Start(t, view(s), nsgotest.Environment(core.Environment{OS: core.OSIOS, Idiom: core.IdiomTV}))
	app.Settle()
	if app.Find("id:rich-editor-content").Events.Has(nsgotest.EventContextMenu) {
		t.Fatal("content listens for context menu on tvOS without an enclosing menu")
	}
}

func TestMenuKeyAndShiftF10OpenEditMenuAtCaretOnWindowsAndLinux(t *testing.T) {
	for _, tc := range []struct {
		name string
		os   core.OS
		keys []string
	}{
		{"windows", core.OSWindows, []string{"contextmenu", "shift+f10"}},
		{"linux", core.OSLinux, []string{"contextmenu", "shift+f10"}},
		{"macos", core.OSMacOS, []string{"ctrl+enter"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, key := range tc.keys {
				t.Run(key, func(t *testing.T) {
					s := session(t, "one two three\n")
					var ref richeditor.Ref
					app := nsgotest.Start(t, view(s, func(v *richeditor.View) {
						v.Ref = &ref
						v.AutoFocus = true
					}), nsgotest.Environment(core.Environment{OS: tc.os, Idiom: core.IdiomDesktop}))
					app.Settle()

					// The hidden sink owns EventContextMenu so the OS never opens a native menu on it.
					if !app.Find("role:textbox").Events.Has(nsgotest.EventContextMenu) {
						t.Fatal("hidden sink does not take EventContextMenu")
					}

					// Place caret inside "two" and open with keyboard.
					app.Post(func() {
						s.Dispatch(s.State().Tr().SetSelection(richeditor.TextSelectionAt(s.State().Doc, 6, 6)))
					})
					app.Settle()
					caretBox := ref.PageBounds(6)
					app.Key(key)
					if got := popupLabels(app); !slices.Equal(got, []string{"Paste", "-", "Select All"}) {
						t.Fatalf("caret menu = %v", got)
					}
					wantAt := core.Point{X: caretBox.Origin.X, Y: caretBox.Origin.Y + caretBox.Size.Height}
					if math.Abs(float64(app.PopupAt.X-wantAt.X)) > 1 || math.Abs(float64(app.PopupAt.Y-wantAt.Y)) > 1 {
						t.Fatalf("PopupAt = %+v, want caret bottom %+v", app.PopupAt, wantAt)
					}
					if sel := s.State().Selection; !sel.Empty() || sel.Head() != 6 {
						t.Fatalf("keyboard menu changed caret to %+v", sel)
					}
					app.ClosePopup()

					// With a non-empty selection, keep it intact and offer Cut/Copy/Paste/Select All.
					app.Post(func() {
						s.Dispatch(s.State().Tr().SetSelection(richeditor.TextSelectionAt(s.State().Doc, 5, 8)))
					})
					app.Settle()
					headBox := ref.PageBounds(8)
					app.Key(key)
					if got := selected(s); got != "two" {
						t.Fatalf("keyboard menu altered selection to %q", got)
					}
					if got := popupLabels(app); !slices.Equal(got, []string{"Cut", "Copy", "Paste", "-", "Select All"}) {
						t.Fatalf("selection menu = %v", got)
					}
					wantHead := core.Point{X: headBox.Origin.X, Y: headBox.Origin.Y + headBox.Size.Height}
					if math.Abs(float64(app.PopupAt.X-wantHead.X)) > 1 || math.Abs(float64(app.PopupAt.Y-wantHead.Y)) > 1 {
						t.Fatalf("selection PopupAt = %+v, want head bottom %+v", app.PopupAt, wantHead)
					}
					app.ChoosePopup("Cut")
					if app.Clipboard != "two" || s.Text() != "one  three" {
						t.Fatalf("after Cut: clipboard=%q text=%q", app.Clipboard, s.Text())
					}
					if !s.Run(richeditor.Undo) || s.Text() != "one two three" {
						t.Fatalf("undo after Cut left %q", s.Text())
					}

					// Select All via keyboard menu, then Paste replaces the document.
					app.Key(key)
					app.ChoosePopup("Select All")
					if got := selected(s); got != "one two three" {
						t.Fatalf("after Select All: selected=%q", got)
					}
					app.Key(key)
					if got := popupLabels(app); !slices.Equal(got, []string{"Cut", "Copy", "Paste"}) {
						t.Fatalf("all-selected menu = %v", got)
					}
					app.Clipboard = "key-pasted"
					app.ChoosePopup("Paste")
					if got := s.Text(); got != "key-pasted" {
						t.Fatalf("after Paste: text=%q, want key-pasted", got)
					}

					// Read-only editor offers only Select All / Copy.
					s.SetEditable(false)
					app.Settle()
					app.Key(key)
					if got := popupLabels(app); !slices.Equal(got, []string{"Select All"}) {
						t.Fatalf("read-only caret menu = %v", got)
					}
					app.ChoosePopup("Select All")
					app.Key(key)
					if got := popupLabels(app); !slices.Equal(got, []string{"Copy"}) {
						t.Fatalf("read-only all-selected menu = %v", got)
					}
					app.ClosePopup()
				})
			}
		})
	}
}

func TestMenuKeyOpensEnclosingContextMenuAtCaret(t *testing.T) {
	for _, os := range []core.OS{core.OSWindows, core.OSLinux} {
		t.Run(string(os), func(t *testing.T) {
			s := session(t, "one two three\n")
			opened := 0
			app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
				return base.ContextMenu{
					OnOpen:  func() { opened++ },
					Trigger: view(s, func(v *richeditor.View) { v.AutoFocus = true })(cx),
					Children: []core.Node{
						base.MenuItem{TestID: "mine", Children: []core.Node{core.Text{Content: "Mine"}}},
					},
				}
			}, nsgotest.Environment(core.Environment{OS: os, Idiom: core.IdiomDesktop}))
			app.Settle()

			app.Key("shift+f10")
			if opened != 1 {
				t.Fatalf("enclosing ContextMenu opened %d times, want 1", opened)
			}
			if app.PopupMenu != nil {
				t.Fatalf("editor opened its own PopupMenu alongside enclosing ContextMenu: %v", popupLabels(app))
			}
		})
	}
}

func TestMenuKeyClampsOffscreenCaretIntoViewport(t *testing.T) {
	lines := strings.Repeat("line of text\n\n", 40)
	s := session(t, lines)
	app := nsgotest.Start(t, view(s, func(v *richeditor.View) {
		v.AutoFocus = true
		v.Style = core.Style{Width: core.Pt(300), Height: core.Pt(100)}
	}), nsgotest.Environment(core.Environment{OS: core.OSLinux, Idiom: core.IdiomDesktop}))
	app.Settle()

	// Caret stays near the top while the scroll view moves down past it.
	app.ScrollTo("id:rich-editor-scroll", core.Point{Y: 400})
	app.Settle()
	scrollBounds := app.Find("id:rich-editor-scroll").Bounds()
	app.Key("shift+f10")
	if len(app.PopupMenu) == 0 {
		t.Fatal("shift+f10 did not open menu with offscreen caret")
	}
	if app.PopupAt.Y < scrollBounds.Origin.Y || app.PopupAt.Y > scrollBounds.Origin.Y+scrollBounds.Size.Height+40 {
		t.Fatalf("PopupAt.Y = %v outside viewport [%v, %v]", app.PopupAt.Y, scrollBounds.Origin.Y, scrollBounds.Origin.Y+scrollBounds.Size.Height)
	}
}

func TestEditMenuLocalization(t *testing.T) {
	i18n.SetApp(i18n.NewCatalog("en", "zh-Hans"))
	t.Cleanup(func() { i18n.SetApp(nil) })

	for _, tc := range []struct {
		name string
		env  core.Environment
		open func(app *nsgotest.App, s *richeditor.Session)
	}{
		{
			name: "web-right-click",
			env:  core.Environment{OS: core.OSWeb, Idiom: core.IdiomDesktop, Locale: "zh-Hans"},
			open: func(app *nsgotest.App, s *richeditor.Session) {
				app.RightClickAt("id:rich-editor-content", contentPoint(t, app, s, 6))
			},
		},
		{
			name: "windows-shift-f10",
			env:  core.Environment{OS: core.OSWindows, Idiom: core.IdiomDesktop, Locale: "zh-Hans"},
			open: func(app *nsgotest.App, _ *richeditor.Session) {
				app.Key("shift+f10")
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := session(t, "one two three\n")
			app := nsgotest.Start(t, view(s, func(v *richeditor.View) { v.AutoFocus = true }),
				nsgotest.Environment(tc.env))
			app.Settle()

			app.Post(func() {
				s.Dispatch(s.State().Tr().SetSelection(richeditor.TextSelectionAt(s.State().Doc, 5, 8)))
			})
			app.Settle()
			tc.open(app, s)
			if got := popupLabels(app); !slices.Equal(got, []string{"剪切", "复制", "粘贴", "-", "全选"}) {
				t.Fatalf("zh-Hans menu = %v", got)
			}
		})
	}
}

func TestMenuKeyOnNonTextSelections(t *testing.T) {
	s := session(t, "| a | b |\n| --- | --- |\n| c | d |\n")
	app := nsgotest.Start(t, view(s, func(v *richeditor.View) { v.AutoFocus = true }),
		nsgotest.Environment(core.Environment{OS: core.OSWindows, Idiom: core.IdiomDesktop}))
	app.Settle()

	// CellSelection keeps the selected cells and opens Cut/Copy/Paste/Select All.
	doc := s.State().Doc
	first := 2
	app.Post(func() {
		s.Run(richeditor.SetCellSelection(first, first+doc.Child(0).Child(0).Child(0).NodeSize()))
	})
	app.Settle()
	app.Key("shift+f10")
	if _, ok := s.State().Selection.(*richeditor.CellSelection); !ok {
		t.Fatalf("shift+f10 on CellSelection left %T", s.State().Selection)
	}
	if got := popupLabels(app); !slices.Equal(got, []string{"Cut", "Copy", "Paste", "-", "Select All"}) {
		t.Fatalf("CellSelection menu = %v", got)
	}
	app.ClosePopup()

	// GapCursor before the table opens Paste + Select All at the gap without crashing.
	app.Post(func() {
		s.Dispatch(s.State().Tr().SetSelection(richeditor.NewGapCursor(s.State().Doc.Resolve(0))))
	})
	app.Settle()
	app.Key("contextmenu")
	if _, ok := s.State().Selection.(*richeditor.GapCursor); !ok {
		t.Fatalf("contextmenu on GapCursor left %T", s.State().Selection)
	}
	if got := popupLabels(app); !slices.Equal(got, []string{"Paste", "-", "Select All"}) {
		t.Fatalf("GapCursor menu = %v", got)
	}
	app.ClosePopup()
}

func TestRightClickKeepsACellSelectionOnAnyOfItsCells(t *testing.T) {
	for _, tc := range []struct {
		name string
		env  core.Environment
		ios  bool
	}{
		{"desktop", core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}, false},
		{"web", core.Environment{OS: core.OSWeb, Idiom: core.IdiomDesktop}, false},
		{"ipad", core.Environment{OS: core.OSIOS, Idiom: core.IdiomTablet}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := session(t, "| a | b |\n| --- | --- |\n| c | d |\n")
			app := nsgotest.Start(t, view(s), nsgotest.Environment(tc.env))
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
			if tc.ios {
				app.Clipboard = "cell"
				if got := app.EditMenuItems(); !slices.Equal(got, []string{"Cut", "Copy", "Paste", "Select All"}) {
					t.Fatalf("iPad menu on a selected cell = %v", got)
				}
			} else if got := popupLabels(app); !slices.Equal(got, []string{"Cut", "Copy", "Paste", "-", "Select All"}) {
				t.Fatalf("menu on a selected cell = %v", got)
			}
		})
	}
}
