package base_test

import (
	"math"
	"slices"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestScrollbarTouchDragVerticalAndHorizontalOnPhone(t *testing.T) {
	for _, tc := range []struct {
		name string
		env  core.Environment
	}{
		{"ios", core.Environment{OS: core.OSIOS, Idiom: core.IdiomPhone}},
		{"android", core.Environment{OS: core.OSAndroid, Idiom: core.IdiomPhone}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var vRef, hRef *core.Ref
			app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
				vRef, hRef = &core.Ref{}, &core.Ref{}
				return core.View{Style: core.Style{Width: core.Pt(390), Height: core.Pt(500)}, Children: []core.Node{
					core.View{Style: core.Style{Width: core.Pt(390), Height: core.Pt(240)}, Children: []core.Node{
						core.Scroll{
							Ref:           vRef,
							TestID:        "vscroll",
							HideIndicator: true,
							Style:         core.Style{FlexGrow: 1},
							Children:      []core.Node{core.View{Style: core.Style{Height: core.Pt(1440)}}},
						},
						base.Scrollbar{
							Scroll:     func() *core.Ref { return vRef },
							TestID:     "vbar",
							Mode:       func() base.ScrollbarMode { return base.ScrollbarAlways },
							Style:      core.Style{Position: core.Absolute, Top: core.Pt(0), Bottom: core.Pt(0), Right: core.Pt(0), Width: core.Pt(24)},
							ThumbStyle: core.Style{Background: core.RGB(0x222222)},
						},
					}},
					core.View{Style: core.Style{Width: core.Pt(390), Height: core.Pt(160)}, Children: []core.Node{
						core.Scroll{
							Ref:           hRef,
							TestID:        "hscroll",
							Horizontal:    true,
							HideIndicator: true,
							Style:         core.Style{FlexGrow: 1},
							Children:      []core.Node{core.View{Style: core.Style{Width: core.Pt(1950), Height: core.Pt(160)}}},
						},
						base.Scrollbar{
							Scroll:     func() *core.Ref { return hRef },
							Horizontal: true,
							TestID:     "hbar",
							Mode:       func() base.ScrollbarMode { return base.ScrollbarAlways },
							Style:      core.Style{Position: core.Absolute, Left: core.Pt(0), Right: core.Pt(0), Bottom: core.Pt(0), Height: core.Pt(24)},
							ThumbStyle: core.Style{Background: core.RGB(0x222222)},
						},
					}},
				}}
			}, nsgotest.Environment(tc.env), nsgotest.Size(390, 500))

			// Touch drag vertical thumb downward.
			vf := app.Touch("vbar", core.Point{X: 12, Y: 10})
			vf.Move(core.Point{X: 12, Y: 110})
			vf.Lift()
			if got := app.Find("vscroll").Offset.Y; got <= 400 {
				t.Fatalf("vertical scrollbar touch drag offset = %v, want > 400", got)
			}

			// Touch drag horizontal thumb rightward.
			hf := app.Touch("hbar", core.Point{X: 10, Y: 12})
			hf.Move(core.Point{X: 190, Y: 12})
			hf.Lift()
			if got := app.Find("hscroll").Offset.X; got <= 600 {
				t.Fatalf("horizontal scrollbar touch drag offset = %v, want > 600", got)
			}
		})
	}
}

// A theme's bar replaces the platform's indicator on phones, which shows
// where nothing replaces it.
func TestScrollbarThemeReplacesPhoneIndicator(t *testing.T) {
	list := func(cx *core.Scope) core.Node {
		return core.Scroll{
			TestID:   "list",
			Style:    core.Style{Width: core.Pt(390), Height: core.Pt(200)},
			Children: []core.Node{core.View{Style: core.Style{Height: core.Pt(1200)}}},
		}
	}
	themed := func(cx *core.Scope) core.Node {
		base.SetScrollbarTheme(cx, &base.ScrollbarTheme{
			Mode: base.ScrollbarAlways,
			Vertical: &base.ScrollbarLook{
				Style:      core.Style{Position: core.Absolute, Top: core.Pt(0), Bottom: core.Pt(0), Right: core.Pt(0), Width: core.Pt(16)},
				ThumbStyle: core.Style{Background: core.RGB(0x444444)},
			},
		})
		return list(cx)
	}
	for _, os := range []core.OS{core.OSIOS, core.OSAndroid} {
		env := nsgotest.Environment(core.Environment{OS: os, Idiom: core.IdiomPhone})
		if nsgotest.Start(t, list, env, nsgotest.Size(390, 200)).Find("list").Scroll.HideIndicator {
			t.Errorf("%v: a plain scroll view hides the platform's indicator", os)
		}
		if !nsgotest.Start(t, themed, env, nsgotest.Size(390, 200)).Find("list").Scroll.HideIndicator {
			t.Errorf("%v: a themed bar leaves the platform's indicator showing under it", os)
		}
	}

	// Short scroll view with ScrollbarAlways stays hidden (opacity 0, PointerEventsNone).
	shortApp := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		ref := &core.Ref{}
		return core.View{Style: core.Style{Width: core.Pt(390), Height: core.Pt(200)}, Children: []core.Node{
			core.Scroll{Ref: ref, TestID: "short", HideIndicator: true, Style: core.Style{FlexGrow: 1},
				Children: []core.Node{core.View{Style: core.Style{Height: core.Pt(100)}}}},
			base.Scrollbar{Scroll: func() *core.Ref { return ref }, TestID: "sbar",
				Mode:  func() base.ScrollbarMode { return base.ScrollbarAlways },
				Style: core.Style{Position: core.Absolute, Top: core.Pt(0), Bottom: core.Pt(0), Right: core.Pt(0), Width: core.Pt(16)}},
		}}
	}, nsgotest.Environment(core.Environment{OS: core.OSAndroid, Idiom: core.IdiomPhone}), nsgotest.Size(390, 200))

	if op := shortApp.Find("sbar").Animated.Opacity; math.Abs(float64(op)) > 1e-6 {
		t.Fatalf("short scroll view custom scrollbar opacity = %v, want 0", op)
	}
}

func TestScrollbarEscapeCancelsADrag(t *testing.T) {
	var dragged *core.Ref
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		dragged = &core.Ref{}
		bar := core.Style{Position: core.Absolute, Top: core.Pt(0), Bottom: core.Pt(0), Right: core.Pt(0), Width: core.Pt(24)}
		return core.View{Style: core.Style{Width: core.Pt(390), Height: core.Pt(200)}, Children: []core.Node{
			core.Scroll{Ref: dragged, TestID: "dragged", HideIndicator: true, Style: core.Style{FlexGrow: 1},
				Children: []core.Node{core.View{Style: core.Style{Height: core.Pt(1000)}}}},
			base.Scrollbar{TestID: "dbar", Mode: func() base.ScrollbarMode { return base.ScrollbarAlways }, Style: bar,
				Scroll: func() *core.Ref { return dragged }},
		}}
	}, nsgotest.Environment(core.Environment{OS: core.OSIOS, Idiom: core.IdiomPhone}), nsgotest.Size(390, 400))
	f := app.Touch("dbar", core.Point{X: 12, Y: 10})
	f.Move(core.Point{X: 12, Y: 110})
	if got := app.Find("dragged").Offset.Y; got <= 400 {
		t.Fatalf("the drag scrolled to %v, want past 400", got)
	}
	app.Key("escape")
	f.Move(core.Point{X: 12, Y: 150})
	f.Lift()
	if got := app.Find("dragged").Offset.Y; got != 0 {
		t.Errorf("after Escape the target is at %v, want where the drag started", got)
	}
}

func TestScrollbarDragIsTheUsersDragOfItsTarget(t *testing.T) {
	var target *core.Ref
	var shown *core.Signal[bool]
	var got []string
	note := func(name string) func(core.ScrollEvent) {
		return func(core.ScrollEvent) { got = append(got, name) }
	}
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		target, shown = &core.Ref{}, core.NewSignal(cx, true)
		bar := core.Style{Position: core.Absolute, Top: core.Pt(0), Bottom: core.Pt(0), Right: core.Pt(0), Width: core.Pt(24)}
		return core.View{Style: core.Style{Width: core.Pt(390), Height: core.Pt(200)}, Children: []core.Node{
			core.Scroll{Ref: target, TestID: "held", HideIndicator: true, Style: core.Style{FlexGrow: 1},
				OnScrollDragStart: note("drag start"), OnScrollDragEnd: note("drag end"), OnScrollEnd: note("scroll end"),
				Children: []core.Node{core.View{Style: core.Style{Height: core.Pt(1000)}}}},
			core.Show{When: shown.Get, Then: func(*core.Scope) core.Node {
				return base.Scrollbar{TestID: "hbar", Mode: func() base.ScrollbarMode { return base.ScrollbarAlways }, Style: bar,
					Scroll: func() *core.Ref { return target }}
			}},
		}}
	}, nsgotest.Environment(core.Environment{OS: core.OSIOS, Idiom: core.IdiomPhone}), nsgotest.Size(390, 400))

	f := app.Touch("hbar", core.Point{X: 12, Y: 10})
	f.Move(core.Point{X: 12, Y: 110})
	if want := []string{"drag start"}; !slices.Equal(got, want) {
		t.Fatalf("while the thumb is held the target reported %q, want %q", got, want)
	}
	f.Lift()
	if want := []string{"drag start", "drag end", "scroll end"}; !slices.Equal(got, want) {
		t.Fatalf("after the release the target reported %q, want %q", got, want)
	}

	got = nil
	f = app.Touch("hbar", core.Point{X: 12, Y: 110})
	f.Move(core.Point{X: 12, Y: 60})
	app.Key("escape")
	if want := []string{"drag start", "drag end", "scroll end"}; !slices.Equal(got, want) {
		t.Fatalf("Escape left the target reporting %q, want %q", got, want)
	}
	f.Lift()

	got = nil
	f = app.Touch("hbar", core.Point{X: 12, Y: 10})
	f.Move(core.Point{X: 12, Y: 60})
	shown.Set(false)
	app.Advance(0)
	if want := []string{"drag start", "drag end", "scroll end"}; !slices.Equal(got, want) {
		t.Fatalf("a bar gone mid-drag left the target reporting %q, want %q", got, want)
	}
	f.Lift()
}

func TestScrollbarUnrepresentableIdleDelaysKeepBarVisible(t *testing.T) {
	for _, idle := range []float64{math.Inf(1), math.MaxFloat64, 1e308} {
		var ref *core.Ref
		app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
			ref = &core.Ref{}
			return core.View{Style: core.Style{Width: core.Pt(300), Height: core.Pt(200)}, Children: []core.Node{
				core.Scroll{
					Ref:           ref,
					TestID:        "content",
					HideIndicator: true,
					Style:         core.Style{FlexGrow: 1},
					Children:      []core.Node{core.View{Style: core.Style{Height: core.Pt(1000)}}},
				},
				base.Scrollbar{
					Scroll: func() *core.Ref { return ref },
					TestID: "bar",
					Mode:   func() base.ScrollbarMode { return base.ScrollbarScrolling },
					Motion: func() base.ScrollbarMotion { return base.ScrollbarMotion{Idle: idle} },
					Style:  core.Style{Position: core.Absolute, Top: core.Pt(0), Bottom: core.Pt(0), Right: core.Pt(0), Width: core.Pt(16)},
				},
			}}
		}, nsgotest.Size(300, 200))

		app.Scroll("content", 120)
		app.Advance(50 * time.Millisecond)
		if op := app.Find("bar").Animated.Opacity; op != 1 {
			t.Fatalf("idle=%v: bar opacity = %v, want 1 (kept visible)", idle, op)
		}
	}
}

func TestBuiltInScrollbarPinsAcrossOverscrollAndInset(t *testing.T) {
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		base.SetScrollbarTheme(cx, &base.ScrollbarTheme{
			Mode: base.ScrollbarAlways,
			Vertical: &base.ScrollbarLook{
				Style:      core.Style{Position: core.Absolute, Top: core.Pt(0), Bottom: core.Pt(0), Right: core.Pt(0), Width: core.Pt(12)},
				ThumbStyle: core.Style{Background: core.RGB(0x444444)},
				Label:      "Pinned bar",
			},
		})
		return core.Scroll{
			TestID: "scroll",
			Behavior: core.ScrollBehavior{
				ContentInset: core.Edges{Top: 40, Left: 20},
			},
			Style:    core.Style{Width: core.Pt(200), Height: core.Pt(200)},
			Children: []core.Node{core.View{Style: core.Style{Height: core.Pt(1000)}}},
		}
	}, nsgotest.Size(200, 200))

	scroll := app.Find("scroll")
	if len(scroll.Sticky) != 1 || !scroll.Sticky[0].Pinned {
		t.Fatalf("built-in scrollbar sticky = %+v, want 1 pinned cell", scroll.Sticky)
	}
	// At rest with ContentInset (Top: 40, Left: 20), scrolling to (-20, -40)
	// or overscrolling further negative keeps the pinned bar over the viewport.
	app.ScrollTo("scroll", core.Point{X: -20, Y: -40})
	bar := app.Find("label:Pinned bar")
	if b := bar.Bounds(); b.Origin.X != 188 || b.Origin.Y != 0 {
		t.Fatalf("pinned bar bounds under 2D ContentInset = %+v, want origin (188, 0)", b)
	}
	// Scroll far down: bar stays pinned to the viewport.
	app.Scroll("scroll", 300)
	if b := app.Find("label:Pinned bar").Bounds(); b.Origin.X != 188 || b.Origin.Y != 0 {
		t.Fatalf("pinned bar bounds while scrolled = %+v, want origin (188, 0)", b)
	}
}
