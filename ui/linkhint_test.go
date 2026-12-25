package ui

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
)

// A Link shows its title and where it goes in the tooltip's look, the
// host whole beside a path that gives way, and its press reports the
// modifier keys held.
func TestLinkShowsWhereItGoes(t *testing.T) {
	var pressed core.PressEvent
	app, p := start(t, core.Environment{Idiom: core.IdiomDesktop}, func(cx *core.Scope) core.Node {
		return Link{Text: "Docs", Title: "The guide", Href: "https://nsgo.dev/guide", OpenWith: base.LinkOpenApp, TestID: "link",
			OnPress: func(e core.PressEvent) { pressed = e }}
	})
	app.Hover("id:link")
	app.Advance(600 * time.Millisecond)
	if got := app.Find("id:link-hint-title").Text; got != "The guide" {
		t.Errorf("title %q", got)
	}
	url := app.Find("id:link-hint-url")
	if len(url.Children) != 2 || url.Children[0].Text != "https://nsgo.dev" || url.Children[1].Text != "/guide" {
		t.Fatalf("destination %+v", url.Children)
	}
	if url.Children[0].TextStyle.Color == p.Text {
		t.Error("the destination is in the text's color, not on the tooltip's")
	}
	app.PressWith("id:link", core.Modifiers{Platform: true})
	if !pressed.Modifiers.Platform {
		t.Errorf("press %+v, want the Command key held", pressed)
	}
}
