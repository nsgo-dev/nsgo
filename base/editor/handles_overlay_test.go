package editor

import (
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestTouchHandlesDrawAboveScrollClipAndHideOffscreen(t *testing.T) {
	if nsgotest.Target() != "" {
		t.Skip("headless unit test")
	}
	var ref Ref
	app := nsgotest.Start(t, func(*core.Scope) core.Node {
		return core.View{Style: core.Style{Padding: core.Edges{Top: 40}}, Children: []core.Node{
			Editor{
				Ref:           &ref,
				DefaultValue:  "alpha beta gamma\n" + strings.Repeat("line\n", 40),
				ReadOnly:      true,
				NoLineNumbers: true,
				Style:         core.Style{Width: core.Pt(320), Height: core.Pt(200), FontSize: 14},
			},
		}}
	}, nsgotest.Environment(core.Environment{OS: core.OSIOS, Idiom: core.IdiomPhone}))

	e := ref.e
	app.Post(func() {
		e.longPress(core.Point{X: core.Points(8.5 * e.charW), Y: core.Points(0.5 * e.lh)})
	})
	app.Settle()

	scroll := app.Find("id:editor-scroll").Bounds()
	startView := app.Find("id:selection-handle-start")
	for p := startView; p != nil; p = p.Parent {
		if p.Kind == nsgotest.KindScroll {
			t.Fatal("start handle is inside the scroll view, which clips it")
		}
	}
	start := startView.Bounds()
	if start.Origin.Y >= scroll.Origin.Y {
		t.Fatalf("start handle top %v is not above the scroll viewport top %v", start.Origin.Y, scroll.Origin.Y)
	}

	app.ScrollTo("id:editor-scroll", core.Point{Y: 500})
	app.Settle()
	if got := app.FindMounted("id:selection-handle-start").Style.Opacity; got != 0 {
		t.Fatalf("start handle opacity after scrolling its caret out of view = %v, want 0", got)
	}
	app.ScrollTo("id:editor-scroll", core.Point{})
	app.Settle()
	if got := app.Find("id:selection-handle-start").Style.Opacity; got != 1 {
		t.Fatalf("start handle opacity after scrolling its caret back = %v, want 1", got)
	}
}

func TestTouchHandleMovesWithAScrollingPage(t *testing.T) {
	if nsgotest.Target() != "" {
		t.Skip("headless unit test")
	}
	var ref Ref
	var page core.Ref
	app := nsgotest.Start(t, func(*core.Scope) core.Node {
		return core.Scroll{Ref: &page, Style: core.Style{Height: core.Pt(320)}, Children: []core.Node{
			Editor{
				Ref:           &ref,
				DefaultValue:  "alpha beta gamma\nsecond line\n",
				ReadOnly:      true,
				NoLineNumbers: true,
				Style:         core.Style{Width: core.Pt(320), Height: core.Pt(300), FontSize: 14},
			},
			core.View{Style: core.Style{Height: core.Pt(400)}},
		}}
	}, nsgotest.Environment(core.Environment{OS: core.OSIOS, Idiom: core.IdiomPhone}))

	e := ref.e
	app.Post(func() {
		e.longPress(core.Point{X: core.Points(8.5 * e.charW), Y: core.Points(0.5 * e.lh)})
	})
	app.Settle()
	before := app.Find("id:selection-handle-end").Bounds()
	app.Post(func() { page.ScrollTo(core.Point{Y: 60}, false) })
	app.Settle()
	after := app.Find("id:selection-handle-end").Bounds()
	if moved := before.Origin.Y - after.Origin.Y; moved != 60 {
		t.Fatalf("handle moved %v when the page scrolled 60, want 60", moved)
	}
}
