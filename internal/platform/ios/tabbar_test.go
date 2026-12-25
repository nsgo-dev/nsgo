//go:build ios && nsgotest

package ios_test

import (
	"image/color"
	"slices"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/platform/ios"
	"github.com/nsgo-dev/nsgo/mobile"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestTabBarBadgesNative(t *testing.T) {
	if nsgotest.Target() == "tvos_simulator" {
		t.Skip("requires the iOS tab bar")
	}
	var change func(mobile.TabBadge)
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		badge := core.NewSignal(cx, mobile.TabBadge{Text: "5"})
		change = badge.Set
		return mobile.TabBar{TestID: "bar", ItemsFunc: func() []mobile.TabBarItem {
			return []mobile.TabBarItem{{Title: "Inbox", Icon: "envelope", Badge: badge.Get()}}
		}}
	})
	app.WaitFor("id:bar", 5*time.Second)
	var item uintptr
	for _, step := range []struct {
		badge       mobile.TabBadge
		text, value string
	}{{mobile.TabBadge{Text: "5"}, "5", "5"}, {mobile.TabBadge{Dot: true}, " ", "New"}, {}} {
		app.Post(func() { change(step.badge) })
		app.WaitUntil(5*time.Second, func() bool {
			id, badge, value := ios.TabBadgeForTest(0)
			if id == 0 || badge != step.text || value != step.value || app.Find("id:bar").TabBadge(0) != step.badge {
				return false
			}
			if item != 0 && item != id {
				t.Fatalf("badge update recreated the UITabBarItem: %x to %x", item, id)
			}
			item = id
			return true
		})
	}
}

func TestTabBarRetitleAccessibilityLabelNative(t *testing.T) {
	if nsgotest.Target() == "tvos_simulator" {
		t.Skip("requires the iOS tab bar")
	}
	var setTitles func([2]string)
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		titles := core.NewSignal(cx, [2]string{"ホーム", "設定"})
		selected := core.NewSignal(cx, 1)
		setTitles = titles.Set
		return mobile.TabBar{
			TestID:   "bar",
			Selected: selected.Get,
			ItemsFunc: func() []mobile.TabBarItem {
				ts := titles.Get()
				return []mobile.TabBarItem{
					{Title: ts[0], Icon: "house"},
					{Title: ts[1], Icon: "gear"},
				}
			},
		}
	})
	app.WaitFor("id:bar", 5*time.Second)
	var items [2]uintptr
	for _, want := range [][2]string{{"ホーム", "設定"}, {"首页", "设置"}, {"Home", "Settings"}} {
		app.Post(func() { setTitles(want) })
		app.WaitUntil(5*time.Second, func() bool {
			for i, title := range want {
				id, gotTitle, gotLabel, selected := ios.TabItemForTest(i)
				if id == 0 || gotTitle != title || gotLabel != title || selected != (i == 1) {
					return false
				}
				if items[i] != 0 && items[i] != id {
					t.Fatalf("title update recreated UITabBarItem %d: %x to %x", i, items[i], id)
				}
				items[i] = id
			}
			return true
		})
	}
}

func TestTabBarLabelVisibilityNative(t *testing.T) {
	if nsgotest.Target() == "tvos_simulator" {
		t.Skip("requires the iOS tab bar")
	}
	var setVis func(mobile.TabLabelVisibility)
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		vis := core.NewSignal(cx, mobile.TabLabelVisible)
		setVis = vis.Set
		return mobile.TabBar{
			TestID:              "bar",
			LabelVisibilityFunc: vis.Get,
			Items: []mobile.TabBarItem{
				{Title: "Chat", Icon: "bubble.left"},
				{Title: "Me", Icon: "person"},
			},
		}
	})
	app.WaitFor("id:bar", 5*time.Second)
	var items [2]uintptr
	for _, step := range []struct {
		vis        mobile.TabLabelVisibility
		wantTitles [2]string
	}{
		{mobile.TabLabelVisible, [2]string{"Chat", "Me"}},
		{mobile.TabLabelHidden, [2]string{"", ""}},
		{mobile.TabLabelVisible, [2]string{"Chat", "Me"}},
	} {
		app.Post(func() { setVis(step.vis) })
		app.WaitUntil(5*time.Second, func() bool {
			wantLabels := [2]string{"Chat", "Me"}
			for i := range wantLabels {
				id, gotTitle, gotLabel, _ := ios.TabItemForTest(i)
				if id == 0 || gotTitle != step.wantTitles[i] || gotLabel != wantLabels[i] {
					return false
				}
				if items[i] != 0 && items[i] != id {
					t.Fatalf("labelVisibility update recreated UITabBarItem %d: %x to %x", i, items[i], id)
				}
				items[i] = id
			}
			return true
		})
	}
}

// UIKit lays the titles out in both of its layers, the selected tab's and the others', whichever way the bar comes to its place. One it first laid out without a size kept the unselected titles at no width.
func TestTabBarShowsUnselectedTitlesNative(t *testing.T) {
	if nsgotest.Target() == "tvos_simulator" {
		t.Skip("requires the iOS tab bar")
	}
	type place struct {
		edge   mobile.TabBarEdge
		hidden bool
	}
	var mount func(bool)
	var move func(place)
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		mounted, at := core.NewSignal(cx, true), core.NewSignal(cx, place{})
		mount, move = mounted.Set, at.Set
		return core.View{Style: core.Style{Width: core.Pct(100), Height: core.Pct(100)}, Children: []core.Node{
			core.View{StyleFunc: func() core.Style {
				st := core.Style{Position: core.Absolute, Bottom: core.Pt(0)}
				switch at.Get().edge {
				case mobile.TabBarLeading:
					st.Left, st.Top = core.Pt(0), core.Pt(0)
				case mobile.TabBarTrailing:
					st.Right, st.Top = core.Pt(0), core.Pt(0)
				default:
					st.Left, st.Right = core.Pt(0), core.Pt(0)
				}
				if at.Get().hidden {
					st.Display = core.DisplayNone
				}
				return st
			}, Children: []core.Node{core.Show{When: mounted.Get, Then: func(*core.Scope) core.Node {
				return mobile.TabBar{
					TestID:   "bar",
					EdgeFunc: func() mobile.TabBarEdge { return at.Get().edge },
					Style:    core.Style{FlexGrow: 1},
					Items:    []mobile.TabBarItem{{Title: "Chat", Icon: "bubble.left"}, {Title: "Settings", Icon: "gear"}},
				}
			}}}},
		}}
	})
	bottom, side := place{}, place{edge: mobile.TabBarTrailing}
	for i, tc := range []struct {
		name  string
		steps []place
	}{
		{"mounted with the app", []place{bottom}},
		{"mounted later", []place{bottom}},
		{"mounted hidden", []place{{hidden: true}, bottom}},
		{"mounted on an edge", []place{side, bottom}},
		{"back from an edge", []place{bottom, side, bottom}},
		{"back from hidden", []place{bottom, {hidden: true}, bottom}},
		{"back from an edge while hidden", []place{side, {edge: side.edge, hidden: true}, {hidden: true}, bottom}},
	} {
		if i > 0 {
			app.Post(func() { mount(false); move(tc.steps[0]) })
			app.Settle()
			app.Post(func() { mount(true) })
		}
		app.Settle()
		for _, step := range tc.steps[1:] {
			app.Post(func() { move(step) })
			app.Settle()
		}
		if h, fit := app.Find("id:bar").Bounds().Size.Height, core.Points(ios.NativeTabBarFit()); h <= 0 || h-fit > 0.5 || fit-h > 0.5 {
			t.Errorf("%s: the bar is %v tall, want UIKit's %v", tc.name, h, fit)
		}
		for _, title := range []string{"Chat", "Settings"} {
			widths, need := ios.TabTitleWidthsForTest(title)
			if len(widths) == 0 || need <= 0 {
				t.Errorf("%s: no label shows %q", tc.name, title)
				continue
			}
			// The layers round a title's width a point apart.
			if narrow := slices.Min(widths); narrow < need-2 {
				t.Errorf("%s: %q is laid out at widths %v, want about %v in each", tc.name, title, widths, need)
			}
		}
	}
}

// UIKit draws a tab's icon in the item's own color, an SVG or an SF Symbol, selected or not, on the bar and the rail, and in the bar's colors again once it goes.
func TestTabBarIconColorNative(t *testing.T) {
	if nsgotest.Target() == "tvos_simulator" {
		t.Skip("requires the iOS tab bar")
	}
	svg, err := core.ParseSVG([]byte(`<svg viewBox="0 0 24 24"><rect width="24" height="24" fill="currentColor"/></svg>`))
	if err != nil {
		t.Fatal(err)
	}
	type state struct {
		edge     mobile.TabBarEdge
		dark     bool
		selected int
		color    core.Color
	}
	var set func(state)
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		now := core.NewSignal(cx, state{})
		set = func(s state) {
			now.Set(s)
			if s.dark {
				cx.SetAppearance(core.AppearanceDark)
			} else {
				cx.SetAppearance(core.AppearanceLight)
			}
		}
		return core.View{TestID: "root", Style: core.Style{Width: core.Pct(100), Height: core.Pct(100), Background: core.ColorBackground}, Children: []core.Node{
			core.View{StyleFunc: func() core.Style {
				st := core.Style{Position: core.Absolute, Left: core.Pt(0), Bottom: core.Pt(0)}
				if now.Get().edge == mobile.TabBarBottom {
					st.Right = core.Pt(0)
				} else {
					st.Top = core.Pt(0)
				}
				return st
			}, Children: []core.Node{mobile.TabBar{
				TestID:   "bar",
				Style:    core.Style{FlexGrow: 1},
				EdgeFunc: func() mobile.TabBarEdge { return now.Get().edge },
				Selected: func() int { return now.Get().selected },
				ItemsFunc: func() []mobile.TabBarItem {
					c := now.Get().color
					return []mobile.TabBarItem{{Title: "SVG", SVG: svg, IconColor: c}, {Title: "Symbol", Icon: "square.fill", IconColor: c}}
				},
			}}},
		}}
	})
	app.WaitFor("id:bar", 5*time.Second)
	// colored counts the orange pixels in each tab's half of the bar.
	colored := func(edge mobile.TabBarEdge) (n [2]int) {
		img := app.Capture()
		scale := float64(img.Bounds().Dx()) / float64(app.Find("id:root").Frame.Size.Width)
		bar := app.Find("id:bar").Bounds()
		x0, y0 := int(float64(bar.Origin.X)*scale), int(float64(bar.Origin.Y)*scale)
		w, h := int(float64(bar.Size.Width)*scale), int(float64(bar.Size.Height)*scale)
		for y := range h {
			for x := range w {
				c := color.NRGBAModel.Convert(img.At(x0+x, y0+y)).(color.NRGBA)
				if c.R < 0xe0 || c.G < 0x70 || c.G > 0xb8 || c.B > 0x40 {
					continue
				}
				if edge == mobile.TabBarBottom && x*2 >= w || edge != mobile.TabBarBottom && y*2 >= h {
					n[1]++
				} else {
					n[0]++
				}
			}
		}
		return n
	}
	for _, edge := range []mobile.TabBarEdge{mobile.TabBarBottom, mobile.TabBarLeading} {
		for _, dark := range []bool{false, true} {
			for selected := range 2 {
				for _, c := range []core.Color{core.RGB(0xff9500), 0} {
					now := state{edge, dark, selected, c}
					app.Post(func() { set(now) })
					var n [2]int
					app.WaitUntil(10*time.Second, func() bool {
						n = colored(edge)
						// Each icon covers hundreds of points.
						if c == 0 {
							return n == [2]int{}
						}
						return n[0] > 400 && n[1] > 200
					})
					t.Logf("%+v: %v orange pixels", now, n)
				}
			}
		}
	}
}
