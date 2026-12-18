package textview_test

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/base/textview"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// A link shows its title and where it goes while the pointer rests on it,
// and its press reports the modifier keys held.
func TestLinkShowsWhereItGoesAndReportsModifiers(t *testing.T) {
	var pressed []textview.LinkPressEvent
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return textview.TextView{Markdown: "[Docs](https://nsgo.dev/guide \"The guide\") and more",
			Styles:      textview.Styles{textview.PartRoot: {FontSize: 10, LineHeight: 20}},
			OnLinkPress: func(e textview.LinkPressEvent) { pressed = append(pressed, e) },
			LinkHint: func(h base.LinkHint) core.Node {
				return core.Text{Content: h.Title + "|" + h.Head + "|" + h.Rest, TestID: "hint"}
			}}
	}, nsgotest.Environment(core.Environment{Idiom: core.IdiomDesktop}))
	app.HoverAt("text:Docs and more", core.Point{X: 3, Y: 10})
	app.Advance(600 * time.Millisecond)
	if got := app.Find("id:hint").Text; got != "The guide|https://nsgo.dev|/guide" {
		t.Fatalf("hint %q", got)
	}
	app.PressAtWith("text:Docs and more", core.Point{X: 3, Y: 10}, core.Modifiers{Platform: true})
	app.PressAt("text:Docs and more", core.Point{X: 3, Y: 10})
	if len(pressed) != 2 || pressed[0].URL != "https://nsgo.dev/guide" || !pressed[0].Modifiers.Platform || pressed[1].Modifiers.Platform {
		t.Fatalf("pressed %+v, want a Command-press then a plain one", pressed)
	}
}

// An image in a link shows where the link goes too.
func TestLinkedImageShowsWhereItGoes(t *testing.T) {
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return textview.TextView{Markdown: "[![Logo](logo.png)](https://nsgo.dev/)",
			Styles:   textview.Styles{textview.PartImage: {Width: core.Pt(40), Height: core.Pt(40)}},
			LinkHint: func(h base.LinkHint) core.Node { return core.Text{Content: h.Head + "|" + h.Rest, TestID: "hint"} }}
	}, nsgotest.Environment(core.Environment{Idiom: core.IdiomDesktop}))
	app.Hover("label:Logo")
	app.Advance(600 * time.Millisecond)
	if got := app.Find("id:hint").Text; got != "https://nsgo.dev|/" {
		t.Fatalf("hint %q", got)
	}
}
