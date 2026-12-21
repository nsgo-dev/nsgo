package textview_test

import (
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/base/textview"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

var desktop = nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop})

func popupLabels(app *nsgotest.App) []string {
	var out []string
	for _, it := range app.PopupMenu {
		out = append(out, it.Label)
	}
	return out
}

// A secondary click on a link, inside its formatting too, opens its menu:
// Open Link does what a press does, and Copy Link copies its URL.
func TestLinkMenuOpensAndCopiesTheLink(t *testing.T) {
	var pressed []string
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return textview.TextView{Markdown: "[**Docs**](https://nsgo.dev/guide) and more",
			Styles:      textview.Styles{textview.PartRoot: {FontSize: 10, LineHeight: 20}},
			OnLinkPress: func(e textview.LinkPressEvent) { pressed = append(pressed, e.URL) }}
	}, desktop)
	app.RightClickAt("text:Docs and more", core.Point{X: 3, Y: 10})
	if got := popupLabels(app); !slices.Equal(got, []string{"Open Link", "Copy Link"}) {
		t.Fatalf("menu %q", got)
	}
	app.ChoosePopup("Copy Link")
	if app.Clipboard != "https://nsgo.dev/guide" {
		t.Fatalf("clipboard %q", app.Clipboard)
	}
	app.RightClickAt("text:Docs and more", core.Point{X: 3, Y: 10})
	app.ChoosePopup("Open Link")
	if !slices.Equal(pressed, []string{"https://nsgo.dev/guide"}) {
		t.Fatalf("pressed %q", pressed)
	}
}

// Without a press that does anything, the menu only copies; LinkMenu gets
// the link's URL and the built-in items, and returns the menu.
func TestLinkMenuTakesTheAppsItems(t *testing.T) {
	var chosen string
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return textview.TextView{Markdown: "[Docs](https://nsgo.dev/)",
			LinkMenu: func(url string, items []core.MenuItem) []core.MenuItem {
				if got := len(items); got != 1 || items[0].Label != "Copy Link" {
					t.Errorf("built-in items %+v, want Copy Link alone", items)
				}
				return append(items, core.MenuItem{Label: "Share", OnSelect: func() { chosen = url }})
			}}
	}, desktop)
	app.RightClick("text:Docs")
	if got := popupLabels(app); !slices.Equal(got, []string{"Copy Link", "Share"}) {
		t.Fatalf("menu %q", got)
	}
	app.ChoosePopup("Share")
	if chosen != "https://nsgo.dev/" {
		t.Fatalf("chosen %q", chosen)
	}
}

// A link to a blank URL, text outside links, and a link whose LinkMenu
// returns nil leave secondary clicks to the platform.
func TestLinkMenuSkipsBlankLinks(t *testing.T) {
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return core.View{Children: []core.Node{
			textview.TextView{Document: textview.Document{Blocks: []textview.Block{
				textview.Paragraph{Content: []textview.Inline{
					textview.Link{URL: "  ", Content: []textview.Inline{textview.Text{Text: "blank"}}},
					textview.Text{Text: " plain"},
				}},
			}}},
			textview.TextView{Markdown: "[none](https://nsgo.dev/)",
				LinkMenu: func(string, []core.MenuItem) []core.MenuItem { return nil }},
		}}
	}, desktop)
	for _, sel := range []string{"text:blank plain", "text:none"} {
		if v := app.Find(sel); v.Events.Has(driver.EventContextMenu) {
			t.Errorf("%s hears secondary clicks", sel)
		}
	}
}

// An image in a link, alone in its paragraph or in a line of text, has
// the link's menu; one outside links has none.
func TestLinkedImageHasTheLinksMenu(t *testing.T) {
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return textview.TextView{Markdown: "[![Logo](logo.png)](https://nsgo.dev/)\n\nSee [![Icon](icon.png)](https://nsgo.dev/icon) and ![Plain](plain.png) here",
			Styles: textview.Styles{textview.PartImage: {Width: core.Pt(40), Height: core.Pt(40)}}}
	}, desktop)
	for label, url := range map[string]string{"Logo": "https://nsgo.dev/", "Icon": "https://nsgo.dev/icon"} {
		app.RightClick("label:" + label)
		app.ChoosePopup("Copy Link")
		if app.Clipboard != url {
			t.Fatalf("%s: clipboard %q, want %q", label, app.Clipboard, url)
		}
	}
	for v := app.Find("label:Plain"); v != nil; v = v.Parent {
		if v.Events.Has(driver.EventContextMenu) {
			t.Fatalf("an image outside links hears secondary clicks")
		}
	}
}

// Where the platform shows no menu of its own, the click is the
// platform's.
func TestLinkMenuOnlyWherePopupMenusShow(t *testing.T) {
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return textview.TextView{Markdown: "[Docs](https://nsgo.dev/)"}
	}, nsgotest.Environment(core.Environment{OS: core.OSIOS, Idiom: core.IdiomPhone}))
	if app.Find("text:Docs").Events.Has(driver.EventContextMenu) {
		t.Fatal("a link on iOS hears secondary clicks")
	}
}
