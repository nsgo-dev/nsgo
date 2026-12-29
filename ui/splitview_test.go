package ui

import (
	"testing"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
)

// TestSplitView leaves the sidebar clear for iOS's UISplitViewController and
// macOS's NSSplitViewController, imitates the floating Liquid Glass sidebar on
// Windows, Linux and the web, lays content and detail on the background with
// border hairlines, and keeps the app's styles over ui's.
func TestSplitView(t *testing.T) {
	headless(t)
	cases := []struct {
		name string
		env  core.Environment
	}{
		{"macos", core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}},
		{"macos-dark", core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop, Dark: true}},
		{"ios", core.Environment{OS: core.OSIOS, Idiom: core.IdiomPhone}},
		{"ios-dark", core.Environment{OS: core.OSIOS, Idiom: core.IdiomPhone, Dark: true}},
		{"windows", core.Environment{OS: core.OSWindows, Idiom: core.IdiomDesktop}},
		{"windows-dark", core.Environment{OS: core.OSWindows, Idiom: core.IdiomDesktop, Dark: true}},
		{"linux", core.Environment{OS: core.OSLinux, Idiom: core.IdiomDesktop}},
		{"linux-dark", core.Environment{OS: core.OSLinux, Idiom: core.IdiomDesktop, Dark: true}},
		{"web", core.Environment{OS: core.OSWeb, Idiom: core.IdiomDesktop}},
		{"android", core.Environment{OS: core.OSAndroid, Idiom: core.IdiomPhone}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e := tc.env
			var inset core.Color
			app, p := start(t, e, func(cx *core.Scope) core.Node {
				inset = ColorsOf(cx).Inset()
				page := func(text string) core.Node {
					nav := base.NewNav(cx, text)
					return nav.Stack(core.Style{FlexGrow: 1}, func(cx *core.Scope, route string, _ func() int) base.NavPage {
						return NavPage(cx, base.NavPage{TestID: "page-" + route, Title: route, Children: []core.Node{core.Text{Content: route}}}, NavHeader{TestID: "header-" + route})
					})
				}
				return SplitView{TestID: "split", HandleLabel: "Resize the columns", Style: core.Style{Height: core.Pt(300)},
					DetailStyle: core.Style{Background: core.RGB(0x3366cc)},
					Sidebar:     page("Mailboxes"), Content: page("Messages"), Detail: page("Message")}
			})
			native := e.OS == core.OSIOS || e.OS == core.OSMacOS
			sidebar := app.FindMounted("id:split-sidebar").Style.Background
			if native && sidebar != 0 {
				t.Errorf("native %v: sidebar background is %x, want 0 (clear for system glass)", e.OS, sidebar)
			}
			if got := app.FindMounted("id:split-content").Style.Background; got != p.Background {
				t.Errorf("the content is on %x, want the background %x", got, p.Background)
			}
			if got := app.FindMounted("id:split-detail").Style.Background; got != core.RGB(0x3366cc) {
				t.Errorf("the detail is on %x, want the app's", got)
			}
			// Inside a glass sidebar, NavPage leaves its background clear so glass shows through.
			if got := app.FindMounted("id:page-Mailboxes").Style.Background; got != 0 {
				t.Errorf("%v: sidebar NavPage background is %x, want 0 (clear for glass)", e.OS, got)
			}
			if got := app.FindMounted("id:page-Messages").Style.Background; got != p.Background {
				t.Errorf("%v: content NavPage background is %x, want %x", e.OS, got, p.Background)
			}
			if native {
				if app.Exists("role:adjustable Resize the columns") {
					t.Errorf("%v: native split shows a handle of its own", e.OS)
				}
				if app.FindMounted("id:split-split").Component != core.SplitViewComponent {
					t.Errorf("%v: no native SplitViewComponent", e.OS)
				}
				return
			}
			if sidebar != p.Background {
				t.Errorf("%v: sidebar slot background is %x, want %x behind floating glass card", e.OS, sidebar, p.Background)
			}
			glass := app.FindMounted("id:split-sidebar-glass").Style
			if glass.Glass != core.GlassRegular {
				t.Errorf("%v: sidebar glass effect = %v, want GlassRegular", e.OS, glass.Glass)
			}
			if glass.CornerRadius != RadiusCard {
				t.Errorf("%v: sidebar glass corner radius = %v, want %v", e.OS, glass.CornerRadius, RadiusCard)
			}
			if glass.Effects == nil || len(glass.Effects.BackdropFilters) == 0 {
				t.Errorf("%v: sidebar glass has no backdrop blur filter", e.OS)
			}
			if wantBg := Alpha(inset, 0.72); glass.Background != wantBg {
				t.Errorf("%v: sidebar glass background = %x, want %x", e.OS, glass.Background, wantBg)
			}
			if e.OS == core.OSWindows {
				if glass.BorderColor != core.Transparent {
					t.Errorf("windows: sidebar glass border = %x, want transparent (shader draws rim)", glass.BorderColor)
				}
			} else {
				if glass.BorderColor != p.Border {
					t.Errorf("%v: sidebar glass border = %x, want %x", e.OS, glass.BorderColor, p.Border)
				}
			}
			if glass.Effects == nil || len(glass.Effects.Shadows) == 0 {
				t.Errorf("%v: sidebar glass has no floating shadow", e.OS)
			}
			handle := app.Find("id:split-handle-0")
			if got := handle.Children[0].Style.Background; got != p.Border {
				t.Errorf("the line is %x, want the border color", got)
			}
			if got := handle.Props.Label; got != "Resize the columns" {
				t.Errorf("the handle is named %q, want the app's HandleLabel", got)
			}
			if e.Idiom != core.IdiomDesktop && len(handle.Children) < 2 {
				t.Error("the phone's handle has no thumb")
			}
		})
	}
}

func TestSplitViewCompactDropsFloatingGlassInset(t *testing.T) {
	headless(t)
	e := core.Environment{OS: core.OSLinux, Idiom: core.IdiomDesktop}
	app, _ := start(t, e, func(cx *core.Scope) core.Node {
		return SplitView{TestID: "split", CompactWidth: 600, Style: core.Style{Height: core.Pt(300)},
			Sidebar: core.Text{Content: "Mailboxes"}, Detail: core.Text{Content: "Message"}}
	})
	if got := app.FindMounted("id:split-sidebar-glass").Style.CornerRadius; got != RadiusCard {
		t.Fatalf("expanded glass radius = %v, want %v", got, RadiusCard)
	}
	app.Resize(500, 600)
	glass := app.FindMounted("id:split-sidebar-glass").Style
	if glass.CornerRadius != 0 || glass.Glass != core.GlassNone {
		t.Errorf("compact sidebar should fill flat without floating glass card: radius=%v glass=%v", glass.CornerRadius, glass.Glass)
	}
}
