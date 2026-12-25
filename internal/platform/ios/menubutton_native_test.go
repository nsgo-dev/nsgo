//go:build ios && nsgotest

package ios_test

import (
	"slices"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/platform/ios"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// TestMenuButtonOpensTheSystemMenuInOrder checks that base.MenuButton covers its content with a UIButton whose UIMenu keeps its items' order, and that the menu a tap opens upward, from the bottom of the screen, still lists them top to bottom in that order.
func TestMenuButtonOpensTheSystemMenuInOrder(t *testing.T) {
	item := func(label string) core.MenuItem { return core.MenuItem{Label: label, OnSelect: func() {}} }
	app := nsgotest.Start(t, func(*core.Scope) core.Node {
		return core.View{Style: core.Style{FlexGrow: 1, JustifyContent: core.JustifyEnd, Padding: core.All(40)}, Children: []core.Node{
			base.MenuButton{
				TestID: "sort", Label: "Sort",
				Style: core.Style{Width: core.Pt(120), Height: core.Pt(44)}, Class: "bg-gray-300",
				Items: func() []core.MenuItem {
					return []core.MenuItem{item("Name"), item("Date"), {Separator: true}, item("Size")}
				},
				Children: []core.Node{core.Text{Content: "Sort"}},
			},
		}}
	})
	titles, primary, fixed, front, ok := ios.MenuButtonForTest("sort")
	if !ok || !primary || !fixed || !front {
		t.Fatalf("menu button: ok %v, opens on a tap %v, keeps its order %v, frontmost %v", ok, primary, fixed, front)
	}
	if want := []string{"Name", "Date", "-", "Size"}; !slices.Equal(titles, want) {
		t.Fatalf("menu = %q, want %q", titles, want)
	}
	app.Press("id:sort")
	var shown []string
	app.WaitUntil(10*time.Second, func() bool {
		shown = slices.DeleteFunc(ios.ShownMenuLabelsForTest(), func(s string) bool {
			return s != "Name" && s != "Date" && s != "Size"
		})
		return len(shown) == 3
	})
	if want := []string{"Name", "Date", "Size"}; !slices.Equal(shown, want) {
		t.Fatalf("the menu opening upward shows %q, want %q", shown, want)
	}
}

// glassMenuButton is a base.MenuButton whose look, menu and content a test changes.
type glassMenuButton struct {
	style    *core.Signal[*core.Style]
	disabled *core.Signal[bool]
	badge    *core.Signal[bool]
	shown    *core.Signal[bool]
}

func (g *glassMenuButton) setStyle(s core.Style) { g.style.Set(&s) }

func (g *glassMenuButton) start(t *testing.T, style core.Style) *nsgotest.App {
	if !ios.HasLiquidGlassForTest() {
		t.Skip("Liquid Glass requires iOS 26 or later")
	}
	item := func(label string) core.MenuItem { return core.MenuItem{Label: label, OnSelect: func() {}} }
	return nsgotest.Start(t, func(cx *core.Scope) core.Node {
		g.style = core.NewSignal(cx, &style)
		g.disabled, g.badge, g.shown = core.NewSignal(cx, false), core.NewSignal(cx, false), core.NewSignal(cx, true)
		return core.View{Style: core.Style{FlexGrow: 1, Padding: core.All(80)}, Children: []core.Node{
			core.Show{When: g.shown.Get, Then: func(*core.Scope) core.Node {
				return base.MenuButton{
					TestID: "more", Label: "More", StyleFunc: func() core.Style { return *g.style.Get() }, Disabled: g.disabled.Get,
					Items: func() []core.MenuItem { return []core.MenuItem{item("Name"), item("Date")} },
					Children: []core.Node{
						core.Text{Content: "More"},
						core.Show{When: g.badge.Get, Then: func(*core.Scope) core.Node {
							return core.View{Style: core.Style{Position: core.Absolute, Top: core.Pt(-4), Right: core.Pt(-4), Width: core.Pt(12), Height: core.Pt(12)}}
						}},
					},
				}
			}},
		}}
	})
}

func glassStyle(change ...func(*core.Style)) core.Style {
	s := core.Style{Width: core.Pt(120), Height: core.Pt(44), CornerRadius: 14, GlassEffect: core.GlassRegular}
	for _, f := range change {
		f(&s)
	}
	return s
}

// TestMenuButtonGlassHoldsItsContent checks that a glass base.MenuButton's glass is its button's, with the content in it, which UIKit morphs into the menu, that it follows the view's style and size, and that the view has its own glass and its content back once its menu, its glass or the room for its content goes.
func TestMenuButtonGlassHoldsItsContent(t *testing.T) {
	var g glassMenuButton
	app := g.start(t, glassStyle())
	morphs := ios.MenuGlass{Button: true, Morphs: true, Radius: 14, Fits: true, TapsMenu: true}
	own := ios.MenuGlass{OwnGlass: true, Fits: true, Touches: true}
	check := func(step string, want ios.MenuGlass) {
		t.Helper()
		app.Settle()
		if got := ios.MenuGlassForTest("more"); got != want {
			t.Errorf("%s:\n got %+v\nwant %+v", step, got, want)
		}
	}
	with := func(g ios.MenuGlass, change func(*ios.MenuGlass)) ios.MenuGlass {
		change(&g)
		return g
	}
	check("mounted", morphs)

	app.Post(func() {
		g.setStyle(glassStyle(func(s *core.Style) {
			s.Width, s.Height, s.CornerRadius, s.GlassEffect, s.GlassInteractive = core.Pt(60), core.Pt(60), 30, core.GlassClear, true
		}))
	})
	check("resized, round and clear", with(morphs, func(g *ios.MenuGlass) { g.Radius, g.Clear = 30, true }))
	app.Post(func() {
		g.setStyle(glassStyle(func(s *core.Style) {
			s.Background, s.BorderWidth, s.BorderColor = core.RGB(0xffcc00), 2, core.RGB(0x880000)
		}))
	})
	check("inside a rim", with(morphs, func(g *ios.MenuGlass) { g.Radius, g.Border = 12, 2 }))
	app.Post(func() { g.setStyle(glassStyle(func(s *core.Style) { s.Overflow = core.Hidden })) })
	check("clipped in the glass", morphs)

	app.Post(func() { g.disabled.Set(true) })
	check("disabled", with(own, func(g *ios.MenuGlass) { g.Clips, g.Activates = true, true }))
	app.Post(func() { g.disabled.Set(false) })
	check("enabled again", morphs)

	app.Post(func() { g.badge.Set(true) })
	app.Post(func() { g.setStyle(glassStyle()) })
	reaches := with(own, func(g *ios.MenuGlass) { g.Button, g.TapsMenu = true, true })
	check("content reaching outside", reaches)
	app.Post(func() { g.badge.Set(false) })
	check("content inside again", morphs)

	app.Post(func() { g.setStyle(glassStyle(func(s *core.Style) { s.GlassEffect = core.GlassNone })) })
	check("without glass", with(reaches, func(g *ios.MenuGlass) { g.OwnGlass = false }))
	app.Post(func() { g.setStyle(glassStyle()) })
	check("with glass again", morphs)
}

// TestMenuButtonGlassOpensItsMenu checks that a glass base.MenuButton opens its menu on a tap, draws no border where its glass was while the menu shows and draws it again after, and that a view disabled or removed with its menu open leaves none.
func TestMenuButtonGlassOpensItsMenu(t *testing.T) {
	var g glassMenuButton
	app := g.start(t, glassStyle(func(s *core.Style) { s.BorderWidth, s.BorderColor = 2, core.RGB(0x880000) }))
	menu := func() bool { return slices.Contains(ios.ShownMenuLabelsForTest(), "Date") }
	open := func() {
		t.Helper()
		app.Press("id:more")
		app.WaitUntil(10*time.Second, menu)
	}
	open()
	if got := ios.MenuGlassForTest("more"); !got.Open || got.Border != 0 {
		t.Errorf("with its menu open: %+v, want no border", got)
	}
	ios.CloseMenuForTest("more")
	app.WaitUntil(10*time.Second, func() bool {
		got := ios.MenuGlassForTest("more")
		return !menu() && !got.Open && got.Border == 2
	})

	open()
	app.Post(func() { g.disabled.Set(true) })
	app.WaitUntil(10*time.Second, func() bool { return !menu() })
	if got := ios.MenuGlassForTest("more"); !got.OwnGlass || got.Button || got.Border != 2 {
		t.Errorf("disabled with its menu open: %+v, want its own glass and border", got)
	}
	app.Post(func() { g.disabled.Set(false) })
	app.Settle()

	open()
	app.Post(func() { g.shown.Set(false) })
	app.WaitUntil(10*time.Second, func() bool { return !menu() })
	app.Post(func() { g.shown.Set(true) })
	app.Settle()
	open()
}

// TestMenuButtonStaysOverContentClippedLater checks that a base.MenuButton without glass still takes taps once its content moves into a holder that clips it, made after the button.
func TestMenuButtonStaysOverContentClippedLater(t *testing.T) {
	var clip *core.Signal[bool]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		clip = core.NewSignal(cx, false)
		return core.View{Style: core.Style{Padding: core.All(80)}, Children: []core.Node{
			base.MenuButton{
				TestID: "more", Label: "More",
				StyleFunc: func() core.Style {
					s := core.Style{Width: core.Pt(120), Height: core.Pt(44), Background: core.RGB(0xffffff), ShadowColor: core.RGB(0), ShadowRadius: 4}
					if clip.Get() {
						s.Overflow = core.Hidden
					}
					return s
				},
				Items:    func() []core.MenuItem { return []core.MenuItem{{Label: "Name", OnSelect: func() {}}} },
				Children: []core.Node{core.View{Style: core.Style{FlexGrow: 1}, OnPress: func(core.PressEvent) {}}},
			},
		}}
	})
	for _, on := range []bool{false, true} {
		app.Post(func() { clip.Set(on) })
		app.Settle()
		if g := ios.MenuGlassForTest("more"); !g.Button || !g.TapsMenu || g.Morphs {
			t.Errorf("clipped %v: %+v, want a clear button in front taking the tap", on, g)
		}
	}
}
