package base_test

import (
	"slices"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// TestNavCoveredPageHearsNoKeys has the scope a Nav gives a page's function follow the page: its keys and back handlers rest while another page covers it, also as that one slides in, and return with the page.
func TestNavCoveredPageHearsNoKeys(t *testing.T) {
	var log []string
	var nav *base.Nav[string]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		nav = base.NewNav(cx, "home")
		return nav.Stack(core.Style{FlexGrow: 1}, func(cx *core.Scope, route string, _ func() int) base.NavPage {
			if route == "home" {
				cx.OnKey("mod+s", func() { log = append(log, "key") })
				cx.OnBackPress(func() bool { log = append(log, "back"); return true })
			}
			return base.NavPage{Title: route, TestID: route, Children: []core.Node{core.Text{Content: route}}}
		})
	}, nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop, Locale: "en-US"}))
	expect := func(when string, want ...string) {
		t.Helper()
		app.Key("cmd+s")
		app.Back()
		if !slices.Equal(log, want) {
			t.Fatalf("%s home heard %v, want %v", when, log, want)
		}
		log = nil
	}
	expect("alone,", "key", "back")
	for _, wait := range []time.Duration{0, 2 * time.Second} {
		app.Post(func() { nav.Push("detail") })
		app.Advance(wait)
		expect("covered,")
		app.WaitForGone("id:detail", time.Second)
		expect("uncovered,", "key", "back")
	}
}

func TestNavCoveredPageRestsOnBackPressWith(t *testing.T) {
	var log []string
	var nav *base.Nav[string]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		nav = base.NewNav(cx, "home")
		return nav.Stack(core.Style{FlexGrow: 1}, func(cx *core.Scope, route string, _ func() int) base.NavPage {
			if route == "home" {
				cx.OnBackPressWith(func() bool {
					log = append(log, "home-back")
					return true
				}, core.BackOptions{
					Takes:      func() bool { return true },
					OnProgress: func(p core.BackProgress) { log = append(log, "progress:"+p.Phase.String()) },
				})
			}
			return base.NavPage{Title: route, TestID: route, Children: []core.Node{core.Text{Content: route}}}
		})
	}, nsgotest.Environment(core.Environment{OS: core.OSAndroid, Idiom: core.IdiomPhone, Locale: "en-US"}))

	app.Back()
	if !slices.Equal(log, []string{"home-back"}) {
		t.Fatalf("alone, home heard %v, want [home-back]", log)
	}
	log = nil

	for _, wait := range []time.Duration{0, 2 * time.Second} {
		app.Post(func() { nav.Push("detail") })
		app.Advance(wait)
		app.Back()
		app.WaitForGone("id:detail", time.Second)
		if len(log) != 0 {
			t.Fatalf("covered (wait=%v), home heard %v while detail popped, want none", wait, log)
		}
		app.Back()
		if !slices.Equal(log, []string{"home-back"}) {
			t.Fatalf("uncovered (wait=%v), home heard %v, want [home-back]", wait, log)
		}
		log = nil
	}
}
